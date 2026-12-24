package finance.report.copies;

import jakarta.persistence.Entity;
import jakarta.persistence.EnumType;
import jakarta.persistence.Enumerated;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import java.util.UUID;

/** A copy of an account. Only events change it, so there are no methods to do that here. */
@Entity
@Table(name = "accounts")
public class Account {

    @Id
    private UUID id;
    private UUID userId;
    @Enumerated(EnumType.STRING)
    private AccountType type;
    private long openingBalance;
    private int version;

    protected Account() {} // for Hibernate
}
