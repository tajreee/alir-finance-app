package finance.ledger.user;

import jakarta.persistence.Entity;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import java.util.UUID;

/**
 * What the ledger knows about a user: a copy of data that user-service owns. It only changes
 * through events, so nothing here can be edited.
 */
@Entity
@Table(name = "users")
public class LedgerUser {

    @Id
    private UUID id;
    private String currency;
    private String timezone;
    private int version;

    protected LedgerUser() {} // for Hibernate

    public UUID getId() {
        return id;
    }

    public String getCurrency() {
        return currency;
    }

    public String getTimezone() {
        return timezone;
    }
}
