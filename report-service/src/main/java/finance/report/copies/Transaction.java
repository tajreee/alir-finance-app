package finance.report.copies;

import jakarta.persistence.Entity;
import jakarta.persistence.EnumType;
import jakarta.persistence.Enumerated;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import java.time.LocalDate;
import java.util.UUID;

/** A copy of a transaction. If it was deleted, everything after "deleted" is empty. */
@Entity
@Table(name = "transactions")
public class Transaction {

    public enum Type {
        INCOME,
        EXPENSE,
        TRANSFER
    }

    @Id
    private UUID id;
    private UUID userId;
    private int version;
    private boolean deleted;
    @Enumerated(EnumType.STRING)
    private Type type;
    private UUID accountId;
    private UUID toAccountId;
    private UUID categoryId;
    private Long amount;
    private LocalDate date;

    protected Transaction() {} // for Hibernate
}
