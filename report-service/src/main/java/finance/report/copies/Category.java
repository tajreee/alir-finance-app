package finance.report.copies;

import jakarta.persistence.Entity;
import jakarta.persistence.EnumType;
import jakarta.persistence.Enumerated;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import java.util.UUID;

/** A copy of a category. */
@Entity
@Table(name = "categories")
public class Category {

    public enum Kind {
        INCOME,
        EXPENSE
    }

    @Id
    private UUID id;
    private UUID userId;
    private String name;
    @Enumerated(EnumType.STRING)
    private Kind kind;
    private int version;

    protected Category() {} // for Hibernate
}
