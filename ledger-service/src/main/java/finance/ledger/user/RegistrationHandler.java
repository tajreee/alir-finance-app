package finance.ledger.user;

import finance.ledger.category.CategoryService;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/** Prepares the ledger for a new user. */
@Service
public class RegistrationHandler {

    private final ProcessedEvents processed;
    private final LedgerUserRepository users;
    private final CategoryService categories;

    RegistrationHandler(ProcessedEvents processed, LedgerUserRepository users, CategoryService categories) {
        this.processed = processed;
        this.users = users;
        this.categories = categories;
    }

    /**
     * Handles an event once, however often it is delivered. Everything is one database transaction:
     * if creating the categories fails, the event does not count as processed either.
     */
    @Transactional
    public void handle(UserRegistered event) {
        if (!processed.addIfNew(event.eventId())) {
            return;
        }
        var data = event.data();
        if (users.insertIfMissing(data.userId(), data.currency(), data.timezone(), data.version()) == 1) {
            categories.createDefaults(data.userId());
        }
    }
}
