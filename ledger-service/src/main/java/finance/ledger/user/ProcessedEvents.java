package finance.ledger.user;

import java.util.UUID;
import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Component;

/** Remembers which events were handled. Solace promises "at least once", so an event can arrive twice. */
@Component
class ProcessedEvents {

    private final JdbcClient sql;

    ProcessedEvents(JdbcClient sql) {
        this.sql = sql;
    }

    /** Returns false if the event was handled before. */
    boolean addIfNew(UUID eventId) {
        return sql.sql("INSERT INTO processed_events (event_id) VALUES (?) ON CONFLICT DO NOTHING").param(eventId).update() == 1;
    }
}
