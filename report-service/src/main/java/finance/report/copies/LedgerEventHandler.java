package finance.report.copies;

import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/** Keeps the copies up to date. */
@Service
public class LedgerEventHandler {

    private final CopyRepository copies;

    LedgerEventHandler(CopyRepository copies) {
        this.copies = copies;
    }

    @Transactional
    public void handle(LedgerEvent event) {
        switch (event) {
            case LedgerEvent.AccountChanged a ->
                copies.saveAccount(a.accountId(), a.userId(), a.type().name(), a.openingBalance(), a.version());
            case LedgerEvent.CategoryChanged c ->
                copies.saveCategory(c.categoryId(), c.userId(), c.name(), c.kind().name(), c.version());
            case LedgerEvent.TransactionChanged t ->
                copies.saveTransaction(t.transactionId(), t.userId(), t.version(), t.type().name(), t.accountId(),
                        t.toAccountId(), t.categoryId(), t.amount(), t.date());
            case LedgerEvent.TransactionDeleted t -> copies.deleteTransaction(t.transactionId(), t.userId(), t.version());
        }
    }
}
