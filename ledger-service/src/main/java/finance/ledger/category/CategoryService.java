package finance.ledger.category;

import finance.ledger.outbox.Outbox;
import finance.ledger.user.LedgerUserRepository;
import finance.ledger.web.ConflictException;
import finance.ledger.web.NotFoundException;
import java.util.List;
import java.util.UUID;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/** The rules for categories. Every method is one database transaction. */
@Service
@Transactional
public class CategoryService {

    private record Default(String name, CategoryKind kind, CategoryIcon icon) {}

    private static final List<Default> DEFAULTS = List.of(
            new Default("Salary", CategoryKind.INCOME, CategoryIcon.WORK),
            new Default("Other income", CategoryKind.INCOME, CategoryIcon.MONEY),
            new Default("Food", CategoryKind.EXPENSE, CategoryIcon.FOOD),
            new Default("Transport", CategoryKind.EXPENSE, CategoryIcon.TRANSPORT),
            new Default("Housing", CategoryKind.EXPENSE, CategoryIcon.HOME),
            new Default("Bills", CategoryKind.EXPENSE, CategoryIcon.BILLS),
            new Default("Shopping", CategoryKind.EXPENSE, CategoryIcon.SHOPPING),
            new Default("Health", CategoryKind.EXPENSE, CategoryIcon.HEALTH),
            new Default("Entertainment", CategoryKind.EXPENSE, CategoryIcon.ENTERTAINMENT),
            new Default("Other expenses", CategoryKind.EXPENSE, CategoryIcon.GIFT));

    /** The content of ledger.category.changed.v1. Without the icon: no other service needs it. */
    record CategoryChanged(UUID categoryId, UUID userId, int version, String name, CategoryKind kind, boolean archived) {}

    private final CategoryRepository categories;
    private final LedgerUserRepository users;
    private final Outbox outbox;

    CategoryService(CategoryRepository categories, LedgerUserRepository users, Outbox outbox) {
        this.categories = categories;
        this.users = users;
        this.outbox = outbox;
    }

    @Transactional(readOnly = true)
    public List<Category> list(UUID userId) {
        return categories.findByUserIdOrderByKindAscNameAsc(userId);
    }

    public Category create(UUID userId, String name, CategoryKind kind, CategoryIcon icon) {
        users.require(userId);
        return save(new Category(userId, name.strip(), kind, icon));
    }

    /** Gives a new user something to start with. */
    public void createDefaults(UUID userId) {
        DEFAULTS.forEach(d -> save(new Category(userId, d.name(), d.kind(), d.icon())));
    }

    /** Changes only what is not null. */
    public Category update(UUID userId, UUID id, String name, CategoryIcon icon, Boolean archived) {
        Category category = categories.findByIdAndUserId(id, userId)
                .orElseThrow(() -> new NotFoundException("This category does not exist."));
        int before = category.getVersion();
        if (name != null) {
            category.rename(name.strip());
        }
        if (icon != null) {
            category.setIcon(icon);
        }
        if (archived != null) {
            category.setArchived(archived);
        }
        return save(category, before);
    }

    private Category save(Category category) {
        return save(category, -1);
    }

    private Category save(Category category, int versionBefore) {
        Category saved;
        try {
            saved = categories.saveAndFlush(category);
        } catch (DataIntegrityViolationException e) {
            // The only rule that valid input can break is the unique name.
            throw new ConflictException("You already have a category with this name.");
        }
        if (saved.getVersion() != versionBefore) {
            outbox.add("ledger.category.changed.v1", new CategoryChanged(saved.getId(), saved.getUserId(),
                    saved.getVersion(), saved.getName(), saved.getKind(), saved.isArchived()));
        }
        return saved;
    }
}
