package finance.report.copies;

import java.time.LocalDate;
import java.util.UUID;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.Repository;

/**
 * Saves the copies. Each statement means: save it, but only if it is newer than what we have. That
 * makes repeated and late events harmless, so event IDs do not have to be remembered.
 *
 * <p>This is our own SQL, because JPA has nothing for "insert or update if newer" in one step.
 */
interface CopyRepository extends Repository<Transaction, UUID> {

    @Modifying
    @Query(nativeQuery = true, value = """
            INSERT INTO accounts (id, user_id, type, opening_balance, version)
            VALUES (:id, :userId, :type, :openingBalance, :version)
            ON CONFLICT (id) DO UPDATE SET type = excluded.type, opening_balance = excluded.opening_balance, version = excluded.version
            WHERE accounts.version < excluded.version""")
    void saveAccount(UUID id, UUID userId, String type, long openingBalance, int version);

    @Modifying
    @Query(nativeQuery = true, value = """
            INSERT INTO categories (id, user_id, name, kind, version) VALUES (:id, :userId, :name, :kind, :version)
            ON CONFLICT (id) DO UPDATE SET name = excluded.name, kind = excluded.kind, version = excluded.version
            WHERE categories.version < excluded.version""")
    void saveCategory(UUID id, UUID userId, String name, String kind, int version);

    @Modifying
    @Query(nativeQuery = true, value = """
            INSERT INTO transactions (id, user_id, version, deleted, type, account_id, to_account_id, category_id, amount, date)
            VALUES (:id, :userId, :version, false, :type, :accountId, CAST(:toAccountId AS uuid), CAST(:categoryId AS uuid), :amount, :date)
            ON CONFLICT (id) DO UPDATE SET version = excluded.version, deleted = false, type = excluded.type,
                account_id = excluded.account_id, to_account_id = excluded.to_account_id, category_id = excluded.category_id,
                amount = excluded.amount, date = excluded.date
            WHERE transactions.version < excluded.version""")
    void saveTransaction(UUID id, UUID userId, int version, String type, UUID accountId, UUID toAccountId, UUID categoryId,
            long amount, LocalDate date);

    @Modifying
    @Query(nativeQuery = true, value = """
            INSERT INTO transactions (id, user_id, version, deleted) VALUES (:id, :userId, :version, true)
            ON CONFLICT (id) DO UPDATE SET version = excluded.version, deleted = true, type = null, account_id = null,
                to_account_id = null, category_id = null, amount = null, date = null
            WHERE transactions.version < excluded.version""")
    void deleteTransaction(UUID id, UUID userId, int version);
}
