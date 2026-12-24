package finance.ledger.recurring;

import finance.ledger.transaction.TransactionType;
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

/** Something that happens regularly, such as paying the rent on the first of each month. */
@Entity
@Table(name = "recurring_rules")
public class RecurringRule {

    @Id
    private UUID id;
    private UUID userId;
    @Enumerated(EnumType.STRING)
    private TransactionType type;
    private UUID accountId;
    private UUID toAccountId;
    private UUID categoryId;
    private long amount;
    private String description;
    @Enumerated(EnumType.STRING)
    private Frequency frequency;
    private LocalDate startDate;
    private LocalDate endDate;
    private LocalDate nextDate; // null when the rule has ended
    private boolean paused;
    private String pausedReason; // set when the job paused it, not the user
    @Version
    private Integer version;
    private Instant createdAt;

    protected RecurringRule() {} // for Hibernate

    RecurringRule(UUID userId, RuleDetails details) {
        this.id = UUID.randomUUID();
        this.userId = userId;
        this.createdAt = Instant.now().truncatedTo(ChronoUnit.MICROS);
        change(details);
    }

    final void change(RuleDetails d) {
        type = d.type();
        accountId = d.accountId();
        toAccountId = d.toAccountId();
        categoryId = d.categoryId();
        amount = d.amount();
        description = d.description();
        frequency = d.frequency();
        startDate = d.startDate();
        endDate = d.endDate();
    }

    RuleDetails details() {
        return new RuleDetails(type, accountId, toAccountId, categoryId, amount, description, frequency, startDate, endDate);
    }

    /** The first date of this rule that is not before the given date, or null if it has ended by then. */
    LocalDate firstOnOrAfter(LocalDate date) {
        LocalDate first = frequency.firstOnOrAfter(startDate, date);
        return endDate != null && first.isAfter(endDate) ? null : first;
    }

    void setNextDate(LocalDate nextDate) {
        this.nextDate = nextDate;
    }

    void pause(String reason) {
        paused = true;
        pausedReason = reason;
    }

    void resume() {
        paused = false;
        pausedReason = null;
    }

    public UUID getId() {
        return id;
    }

    public UUID getUserId() {
        return userId;
    }

    public LocalDate getNextDate() {
        return nextDate;
    }

    public boolean isPaused() {
        return paused;
    }

    public String getPausedReason() {
        return pausedReason;
    }

    public Integer getVersion() {
        return version;
    }

    public Instant getCreatedAt() {
        return createdAt;
    }
}
