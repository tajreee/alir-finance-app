package finance.ledger.category;

import jakarta.persistence.Entity;
import jakarta.persistence.EnumType;
import jakarta.persistence.Enumerated;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import jakarta.persistence.Version;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.UUID;

/** What money was earned with or spent on. The kind never changes, or old reports would change too. */
@Entity
@Table(name = "categories")
public class Category {

    @Id
    private UUID id;
    private UUID userId;
    private String name;
    @Enumerated(EnumType.STRING)
    private CategoryKind kind;
    @Enumerated(EnumType.STRING)
    private CategoryIcon icon;
    private boolean archived;
    @Version
    private Integer version;
    private Instant createdAt;

    protected Category() {} // for Hibernate

    Category(UUID userId, String name, CategoryKind kind, CategoryIcon icon) {
        this.id = UUID.randomUUID();
        this.userId = userId;
        this.name = name;
        this.kind = kind;
        this.icon = icon;
        this.createdAt = Instant.now().truncatedTo(ChronoUnit.MICROS);
    }

    void rename(String name) {
        this.name = name;
    }

    void setIcon(CategoryIcon icon) {
        this.icon = icon;
    }

    void setArchived(boolean archived) {
        this.archived = archived;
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

    public CategoryKind getKind() {
        return kind;
    }

    public CategoryIcon getIcon() {
        return icon;
    }

    public boolean isArchived() {
        return archived;
    }

    public Integer getVersion() {
        return version;
    }
}
