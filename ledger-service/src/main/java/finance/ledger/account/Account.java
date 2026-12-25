package finance.ledger.account;

import jakarta.persistence.Entity;
import jakarta.persistence.EnumType;
import jakarta.persistence.Enumerated;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import jakarta.persistence.Version;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.UUID;

/**
 * A place where money is, such as a wallet or a bank account. It does not store its balance: that is
 * calculated from the transactions, so the two can never disagree.
 */
@Entity
@Table(name = "accounts")
public class Account {

    @Id
    private UUID id;
    private UUID userId;
    private String name;
    @Enumerated(EnumType.STRING)
    private AccountType type;
    private String currency;
    private long openingBalance;
    private boolean archived;
    /** Set aside, so it is not money to spend. */
    private boolean savings;
    /** Hibernate raises this with every change, and refuses a change based on an old version. Null until saved. */
    @Version
    private Integer version;
    private Instant createdAt;

    protected Account() {} // for Hibernate

    Account(UUID userId, String name, AccountType type, String currency, long openingBalance, boolean savings) {
        this.id = UUID.randomUUID();
        this.userId = userId;
        this.name = name;
        this.type = type;
        this.currency = currency;
        this.openingBalance = openingBalance;
        this.savings = savings;
        this.createdAt = Instant.now().truncatedTo(ChronoUnit.MICROS); // what PostgreSQL can store
    }

    void rename(String name) {
        this.name = name;
    }

    void setArchived(boolean archived) {
        this.archived = archived;
    }

    void setSavings(boolean savings) {
        this.savings = savings;
    }

    public UUID getId() {
        return id;
    }

    public UUID getUserId() {
        return userId;
    }

    public String getName() {
        return name;
    }

    public AccountType getType() {
        return type;
    }

    public String getCurrency() {
        return currency;
    }

    public long getOpeningBalance() {
        return openingBalance;
    }

    public boolean isArchived() {
        return archived;
    }

    public boolean isSavings() {
        return savings;
    }

    public Integer getVersion() {
        return version;
    }

    public Instant getCreatedAt() {
        return createdAt;
    }
}
