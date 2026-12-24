package finance.ledger.solace;

import static org.assertj.core.api.Assertions.assertThat;
import static org.awaitility.Awaitility.await;
import static org.mockito.ArgumentMatchers.argThat;
import static org.mockito.Mockito.doCallRealMethod;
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
import finance.ledger.support.ApiTest;
import finance.ledger.support.TestBroker;
import finance.ledger.user.UserEventHandler;
import finance.ledger.user.UserEvent;
import java.nio.charset.StandardCharsets;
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

/** Checks the consumer and the publisher with the real broker. */
@DirtiesContext // stops the workers before the temporary broker is deleted
class SolaceTest extends ApiTest {

    private static final String IN = "q.ledger.user-events";
    private static final String OUT = "q.report.ledger-events";
    private static final TestBroker BROKER = new TestBroker();
    private static JCSMPSession userService;
    private static XMLMessageProducer producer;

    @MockitoSpyBean
    private UserEventHandler handler;

    private UUID user;
    private int dead;

    @DynamicPropertySource
    static void useTestBroker(DynamicPropertyRegistry properties) {
        properties.add("ledger.solace.host", () -> System.getenv("SOLACE_HOST"));
        properties.add("ledger.solace.vpn", () -> BROKER.vpn);
        properties.add("ledger.solace.username", () -> "ledger-service");
        properties.add("ledger.solace.password", () -> TestBroker.PASSWORD);
    }

    @BeforeAll
    static void connect() throws JCSMPException {
        userService = new SolaceConfiguration.Settings(System.getenv("SOLACE_HOST"), BROKER.vpn, "user-service", TestBroker.PASSWORD).connect();
        producer = userService.getMessageProducer(new JCSMPStreamingPublishCorrelatingEventHandler() {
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
        userService.closeSession();
    }

    @BeforeEach
    void prepare() {
        user = UUID.randomUUID();
        dead = BROKER.messages(IN + "_dmq");
    }

    private static String registered(UUID event, UUID user) {
        return """
                {"eventId":"%s","eventType":"user.account.registered.v1","occurredAt":"2026-12-24T03:00:00Z","addedLater":true,
                 "data":{"userId":"%s","version":1,"currency":"IDR","timezone":"Asia/Jakarta"}}""".formatted(event, user);
    }

    private static String updated(UUID user, int version, String timezone) {
        return registered(UUID.randomUUID(), user).replace("registered.v1", "updated.v1")
                .replace("\"version\":1", "\"version\":" + version).replace("Asia/Jakarta", timezone);
    }

    private String timezone(UUID user) {
        return sql.sql("SELECT timezone FROM users WHERE id = ?").param(user).query(String.class).optional().orElse("");
    }

    /** Publishes like user-service does. */
    private static void publish(String body) throws JCSMPException {
        var message = JCSMPFactory.onlyInstance().createMessage(BytesMessage.class);
        message.setData(body.getBytes(StandardCharsets.UTF_8));
        message.setDeliveryMode(DeliveryMode.PERSISTENT);
        message.setDMQEligible(true);
        producer.send(message, JCSMPFactory.onlyInstance().createTopic(
                body.contains("updated.v1") ? "finance/user/account/updated/v1" : "finance/user/account/registered/v1"));
    }

    private int categories(UUID user) {
        return ok(get(user, "/categories")).size();
    }

    private void awaitQueueEmpty() {
        await().atMost(Duration.ofSeconds(20)).until(() -> BROKER.messages(IN) == 0);
    }

    private UserEvent about(UUID user) {
        return argThat(event -> event != null && event.data().userId().equals(user));
    }

    private int waiting() {
        return sql.sql("SELECT count(*) FROM outbox_events WHERE published_at IS NULL").query(Integer.class).single();
    }

    @Test
    void newUserGetsCategoriesAndTheyArePublished() throws Exception {
        await().atMost(Duration.ofSeconds(20)).until(() -> waiting() == 0);
        int before = BROKER.messages(OUT);
        String event = registered(UUID.randomUUID(), user);
        publish(event);
        await().atMost(Duration.ofSeconds(20)).until(() -> categories(user) == 10);
        awaitQueueEmpty();
        assertThat(events(user)).hasSize(10).allSatisfy(e -> assertThat(e.topic()).isEqualTo("finance/ledger/category/changed/v1"));
        await().atMost(Duration.ofSeconds(20)).until(() -> BROKER.messages(OUT) == before + 10);
        assertThat(waiting()).isZero();

        publish(event); // Solace may deliver twice
        verify(handler, org.mockito.Mockito.timeout(10_000).times(2)).handle(about(user));
        awaitQueueEmpty();
        assertThat(categories(user)).isEqualTo(10);
        assertThat(BROKER.messages(IN + "_dmq")).isEqualTo(dead);
    }

    @Test
    void aChangedTimezoneIsTakenOverAndOldEventsAreIgnored() throws Exception {
        publish(registered(UUID.randomUUID(), user));
        publish(updated(user, 3, "Asia/Jayapura"));
        publish(updated(user, 2, "Asia/Makassar")); // arrives late
        verify(handler, org.mockito.Mockito.timeout(20_000).times(3)).handle(about(user));
        awaitQueueEmpty();
        assertThat(timezone(user)).isEqualTo("Asia/Jayapura");
        assertThat(categories(user)).isEqualTo(10);
    }

    @Test
    void aChangeCanArriveBeforeTheRegistration() throws Exception {
        publish(updated(user, 2, "Asia/Makassar"));
        publish(registered(UUID.randomUUID(), user));
        verify(handler, org.mockito.Mockito.timeout(20_000).times(2)).handle(about(user));
        awaitQueueEmpty();
        assertThat(timezone(user)).isEqualTo("Asia/Makassar");
        assertThat(categories(user)).isEqualTo(10);
    }

    @Test
    void messagesThatBreakTheContractGoToTheDeadMessageQueue() throws Exception {
        publish("not json");
        publish("{}");
        publish("null");
        publish(registered(UUID.randomUUID(), user).replace("IDR", "rupiah"));
        publish(registered(UUID.randomUUID(), user).replace("registered.v1", "registered.v2"));
        await().atMost(Duration.ofSeconds(20)).until(() -> BROKER.messages(IN + "_dmq") == dead + 5);
        awaitQueueEmpty();
        assertThat(categories(user)).isZero();
    }

    @Test
    void aFailureIsTriedAgain() throws Exception {
        doThrow(new IllegalStateException("a bug")).doCallRealMethod().when(handler).handle(about(user));
        publish(registered(UUID.randomUUID(), user));
        await().atMost(Duration.ofSeconds(20)).until(() -> categories(user) == 10);
        awaitQueueEmpty();
        assertThat(BROKER.messages(IN + "_dmq")).isEqualTo(dead);
    }

    @Test
    void aMessageThatAlwaysFailsDoesNotBlockTheOthers() throws Exception {
        doThrow(new IllegalStateException("a bug")).when(handler).handle(about(user));
        publish(registered(UUID.randomUUID(), user));
        UUID next = UUID.randomUUID();
        publish(registered(UUID.randomUUID(), next));
        await().atMost(Duration.ofSeconds(20)).until(() -> BROKER.messages(IN + "_dmq") == dead + 1);
        await().atMost(Duration.ofSeconds(20)).until(() -> categories(next) == 10);
        verify(handler, times(6)).handle(about(user)); // the first attempt and 5 more
        assertThat(categories(user)).isZero();
    }

    @Test
    void aDatabaseOutageDoesNotUseUpTheAttempts() throws Exception {
        var outage = new DataAccessResourceFailureException("database is down");
        doThrow(outage, outage).doCallRealMethod().when(handler).handle(about(user));
        publish(registered(UUID.randomUUID(), user));
        await().atMost(Duration.ofSeconds(20)).until(() -> categories(user) == 10);
        awaitQueueEmpty();
        assertThat(BROKER.messages(IN + "_dmq")).isEqualTo(dead);
    }

    @Test
    void workContinuesAfterALostConnection() throws Exception {
        BROKER.disconnectClients();
        publish(registered(UUID.randomUUID(), user));
        await().atMost(Duration.ofSeconds(40)).until(() -> categories(user) == 10);
        await().atMost(Duration.ofSeconds(40)).until(() -> waiting() == 0);
    }

    @Test
    void workContinuesAfterTheQueueWasClosed() throws Exception {
        BROKER.setDelivering(IN, false);
        publish(registered(UUID.randomUUID(), user));
        Thread.sleep(3000);
        assertThat(categories(user)).isZero();
        BROKER.setDelivering(IN, true);
        await().atMost(Duration.ofSeconds(40)).until(() -> categories(user) == 10);
    }

    @Test
    void aRefusedEventStaysAndDoesNotBlockTheOthers() {
        UUID refused = UUID.randomUUID();
        // ledger-service may not publish events about users.
        sql.sql("INSERT INTO outbox_events (id, topic, payload) VALUES (?, 'finance/user/account/registered/v1', '{}')").param(refused).update();
        try {
            account(ana, "BCA", 0);
            await().atMost(Duration.ofSeconds(20)).until(() -> waiting() == 1);
            assertThat(sql.sql("SELECT id FROM outbox_events WHERE published_at IS NULL").query(UUID.class).single()).isEqualTo(refused);
        } finally {
            sql.sql("DELETE FROM outbox_events WHERE id = ?").param(refused).update();
        }
    }
}
