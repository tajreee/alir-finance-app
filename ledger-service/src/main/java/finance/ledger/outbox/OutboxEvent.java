package finance.ledger.outbox;

import jakarta.persistence.Entity;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import java.time.Instant;
import java.util.UUID;

/** An event that is waiting to be sent, or was sent if publishedAt is set. */
@Entity
@Table(name = "outbox_events")
public class OutboxEvent {

    @Id
    private UUID id;
    private String topic;
    private String payload;
    private Instant publishedAt;

    protected OutboxEvent() {} // for Hibernate

    OutboxEvent(UUID id, String topic, String payload) {
        this.id = id;
        this.topic = topic;
        this.payload = payload;
    }

    public UUID getId() {
        return id;
    }

    public String getTopic() {
        return topic;
    }

    public String getPayload() {
        return payload;
    }

    void markPublished() {
        publishedAt = Instant.now();
    }
}
