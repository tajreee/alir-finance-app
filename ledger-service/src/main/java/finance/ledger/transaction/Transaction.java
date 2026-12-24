package finance.ledger.transaction;

import jakarta.persistence.Entity;
import jakarta.persistence.EnumType;
import jakarta.persistence.Enumerated;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import jakarta.persistence.Version;
import java.time.Instant;
import java.time.LocalDate;
import java.time.temporal.ChronoUnit;
import java.util.UUID;

/** Money that came in, went out, or moved between two accounts. */
@Entity
@Table(name = "transactions")
public class Transaction {

    @Id
    private UUID id;
    private UUID userId;
    @Enumerated(EnumType.STRING)
    private TransactionType type;
    private UUID accountId;
    private UUID toAccountId; // only for transfers
    private UUID categoryId; // only for income and expenses
    private long amount;
    private String currency;
    private LocalDate date;
    private String description;
    @Version
    private Integer version;
    private Instant createdAt;

    protected Transaction() {} // for Hibernate

    Transaction(UUID id, UUID userId, String currency, TransactionDetails details) {
        this.id = id;
        this.userId = userId;
        this.currency = currency;
        this.createdAt = Instant.now().truncatedTo(ChronoUnit.MICROS);
        change(details);
    }

    final void change(TransactionDetails d) {
        type = d.type();
        accountId = d.accountId();
        toAccountId = d.toAccountId();
        categoryId = d.categoryId();
        amount = d.amount();
        date = d.date();
        description = d.description();
    }

    public UUID getId() {
        return id;
    }

    public UUID getUserId() {
        return userId;
    }

    public TransactionType getType() {
        return type;
    }

    public UUID getAccountId() {
        return accountId;
    }

    public UUID getToAccountId() {
        return toAccountId;
    }

    public UUID getCategoryId() {
        return categoryId;
    }

    public long getAmount() {
        return amount;
    }

    public String getCurrency() {
        return currency;
    }

    public LocalDate getDate() {
        return date;
    }

    public String getDescription() {
        return description;
    }

    public Integer getVersion() {
        return version;
    }

    public Instant getCreatedAt() {
        return createdAt;
    }
}
