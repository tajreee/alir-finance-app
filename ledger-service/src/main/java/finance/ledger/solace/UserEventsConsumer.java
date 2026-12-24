package finance.ledger.solace;

import com.solacesystems.jcsmp.BytesMessage;
import com.solacesystems.jcsmp.BytesXMLMessage;
import com.solacesystems.jcsmp.ConsumerFlowProperties;
import com.solacesystems.jcsmp.FlowReceiver;
import com.solacesystems.jcsmp.JCSMPException;
import com.solacesystems.jcsmp.JCSMPFactory;
import com.solacesystems.jcsmp.JCSMPProperties;
import com.solacesystems.jcsmp.JCSMPSession;
import com.solacesystems.jcsmp.XMLMessage.Outcome;
import finance.ledger.user.RegistrationHandler;
import finance.ledger.user.UserRegistered;
import jakarta.validation.Validation;
import jakarta.validation.Validator;
import java.time.Duration;
import org.springframework.dao.DataAccessResourceFailureException;
import org.springframework.dao.TransientDataAccessException;
import org.springframework.transaction.CannotCreateTransactionException;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.ObjectReader;
import tools.jackson.databind.json.JsonMapper;

/**
 * Reads the events about new users from the queue.
 *
 * <p>The most important rule: tell Solace that a message is done only after the database has saved
 * the result. If the service crashes in between, Solace delivers the message again.
 */
class UserEventsConsumer extends SolaceWorker {

    static final String QUEUE = "q.ledger.user-events";

    private final RegistrationHandler handler;
    private final ObjectReader reader;
    private final Validator validator = Validation.buildDefaultValidatorFactory().getValidator();

    UserEventsConsumer(Connector connector, RegistrationHandler handler, JsonMapper json) {
        super("user-events-consumer", connector);
        this.handler = handler;
        // Unknown fields are fine here: user-service may add some later.
        this.reader = json.readerFor(UserRegistered.class).without(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES);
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
        UserRegistered event;
        try {
            event = parse(message);
        } catch (JacksonException | IllegalArgumentException e) {
            // Without the content, because it could be anything.
            log.error("event {} does not match its contract and goes to the dead message queue", id);
            return Outcome.REJECTED;
        }
        Duration wait = Duration.ofSeconds(1);
        while (true) {
            try {
                handler.handle(event);
                log.info("handled event {}", event.eventId());
                return Outcome.ACCEPTED;
            } catch (TransientDataAccessException | DataAccessResourceFailureException | CannotCreateTransactionException e) {
                // The database is down. That is not the message's fault, so keep it
                // and wait, instead of using up its 5 attempts within a second.
                log.warn("the database is not available, event {} waits: {}", event.eventId(), e.getMessage());
                pause(wait);
                wait = longer(wait);
                if (isStopping()) {
                    return Outcome.FAILED;
                }
            } catch (RuntimeException e) {
                log.error("handling event {} failed", event.eventId(), e);
                return Outcome.FAILED;
            }
        }
    }

    private UserRegistered parse(BytesXMLMessage message) {
        if (!(message instanceof BytesMessage bytes) || bytes.getData() == null) {
            throw new IllegalArgumentException("no binary content");
        }
        UserRegistered event = reader.readValue(bytes.getData());
        if (event == null || !validator.validate(event).isEmpty()) {
            throw new IllegalArgumentException("fields are missing or wrong");
        }
        return event;
    }
}
