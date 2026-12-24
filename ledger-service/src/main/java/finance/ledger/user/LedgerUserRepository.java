package finance.ledger.user;

import java.util.UUID;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;

public interface LedgerUserRepository extends JpaRepository<LedgerUser, UUID> {

    /** Adds a user. Returns 0 if the user already exists. */
    @Modifying
    @Query(nativeQuery = true, value = """
            INSERT INTO users (id, currency, timezone, version) VALUES (:id, :currency, :timezone, :version)
            ON CONFLICT (id) DO NOTHING""")
    int insertIfMissing(UUID id, String currency, String timezone, int version);

    @Modifying
    @Query("""
            UPDATE LedgerUser u SET u.currency = :currency, u.timezone = :timezone, u.version = :version
            WHERE u.id = :id AND u.version < :version""")
    void updateIfNewer(UUID id, String currency, String timezone, int version);

    /** Returns the user, or fails if the event about the registration has not arrived yet. */
    default LedgerUser require(UUID id) {
        return findById(id).orElseThrow(UserNotReadyException::new);
    }
}
