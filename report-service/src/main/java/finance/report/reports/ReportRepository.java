package finance.report.reports;

import finance.report.copies.AccountType;
import finance.report.copies.Transaction;
import java.time.LocalDate;
import java.util.List;
import java.util.UUID;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.Repository;

/**
 * Adds things up. These queries are JPQL: like SQL, but with the names of the Java classes. Every
 * query asks for the user, so nobody can see other people's numbers.
 */
interface ReportRepository extends Repository<Transaction, UUID> {

    record MonthTotals(int year, int month, long income, long expenses) {}

    record CategoryTotal(UUID categoryId, String name, long amount) {}

    record OpeningTotal(AccountType type, long amount) {}

    /** How much the accounts of one type went up or down in a month. */
    record Movement(AccountType type, int year, int month, long amount) {}

    /** Transfers are neither income nor expense, so they are left out. */
    @Query("""
            SELECT new finance.report.reports.ReportRepository$MonthTotals(year(t.date), month(t.date),
                sum(CASE WHEN t.type = INCOME THEN t.amount ELSE 0L END),
                sum(CASE WHEN t.type = EXPENSE THEN t.amount ELSE 0L END))
            FROM Transaction t
            WHERE t.userId = :userId AND t.deleted = false AND t.type <> TRANSFER AND t.date BETWEEN :first AND :last
            GROUP BY year(t.date), month(t.date)""")
    List<MonthTotals> monthTotals(UUID userId, LocalDate first, LocalDate last);

    /** LEFT JOIN, because the event about the category can arrive after the transaction. */
    @Query("""
            SELECT new finance.report.reports.ReportRepository$CategoryTotal(t.categoryId, c.name, sum(t.amount))
            FROM Transaction t LEFT JOIN Category c ON c.id = t.categoryId
            WHERE t.userId = :userId AND t.deleted = false AND t.type = :type AND t.date BETWEEN :first AND :last
            GROUP BY t.categoryId, c.name
            ORDER BY sum(t.amount) DESC, t.categoryId""")
    List<CategoryTotal> categoryTotals(UUID userId, Transaction.Type type, LocalDate first, LocalDate last);

    @Query("""
            SELECT new finance.report.reports.ReportRepository$OpeningTotal(a.type, sum(a.openingBalance))
            FROM Account a WHERE a.userId = :userId GROUP BY a.type""")
    List<OpeningTotal> openingTotals(UUID userId);

    /** Income adds to its account. Expenses and transfers take away from it. */
    @Query("""
            SELECT new finance.report.reports.ReportRepository$Movement(a.type, year(t.date), month(t.date),
                sum(CASE WHEN t.type = INCOME THEN t.amount ELSE -t.amount END))
            FROM Transaction t JOIN Account a ON a.id = t.accountId
            WHERE t.userId = :userId AND t.deleted = false AND t.date <= :last
            GROUP BY a.type, year(t.date), month(t.date)""")
    List<Movement> movements(UUID userId, LocalDate last);

    /** The other side of transfers: the account that receives the money. */
    @Query("""
            SELECT new finance.report.reports.ReportRepository$Movement(a.type, year(t.date), month(t.date), sum(t.amount))
            FROM Transaction t JOIN Account a ON a.id = t.toAccountId
            WHERE t.userId = :userId AND t.deleted = false AND t.date <= :last
            GROUP BY a.type, year(t.date), month(t.date)""")
    List<Movement> incomingTransfers(UUID userId, LocalDate last);
}
