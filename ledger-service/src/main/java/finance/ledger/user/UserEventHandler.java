package finance.ledger.user;

import finance.ledger.category.CategoryService;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/** Keeps the ledger's copy of the users up to date. */
@Service
public class UserEventHandler {

    private final ProcessedEvents processed;
    private final LedgerUserRepository users;
    private final CategoryService categories;

    UserEventHandler(ProcessedEvents processed, LedgerUserRepository users, CategoryService categories) {
        this.processed = processed;
        this.users = users;
        this.categories = categories;
    }

    /**
     * Handles an event once, however often it is delivered. Everything is one database transaction:
     * if creating the categories fails, the event does not count as processed either.
     */
    @Transactional
    public void handle(UserEvent event) {
        if (!processed.addIfNew(event.eventId())) {
            return;
        }
        var data = event.data();
        if (users.insertIfMissing(data.userId(), data.currency(), data.timezone(), data.version()) == 1) {
            categories.createDefaults(data.userId());
        } else {
            // Does nothing if the event is older than what we have. Events can
            // arrive in the wrong order, for example after one was tried again.
            users.updateIfNewer(data.userId(), data.currency(), data.timezone(), data.version());
        }
    }
}
