package finance.report.solace;

import com.solacesystems.jcsmp.BytesMessage;
import com.solacesystems.jcsmp.BytesXMLMessage;
import com.solacesystems.jcsmp.ConsumerFlowProperties;
import com.solacesystems.jcsmp.FlowReceiver;
import com.solacesystems.jcsmp.JCSMPException;
import com.solacesystems.jcsmp.JCSMPFactory;
import com.solacesystems.jcsmp.JCSMPProperties;
import com.solacesystems.jcsmp.JCSMPSession;
import com.solacesystems.jcsmp.XMLMessage.Outcome;
import finance.report.copies.LedgerEventHandler;
import finance.report.copies.LedgerEvent;
import jakarta.validation.Validation;
import jakarta.validation.Validator;
import java.time.Duration;
import org.springframework.dao.DataAccessResourceFailureException;
import org.springframework.dao.TransientDataAccessException;
import org.springframework.transaction.CannotCreateTransactionException;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/**
 * Reads the events of the ledger from the queue.
 *
 * <p>The most important rule: tell Solace that a message is done only after the database has saved
 * the result. If the service crashes in between, Solace delivers the message again.
 */
class LedgerEventsConsumer extends SolaceWorker {

    static final String QUEUE = "q.report.ledger-events";

    private final LedgerEventHandler handler;
    private final JsonMapper json;
    private final Validator validator = Validation.buildDefaultValidatorFactory().getValidator();

    LedgerEventsConsumer(Connector connector, LedgerEventHandler handler, JsonMapper json) {
        super("ledger-events-consumer", connector);
        this.handler = handler;
        this.json = json;
    }

    @Override
    void work(JCSMPSession session) throws JCSMPException {
        var properties = new ConsumerFlowProperties();
        properties.setEndpoint(JCSMPFactory.onlyInstance().createQueue(QUEUE));
        // We say ourselves when a message is done. The default does it as soon as
        // the message arrives, which would lose it if handling it fails.
        properties.setAckMode(JCSMPProperties.SUPPORTED_MESSAGE_ACK_CLIENT);
        // Besides "done", we also want to be able to say these two.
        properties.addRequiredSettlementOutcomes(Outcome.FAILED, Outcome.REJECTED);

        // A flow is the connection between this session and one queue.
        FlowReceiver flow = session.createFlow(null, properties);
        try {
            flow.start();
            while (!isStopping()) {
                BytesXMLMessage message = flow.receive(1000); // waits up to one second
                if (message != null) {
                    message.settle(handle(message));
                }
            }
        } finally {
            flow.close();
        }
    }

    /**
     * Handles one message and decides what Solace should do with it:
     *
     * <ul>
     *   <li>ACCEPTED: done, remove it from the queue.
     *   <li>REJECTED: it can never work, so move it to the dead message queue now.
     *   <li>FAILED: deliver it again. After 5 more attempts Solace moves it to the dead message queue.
     * </ul>
     */
    private Outcome handle(BytesXMLMessage message) throws JCSMPException {
        String id = message.getApplicationMessageId();
        LedgerEvent event;
        try {
            event = parse(message);
        } catch (JacksonException | IllegalArgumentException e) {
            // Without the content, because it could be anything.
            log.error("event {} does not match its contract and goes to the dead message queue", id);
            return Outcome.REJECTED;
        }
        if (event == null) {
            log.info("event {} on topic {} is not needed here", id, message.getDestination());
            return Outcome.ACCEPTED;
        }
        Duration wait = Duration.ofSeconds(1);
        while (true) {
            try {
                handler.handle(event);
                log.info("handled event {}", id);
                return Outcome.ACCEPTED;
            } catch (TransientDataAccessException | DataAccessResourceFailureException | CannotCreateTransactionException e) {
                // The database is down. That is not the message's fault, so keep it
                // and wait, instead of using up its 5 attempts within a second.
                log.warn("the database is not available, event {} waits: {}", id, e.getMessage());
                pause(wait);
                wait = longer(wait);
                if (isStopping()) {
                    return Outcome.FAILED;
                }
            } catch (RuntimeException e) {
                log.error("handling event {} failed", id, e);
                return Outcome.FAILED;
            }
        }
    }

    /** Returns null for a type of event that reports do not need. */
    private LedgerEvent parse(BytesXMLMessage message) {
        if (!(message instanceof BytesMessage bytes) || bytes.getData() == null) {
            throw new IllegalArgumentException("no binary content");
        }
        JsonNode event = json.readTree(bytes.getData());
        // The queue receives finance/ledger/>, so also types that the ledger may
        // add later. Those are no mistake.
        Class<? extends LedgerEvent> type = switch (event.path("eventType").asString("")) {
            case "ledger.account.changed.v1" -> LedgerEvent.AccountChanged.class;
            case "ledger.category.changed.v1" -> LedgerEvent.CategoryChanged.class;
            case "ledger.transaction.created.v1", "ledger.transaction.updated.v1" -> LedgerEvent.TransactionChanged.class;
            case "ledger.transaction.deleted.v1" -> LedgerEvent.TransactionDeleted.class;
            case "" -> throw new IllegalArgumentException("no event type");
            default -> null;
        };
        if (type == null) {
            return null;
        }
        // Unknown fields are fine: the ledger may add some later.
        LedgerEvent data = json.readerFor(type).without(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES).readValue(event.path("data"));
        if (data == null || !validator.validate(data).isEmpty()) {
            throw new IllegalArgumentException("fields are missing or wrong");
        }
        return data;
    }
}
