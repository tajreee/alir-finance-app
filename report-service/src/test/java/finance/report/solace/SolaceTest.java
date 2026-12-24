package finance.report.solace;

import static org.assertj.core.api.Assertions.assertThat;
import static org.awaitility.Awaitility.await;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.argThat;
import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.times;
import static org.mockito.Mockito.verify;

import com.solacesystems.jcsmp.BytesMessage;
import com.solacesystems.jcsmp.DeliveryMode;
import com.solacesystems.jcsmp.JCSMPException;
import com.solacesystems.jcsmp.JCSMPFactory;
import com.solacesystems.jcsmp.JCSMPSession;
import com.solacesystems.jcsmp.JCSMPStreamingPublishCorrelatingEventHandler;
import com.solacesystems.jcsmp.XMLMessageProducer;
import finance.report.copies.LedgerEvent;
import finance.report.copies.LedgerEventHandler;
import finance.report.support.DatabaseTest;
import finance.report.support.TestBroker;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Duration;
import java.util.UUID;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.dao.DataAccessResourceFailureException;
import org.springframework.test.annotation.DirtiesContext;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.springframework.test.context.bean.override.mockito.MockitoSpyBean;

/** Checks the consumer with the real broker. */
@DirtiesContext // stops the worker before the temporary broker is deleted
class SolaceTest extends DatabaseTest {

    private static final String QUEUE = TestBroker.QUEUE;
    private static final TestBroker BROKER = new TestBroker();
    private static JCSMPSession ledger;
    private static XMLMessageProducer producer;

    @MockitoSpyBean
    private LedgerEventHandler handler;

    private int dead;
    private UUID id;

    @DynamicPropertySource
    static void useTestBroker(DynamicPropertyRegistry properties) {
        properties.add("report.solace.host", () -> System.getenv("SOLACE_HOST"));
        properties.add("report.solace.vpn", () -> BROKER.vpn);
        properties.add("report.solace.username", () -> "report-service");
        properties.add("report.solace.password", () -> TestBroker.PASSWORD);
    }

    @BeforeAll
    static void connect() throws JCSMPException {
        ledger = new SolaceConfiguration.Settings(System.getenv("SOLACE_HOST"), BROKER.vpn, "ledger-service", TestBroker.PASSWORD).connect();
        producer = ledger.getMessageProducer(new JCSMPStreamingPublishCorrelatingEventHandler() {
            @Override
            public void responseReceivedEx(Object key) {}

            @Override
            public void handleErrorEx(Object key, JCSMPException cause, long timestamp) {
                throw new IllegalStateException(cause);
            }
        });
    }

    @AfterAll
    static void disconnect() {
        ledger.closeSession();
    }

    @BeforeEach
    void prepare() {
        dead = BROKER.messages(QUEUE + "_dmq");
        id = UUID.randomUUID();
    }

    private static void publish(String topic, String body) throws JCSMPException {
        var message = JCSMPFactory.onlyInstance().createMessage(BytesMessage.class);
        message.setData(body.getBytes(StandardCharsets.UTF_8));
        message.setDeliveryMode(DeliveryMode.PERSISTENT);
        message.setDMQEligible(true);
        producer.send(message, JCSMPFactory.onlyInstance().createTopic("finance/" + topic.replace('.', '/')));
    }

    /** The example from the contract, about another category. */
    private static String category(UUID id) throws IOException {
        return example("ledger.category.changed.v1").replace("c1d2e3f4-0a1b-4c2d-8e3f-4a5b6c7d8e9f", id.toString());
    }

    private static String example(String type) throws IOException {
        return Files.readString(Path.of("..", "contracts", "events", "examples", type + ".json"));
    }

    private LedgerEvent about(UUID id) {
        return argThat(event -> event instanceof LedgerEvent.CategoryChanged c && c.categoryId().equals(id));
    }

    private void awaitHandled() {
        await().atMost(Duration.ofSeconds(20)).until(() -> BROKER.messages(QUEUE) == 0);
    }

    @Test
    void everyExampleFromTheContractIsHandled() throws Exception {
        for (String type : new String[] {"ledger.account.changed.v1", "ledger.category.changed.v1", "ledger.transaction.created.v1",
            "ledger.transaction.updated.v1", "ledger.transaction.deleted.v1"}) {
            publish(type, example(type));
        }
        awaitHandled();
        verify(handler).handle(any(LedgerEvent.AccountChanged.class));
        verify(handler).handle(any(LedgerEvent.CategoryChanged.class));
        verify(handler, times(2)).handle(any(LedgerEvent.TransactionChanged.class));
        verify(handler).handle(any(LedgerEvent.TransactionDeleted.class));
        assertThat(BROKER.messages(QUEUE + "_dmq")).isEqualTo(dead);
    }

    @Test
    void eventTypesFromTheFutureAreSkipped() throws Exception {
        publish("ledger.goal.reached.v1", example("ledger.category.changed.v1").replace("ledger.category.changed.v1", "ledger.goal.reached.v1"));
        awaitHandled();
        assertThat(BROKER.messages(QUEUE + "_dmq")).isEqualTo(dead);
    }

    @Test
    void messagesThatBreakTheContractGoToTheDeadMessageQueue() throws Exception {
        String created = example("ledger.transaction.created.v1");
        String[] broken = {"not json", "null", "{}", category(id).replace("EXPENSE", "OTHER"), created.replace("5000000", "1.5"),
            created.replace("5000000", "0"), created.replace("\"EXPENSE\"", "\"TRANSFER\""), created.replace("\"date\"", "\"day\"")};
        for (String body : broken) {
            publish("ledger.transaction.created.v1", body);
        }
        await().atMost(Duration.ofSeconds(20)).until(() -> BROKER.messages(QUEUE + "_dmq") == dead + broken.length);
        awaitHandled();
    }

    @Test
    void aFailureIsTriedSixTimesAndDoesNotBlockTheOthers() throws Exception {
        UUID next = UUID.randomUUID();
        doThrow(new IllegalStateException("a bug")).when(handler).handle(about(id));
        publish("ledger.category.changed.v1", category(id));
        publish("ledger.category.changed.v1", category(next));
        await().atMost(Duration.ofSeconds(20)).until(() -> BROKER.messages(QUEUE + "_dmq") == dead + 1);
        awaitHandled();
        verify(handler, times(6)).handle(about(id));
        verify(handler, org.mockito.Mockito.atLeastOnce()).handle(about(next));
    }

    @Test
    void aDatabaseOutageDoesNotUseUpTheAttempts() throws Exception {
        var outage = new DataAccessResourceFailureException("database is down");
        doThrow(outage, outage).doCallRealMethod().when(handler).handle(about(id));
        publish("ledger.category.changed.v1", category(id));
        awaitHandled();
        assertThat(BROKER.messages(QUEUE + "_dmq")).isEqualTo(dead);
    }

    @Test
    void workContinuesAfterALostConnection() throws Exception {
        BROKER.disconnectClients();
        publish("ledger.category.changed.v1", category(id));
        verify(handler, org.mockito.Mockito.timeout(40_000).atLeastOnce()).handle(about(id));
        awaitHandled();
    }
}
