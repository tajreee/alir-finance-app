package finance.ledger.transaction;

import static finance.ledger.transaction.TransactionType.INCOME;
import static finance.ledger.transaction.TransactionType.TRANSFER;

import com.fasterxml.jackson.annotation.JsonInclude;
import finance.ledger.account.Account;
import finance.ledger.account.AccountRepository;
import finance.ledger.category.Category;
import finance.ledger.category.CategoryKind;
import finance.ledger.category.CategoryRepository;
import finance.ledger.outbox.Outbox;
import finance.ledger.user.LedgerUserRepository;
import finance.ledger.web.ConflictException;
import finance.ledger.web.InvalidFieldException;
import finance.ledger.web.NotFoundException;
import jakarta.persistence.criteria.Predicate;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.LocalDate;
import java.util.ArrayList;
import java.util.HexFormat;
import java.util.UUID;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Sort;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/** The rules for transactions. Every method is one database transaction. */
@Service
@Transactional
public class TransactionService {

    private static final LocalDate FIRST_DATE = LocalDate.of(1970, 1, 1);
    private static final LocalDate LAST_DATE = LocalDate.of(2100, 12, 31);
    private static final Sort NEWEST_FIRST = Sort.by(Sort.Direction.DESC, "date", "createdAt", "id");

    /** What to search for. A null means: do not filter on this. */
    public record Filter(LocalDate from, LocalDate to, UUID accountId, UUID categoryId) {}

    /**
     * The content of ledger.transaction.created.v1 and updated.v1. The description is left out,
     * because it is private and no other service needs it.
     */
    @JsonInclude(JsonInclude.Include.NON_NULL)
    record TransactionChanged(UUID transactionId, UUID userId, int version, TransactionType type, UUID accountId,
            UUID toAccountId, UUID categoryId, long amount, String currency, LocalDate date) {}

    /** The content of ledger.transaction.deleted.v1. */
    record TransactionDeleted(UUID transactionId, UUID userId, int version) {}

    private final TransactionRepository transactions;
    private final AccountRepository accounts;
    private final CategoryRepository categories;
    private final LedgerUserRepository users;
    private final Outbox outbox;

    TransactionService(TransactionRepository transactions, AccountRepository accounts, CategoryRepository categories,
            LedgerUserRepository users, Outbox outbox) {
        this.transactions = transactions;
        this.accounts = accounts;
        this.categories = categories;
        this.users = users;
        this.outbox = outbox;
    }

    @Transactional(readOnly = true)
    public Page<Transaction> list(UUID userId, Filter filter, int page, int size) {
        return transactions.findAll((t, query, sql) -> {
            var conditions = new ArrayList<Predicate>();
            conditions.add(sql.equal(t.get("userId"), userId));
            if (filter.from() != null) {
                conditions.add(sql.greaterThanOrEqualTo(t.get("date"), filter.from()));
            }
            if (filter.to() != null) {
                conditions.add(sql.lessThanOrEqualTo(t.get("date"), filter.to()));
            }
            if (filter.accountId() != null) {
                conditions.add(sql.or(sql.equal(t.get("accountId"), filter.accountId()),
                        sql.equal(t.get("toAccountId"), filter.accountId())));
            }
            if (filter.categoryId() != null) {
                conditions.add(sql.equal(t.get("categoryId"), filter.categoryId()));
            }
            return sql.and(conditions.toArray(Predicate[]::new));
        }, PageRequest.of(page, size, NEWEST_FIRST));
    }

    @Transactional(readOnly = true)
    public Transaction get(UUID userId, UUID id) {
        return transactions.findByIdAndUserId(id, userId).orElseThrow(TransactionService::notFound);
    }

    /**
     * Records a transaction. With a key, repeating the same request returns the first result instead
     * of recording it again. That makes a retry safe when the answer got lost on the way.
     */
    public Transaction create(UUID userId, TransactionDetails details, String idempotencyKey) {
        String currency = users.require(userId).getCurrency();
        UUID id = UUID.randomUUID();
        if (idempotencyKey != null) {
            String hash = hash(details);
            if (transactions.reserveKey(userId, idempotencyKey, hash, id) == 0) {
                var earlier = transactions.findKey(userId, idempotencyKey);
                if (!earlier.getRequestHash().equals(hash)) {
                    throw new ConflictException("This Idempotency-Key was already used for a different request.");
                }
                return transactions.findByIdAndUserId(earlier.getTransactionId(), userId)
                        .orElseThrow(() -> new ConflictException("This transaction was already recorded, and deleted since."));
            }
        }
        check(userId, details, null);
        Transaction transaction = transactions.saveAndFlush(new Transaction(id, userId, currency, details));
        announce("ledger.transaction.created.v1", transaction);
        return transaction;
    }

    public Transaction update(UUID userId, UUID id, TransactionDetails details) {
        Transaction transaction = get(userId, id);
        check(userId, details, transaction);
        int before = transaction.getVersion();
        transaction.change(details);
        transactions.flush(); // writes the change now, which sets the new version
        if (transaction.getVersion() != before) {
            announce("ledger.transaction.updated.v1", transaction);
        }
        return transaction;
    }

    public void delete(UUID userId, UUID id) {
        Transaction transaction = get(userId, id);
        transactions.delete(transaction);
        transactions.flush();
        outbox.add("ledger.transaction.deleted.v1", new TransactionDeleted(id, userId, transaction.getVersion() + 1));
    }

    /** Checks whether this could be recorded now, without recording it. */
    @Transactional(readOnly = true)
    public void check(UUID userId, TransactionDetails details) {
        check(userId, details, null);
    }

    /**
     * Checks what depends on other data. An archived account or category cannot be used, unless the
     * transaction already had it before.
     */
    private void check(UUID userId, TransactionDetails d, Transaction before) {
        if (d.date().isBefore(FIRST_DATE) || d.date().isAfter(LAST_DATE)) {
            throw new InvalidFieldException("date", "must be between " + FIRST_DATE + " and " + LAST_DATE);
        }
        checkAccount(userId, "accountId", d.accountId(), before);
        if (d.type() == TRANSFER) {
            if (d.categoryId() != null) {
                throw new InvalidFieldException("categoryId", "must be empty for a transfer");
            }
            if (d.toAccountId() == null || d.toAccountId().equals(d.accountId())) {
                throw new InvalidFieldException("toAccountId", "must be another account for a transfer");
            }
            checkAccount(userId, "toAccountId", d.toAccountId(), before);
            return;
        }
        if (d.toAccountId() != null) {
            throw new InvalidFieldException("toAccountId", "is only for transfers");
        }
        if (d.categoryId() == null) {
            throw new InvalidFieldException("categoryId", "must not be empty for income and expenses");
        }
        Category category = categories.findByIdAndUserId(d.categoryId(), userId)
                .orElseThrow(() -> new InvalidFieldException("categoryId", "does not exist"));
        if (category.getKind() != (d.type() == INCOME ? CategoryKind.INCOME : CategoryKind.EXPENSE)) {
            throw new InvalidFieldException("categoryId", "is a category for " + category.getKind());
        }
        if (category.isArchived() && (before == null || !category.getId().equals(before.getCategoryId()))) {
            throw new InvalidFieldException("categoryId", "is archived");
        }
    }

    private void checkAccount(UUID userId, String field, UUID id, Transaction before) {
        Account account = accounts.findByIdAndUserId(id, userId)
                .orElseThrow(() -> new InvalidFieldException(field, "does not exist"));
        boolean alreadyUsed = before != null && (id.equals(before.getAccountId()) || id.equals(before.getToAccountId()));
        if (account.isArchived() && !alreadyUsed) {
            throw new InvalidFieldException(field, "is archived");
        }
    }

    private void announce(String eventType, Transaction t) {
        outbox.add(eventType, new TransactionChanged(t.getId(), t.getUserId(), t.getVersion(), t.getType(),
                t.getAccountId(), t.getToAccountId(), t.getCategoryId(), t.getAmount(), t.getCurrency(), t.getDate()));
    }

    /** A fingerprint of the request, so the table does not contain descriptions a second time. */
    private static String hash(TransactionDetails details) {
        try {
            var sha256 = MessageDigest.getInstance("SHA-256");
            return HexFormat.of().formatHex(sha256.digest(details.toString().getBytes(StandardCharsets.UTF_8)));
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e); // every Java has SHA-256
        }
    }

    private static NotFoundException notFound() {
        return new NotFoundException("This transaction does not exist.");
    }
}
