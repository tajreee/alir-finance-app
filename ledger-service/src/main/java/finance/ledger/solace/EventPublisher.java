package finance.ledger.solace;

import com.solacesystems.jcsmp.BytesMessage;
import com.solacesystems.jcsmp.DeliveryMode;
import com.solacesystems.jcsmp.JCSMPException;
import com.solacesystems.jcsmp.JCSMPFactory;
import com.solacesystems.jcsmp.JCSMPSession;
import com.solacesystems.jcsmp.JCSMPStreamingPublishCorrelatingEventHandler;
import com.solacesystems.jcsmp.XMLMessageProducer;
import finance.ledger.outbox.OutboxEvent;
import finance.ledger.outbox.OutboxReader;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;

/**
 * Sends the events from the outbox to Solace.
 *
 * <p>send() only hands a message to the library. Whether the broker stored it is known a moment
 * later, when it calls {@link Acknowledgements}. Only then does the event count as sent.
 */
class EventPublisher extends SolaceWorker {

    private static final Duration CHECK_EVERY = Duration.ofMillis(500);
    private static final Duration LONGEST_ACKNOWLEDGEMENT = Duration.ofSeconds(5);

    private final OutboxReader outbox;

    EventPublisher(Connector connector, OutboxReader outbox) {
        super("event-publisher", connector);
        this.outbox = outbox;
    }

    /**
     * Solace calls this from another thread, once per message. The correlation key is an object that
     * we attach to the message and get back here: a future that send() is waiting for.
     */
    private static class Acknowledgements implements JCSMPStreamingPublishCorrelatingEventHandler {

        @Override
        public void responseReceivedEx(Object key) {
            ((CompletableFuture<?>) key).complete(null);
        }

        @Override
        public void handleErrorEx(Object key, JCSMPException cause, long timestamp) {
            if (key != null) { // null means the problem is not about one message
                ((CompletableFuture<?>) key).completeExceptionally(cause);
            }
        }
    }

    @Override
    void work(JCSMPSession session) throws JCSMPException {
        XMLMessageProducer producer = session.getMessageProducer(new Acknowledgements());
        Duration wait = Duration.ofSeconds(1);
        while (!isStopping()) {
            var refused = new ArrayList<OutboxEvent>();
            int found = outbox.publishNext(events -> send(producer, events, refused));
            if (session.isClosed()) {
                throw new JCSMPException("the connection is closed");
            }
            if (!refused.isEmpty()) {
                pause(wait); // do not hurry a broker that has a problem
                wait = longer(wait);
            } else {
                wait = Duration.ofSeconds(1);
                if (found == 0) {
                    pause(CHECK_EVERY);
                }
            }
        }
    }

    /** Sends all events, then waits for all answers. Returns the events that the broker stored. */
    private List<OutboxEvent> send(XMLMessageProducer producer, List<OutboxEvent> events, List<OutboxEvent> refused) {
        var answers = new LinkedHashMap<OutboxEvent, CompletableFuture<Void>>();
        for (OutboxEvent event : events) {
            var answer = new CompletableFuture<Void>();
            answers.put(event, answer);
            try {
                producer.send(message(event, answer), JCSMPFactory.onlyInstance().createTopic(event.getTopic()));
            } catch (JCSMPException e) {
                answer.completeExceptionally(e);
            }
        }

        var stored = new ArrayList<OutboxEvent>();
        long deadline = System.nanoTime() + LONGEST_ACKNOWLEDGEMENT.toNanos();
        answers.forEach((event, answer) -> {
            try {
                answer.get(Math.max(0, deadline - System.nanoTime()), TimeUnit.NANOSECONDS);
                stored.add(event);
            } catch (ExecutionException | TimeoutException e) {
                refused.add(event);
                log.warn("event {} was not stored and will be sent again: {}", event.getId(),
                        e instanceof TimeoutException ? "no answer in time" : e.getCause().toString());
            } catch (InterruptedException e) {
                throw new IllegalStateException("nobody interrupts this thread", e);
            }
        });
        return stored;
    }

    private static BytesMessage message(OutboxEvent event, Object correlationKey) {
        BytesMessage message = JCSMPFactory.onlyInstance().createMessage(BytesMessage.class);
        message.setData(event.getPayload().getBytes(StandardCharsets.UTF_8));
        // Persistent: the broker writes the message to disk before it confirms it.
        message.setDeliveryMode(DeliveryMode.PERSISTENT);
        // Without this, Solace deletes a message that fails too often instead of
        // moving it to the dead message queue.
        message.setDMQEligible(true);
        message.setApplicationMessageId(event.getId().toString());
        message.setCorrelationKey(correlationKey);
        return message;
    }
}
