package finance.report.reports;

import finance.report.copies.Transaction;
import finance.report.reports.ReportRepository.CategoryTotal;
import finance.report.reports.ReportRepository.MonthTotals;
import finance.report.reports.ReportRepository.Movement;
import java.time.YearMonth;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.UUID;
import java.util.stream.Stream;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/** Calculates the reports. All amounts are in minor units, as in the ledger. */
@Service
@Transactional(readOnly = true)
public class ReportService {

    /** What came in and went out in a month. */
    public record MonthResult(YearMonth month, long income, long expenses) {
        public long net() {
            return income - expenses;
        }
    }

    /** What you have, what you owe, and the difference, at the end of a month. */
    public record NetWorth(YearMonth month, long assets, long liabilities) {
        public long netWorth() {
            return assets - liabilities;
        }
    }

    private final ReportRepository reports;

    ReportService(ReportRepository reports) {
        this.reports = reports;
    }

    /** One entry per month, also for months in which nothing happened. */
    public List<MonthResult> incomeStatement(UUID userId, YearMonth from, YearMonth to) {
        var byMonth = new HashMap<YearMonth, MonthTotals>();
        for (MonthTotals t : reports.monthTotals(userId, from.atDay(1), to.atEndOfMonth())) {
            byMonth.put(YearMonth.of(t.year(), t.month()), t);
        }
        return months(from, to)
                .map(month -> {
                    MonthTotals t = byMonth.get(month);
                    return t == null ? new MonthResult(month, 0, 0) : new MonthResult(month, t.income(), t.expenses());
                })
                .toList();
    }

    /** Largest first. */
    public List<CategoryTotal> byCategory(UUID userId, Transaction.Type type, YearMonth from, YearMonth to) {
        return reports.categoryTotals(userId, type, from.atDay(1), to.atEndOfMonth());
    }

    /**
     * Net worth at the end of each month. Everything that happened before the first month counts too.
     * An opening balance has no date, so it counts from the beginning.
     */
    public List<NetWorth> netWorth(UUID userId, YearMonth from, YearMonth to) {
        long assets = 0;
        long liabilities = 0;
        for (var opening : reports.openingTotals(userId)) {
            if (opening.type().isLiability()) {
                liabilities -= opening.amount(); // the balance of a debt is negative
            } else {
                assets += opening.amount();
            }
        }
        var assetChanges = new HashMap<YearMonth, Long>();
        var liabilityChanges = new HashMap<YearMonth, Long>();
        Stream.of(reports.movements(userId, to.atEndOfMonth()), reports.incomingTransfers(userId, to.atEndOfMonth()))
                .flatMap(List::stream)
                .forEach(m -> (m.type().isLiability() ? liabilityChanges : assetChanges).merge(monthOrBefore(m, from), m.amount(), Long::sum));

        assets += assetChanges.getOrDefault(from.minusMonths(1), 0L);
        liabilities -= liabilityChanges.getOrDefault(from.minusMonths(1), 0L);
        var result = new ArrayList<NetWorth>();
        for (YearMonth month : months(from, to).toList()) {
            assets += assetChanges.getOrDefault(month, 0L);
            liabilities -= liabilityChanges.getOrDefault(month, 0L);
            result.add(new NetWorth(month, assets, liabilities));
        }
        return result;
    }

    /** Puts everything before the first month together in the month before it. */
    private static YearMonth monthOrBefore(Movement m, YearMonth from) {
        YearMonth month = YearMonth.of(m.year(), m.month());
        return month.isBefore(from) ? from.minusMonths(1) : month;
    }

    private static Stream<YearMonth> months(YearMonth from, YearMonth to) {
        return Stream.iterate(from, month -> !month.isAfter(to), month -> month.plusMonths(1));
    }
}
