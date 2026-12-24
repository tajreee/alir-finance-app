package finance.ledger.account;

import finance.ledger.outbox.Outbox;
import finance.ledger.user.LedgerUserRepository;
import finance.ledger.web.NotFoundException;
import java.util.List;
import java.util.UUID;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/** The rules for accounts. Every method is one database transaction. */
@Service
@Transactional
public class AccountService {

    /** The content of ledger.account.changed.v1. */
    record AccountChanged(UUID accountId, UUID userId, int version, String name, AccountType type,
            String currency, long openingBalance, boolean archived) {}

    private final AccountRepository accounts;
    private final LedgerUserRepository users;
    private final Outbox outbox;

    AccountService(AccountRepository accounts, LedgerUserRepository users, Outbox outbox) {
        this.accounts = accounts;
        this.users = users;
        this.outbox = outbox;
    }

    @Transactional(readOnly = true)
    public List<AccountWithBalance> list(UUID userId) {
        return accounts.findAllWithBalance(userId);
    }

    @Transactional(readOnly = true)
    public AccountWithBalance get(UUID userId, UUID id) {
        return accounts.findWithBalance(id, userId).orElseThrow(AccountService::notFound);
    }

    public AccountWithBalance create(UUID userId, String name, AccountType type, long openingBalance) {
        String currency = users.require(userId).getCurrency();
        Account account = accounts.saveAndFlush(new Account(userId, name.strip(), type, currency, openingBalance));
        announce(account);
        return new AccountWithBalance(account, openingBalance);
    }

    /** Changes only what is not null. */
    public AccountWithBalance update(UUID userId, UUID id, String name, Boolean archived) {
        Account account = accounts.findByIdAndUserId(id, userId).orElseThrow(AccountService::notFound);
        int before = account.getVersion();
        if (name != null) {
            account.rename(name.strip());
        }
        if (archived != null) {
            account.setArchived(archived);
        }
        accounts.flush(); // writes the change now, which sets the new version
        if (account.getVersion() != before) {
            announce(account);
        }
        return get(userId, id);
    }

    private void announce(Account a) {
        outbox.add("ledger.account.changed.v1", new AccountChanged(a.getId(), a.getUserId(), a.getVersion(),
                a.getName(), a.getType(), a.getCurrency(), a.getOpeningBalance(), a.isArchived()));
    }

    private static NotFoundException notFound() {
        return new NotFoundException("This account does not exist.");
    }
}
