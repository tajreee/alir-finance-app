package finance.ledger.account;

import java.util.List;
import java.util.Optional;
import java.util.UUID;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;

/** Every query asks for the user too. Without that, a user could read other people's accounts. */
public interface AccountRepository extends JpaRepository<Account, UUID> {

    /** Opening balance, plus income and incoming transfers, minus expenses and outgoing transfers. */
    String WITH_BALANCE = """
            SELECT new finance.ledger.account.AccountWithBalance(a, a.openingBalance
                + coalesce((SELECT sum(CASE WHEN t.type = finance.ledger.transaction.TransactionType.INCOME
                                            THEN t.amount ELSE -t.amount END)
                            FROM Transaction t WHERE t.accountId = a.id), 0L)
                + coalesce((SELECT sum(t.amount) FROM Transaction t WHERE t.toAccountId = a.id), 0L))
            FROM Account a WHERE a.userId = :userId""";

    Optional<Account> findByIdAndUserId(UUID id, UUID userId);

    @Query(WITH_BALANCE + " ORDER BY a.createdAt, a.id")
    List<AccountWithBalance> findAllWithBalance(UUID userId);

    @Query(WITH_BALANCE + " AND a.id = :id")
    Optional<AccountWithBalance> findWithBalance(UUID id, UUID userId);
}
