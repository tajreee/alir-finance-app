package finance.ledger.outbox;

import jakarta.persistence.EntityManager;
import java.time.Instant;
import java.util.UUID;
import org.springframework.stereotype.Component;
import org.springframework.transaction.annotation.Propagation;
import org.springframework.transaction.annotation.Transactional;
import tools.jackson.databind.json.JsonMapper;

/** Saves events next to the change they announce. */
@Component
public class Outbox {

    /** The part that every event has in common. See contracts/events. */
    record Envelope(UUID eventId, String eventType, Instant occurredAt, Object data) {}

    private final EntityManager entities;
    private final JsonMapper json;

    Outbox(EntityManager entities, JsonMapper json) {
        this.entities = entities;
        this.json = json;
    }

    /**
     * Saves an event, such as "ledger.account.changed.v1" for the topic finance/ledger/account/changed/v1.
     *
     * <p>MANDATORY means that this fails outside of a transaction. The event and the change must be
     * saved together or not at all.
     */
    @Transactional(propagation = Propagation.MANDATORY)
    public void add(String eventType, Object data) {
        UUID id = UUID.randomUUID();
        String payload = json.writeValueAsString(new Envelope(id, eventType, Instant.now(), data));
        entities.persist(new OutboxEvent(id, "finance/" + eventType.replace('.', '/'), payload));
    }
}
