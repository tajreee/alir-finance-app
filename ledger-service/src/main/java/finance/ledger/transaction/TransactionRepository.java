package finance.ledger.transaction;

import java.util.Optional;
import java.util.UUID;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.JpaSpecificationExecutor;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;

public interface TransactionRepository extends JpaRepository<Transaction, UUID>, JpaSpecificationExecutor<Transaction> {

    /** What was done for an Idempotency-Key. */
    interface EarlierRequest {
        String getRequestHash();

        UUID getTransactionId();
    }

    Optional<Transaction> findByIdAndUserId(UUID id, UUID userId);

    /**
     * Reserves a key. Returns 0 if it was used before. If another request is using the same key at
     * this moment, PostgreSQL waits until that one is finished, so only one of them can win.
     */
    @Modifying
    @Query(nativeQuery = true, value = """
            INSERT INTO idempotency_keys (user_id, key, request_hash, transaction_id)
            VALUES (:userId, :key, :requestHash, :transactionId)
            ON CONFLICT (user_id, key) DO NOTHING""")
    int reserveKey(UUID userId, String key, String requestHash, UUID transactionId);

    @Query(nativeQuery = true, value = """
            SELECT request_hash AS "requestHash", transaction_id AS "transactionId"
            FROM idempotency_keys WHERE user_id = :userId AND key = :key""")
    EarlierRequest findKey(UUID userId, String key);
}
