package finance.ledger.recurring;

import jakarta.persistence.LockModeType;
import jakarta.persistence.QueryHint;
import java.time.LocalDate;
import java.util.List;
import java.util.Optional;
import java.util.UUID;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Lock;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.jpa.repository.QueryHints;

public interface RecurringRuleRepository extends JpaRepository<RecurringRule, UUID> {

    Optional<RecurringRule> findByIdAndUserId(UUID id, UUID userId);

    List<RecurringRule> findByUserIdOrderByCreatedAtAscIdAsc(UUID userId);

    @Query("SELECT r.id FROM RecurringRule r WHERE r.paused = false AND r.nextDate <= :date ORDER BY r.nextDate, r.id")
    List<UUID> findDue(LocalDate date);

    /**
     * Reads a rule and locks it until the end of the transaction. Empty if another copy of this
     * service is working on it now: a lock timeout of -2 is Hibernate's way to say SKIP LOCKED.
     */
    @Lock(LockModeType.PESSIMISTIC_WRITE)
    @QueryHints(@QueryHint(name = "jakarta.persistence.lock.timeout", value = "-2"))
    @Query("SELECT r FROM RecurringRule r WHERE r.id = :id")
    Optional<RecurringRule> findAndLock(UUID id);

    /** Remembers that a rule was carried out for a date. Returns 0 if that already happened. */
    @Modifying
    @Query(nativeQuery = true, value = """
            INSERT INTO recurring_occurrences (rule_id, date) VALUES (:ruleId, :date) ON CONFLICT DO NOTHING""")
    int addOccurrence(UUID ruleId, LocalDate date);

    @Query(nativeQuery = true, value = "SELECT EXISTS (SELECT 1 FROM recurring_occurrences WHERE rule_id = :ruleId AND date = :date)")
    boolean hasOccurrence(UUID ruleId, LocalDate date);
}
