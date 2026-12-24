package finance.ledger.outbox;

import jakarta.persistence.EntityManager;
import java.util.Collection;
import java.util.List;
import java.util.function.Function;
import org.springframework.stereotype.Component;
import org.springframework.transaction.annotation.Transactional;

/** Hands waiting events to a publisher and remembers which ones were sent. */
@Component
public class OutboxReader {

    private static final int BATCH = 50;

    private final EntityManager entities;

    OutboxReader(EntityManager entities) {
        this.entities = entities;
    }

    /**
     * Gives the oldest waiting events to publish, which returns the ones that Solace has confirmed.
     * Only those are marked as sent. The others stay and are tried again.
     *
     * <p>SKIP LOCKED means: leave out events that another copy of this service is sending right now.
     *
     * @return how many events were found
     */
    @Transactional
    public int publishNext(Function<List<OutboxEvent>, Collection<OutboxEvent>> publish) {
        @SuppressWarnings("unchecked")
        List<OutboxEvent> events = entities.createNativeQuery("""
                SELECT id, topic, payload, published_at FROM outbox_events
                WHERE published_at IS NULL ORDER BY position LIMIT :batch
                FOR UPDATE SKIP LOCKED""", OutboxEvent.class)
                .setParameter("batch", BATCH)
                .getResultList();
        if (!events.isEmpty()) {
            publish.apply(events).forEach(OutboxEvent::markPublished); // Hibernate saves this at the end
        }
        return events.size();
    }
}
