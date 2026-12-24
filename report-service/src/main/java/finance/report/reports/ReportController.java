package finance.report.reports;

import finance.report.copies.Category;
import finance.report.copies.Transaction;
import finance.report.security.CurrentUser;
import finance.report.web.InvalidFieldException;
import java.time.YearMonth;
import java.time.temporal.ChronoUnit;
import java.util.List;
import java.util.UUID;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

/** All reports are for a range of months, such as from=2026-01 and to=2026-12. */
@RestController
@RequestMapping("/api/v1/reports")
class ReportController {

    private static final int MAX_MONTHS = 120;

    record MonthRow(YearMonth month, long income, long expenses, long net) {}

    record IncomeStatement(long income, long expenses, long net, List<MonthRow> months) {}

    /** The name is empty for a moment if the event about a new category has not arrived yet. */
    record CategoryRow(UUID categoryId, String name, long amount, double percent) {}

    record CategoryReport(Category.Kind kind, long total, List<CategoryRow> categories) {}

    record NetWorthRow(YearMonth month, long assets, long liabilities, long netWorth) {}

    private final ReportService reports;

    ReportController(ReportService reports) {
        this.reports = reports;
    }

    @GetMapping("/income-statement")
    IncomeStatement incomeStatement(@CurrentUser UUID userId, @RequestParam YearMonth from, @RequestParam YearMonth to) {
        checkRange(from, to);
        List<MonthRow> months = reports.incomeStatement(userId, from, to).stream()
                .map(m -> new MonthRow(m.month(), m.income(), m.expenses(), m.net())).toList();
        long income = months.stream().mapToLong(MonthRow::income).sum();
        long expenses = months.stream().mapToLong(MonthRow::expenses).sum();
        return new IncomeStatement(income, expenses, income - expenses, months);
    }

    @GetMapping("/categories")
    CategoryReport categories(@CurrentUser UUID userId, @RequestParam YearMonth from, @RequestParam YearMonth to,
            @RequestParam(defaultValue = "EXPENSE") Category.Kind kind) {
        checkRange(from, to);
        var totals = reports.byCategory(userId, Transaction.Type.valueOf(kind.name()), from, to);
        long total = totals.stream().mapToLong(ReportRepository.CategoryTotal::amount).sum();
        return new CategoryReport(kind, total, totals.stream()
                .map(c -> new CategoryRow(c.categoryId(), c.name(), c.amount(), Math.round(1000.0 * c.amount() / total) / 10.0))
                .toList());
    }

    @GetMapping("/net-worth")
    List<NetWorthRow> netWorth(@CurrentUser UUID userId, @RequestParam YearMonth from, @RequestParam YearMonth to) {
        checkRange(from, to);
        return reports.netWorth(userId, from, to).stream()
                .map(n -> new NetWorthRow(n.month(), n.assets(), n.liabilities(), n.netWorth())).toList();
    }

    private static void checkRange(YearMonth from, YearMonth to) {
        if (from.getYear() < 1970 || from.getYear() > 2100) {
            throw new InvalidFieldException("from", "must be between 1970-01 and 2100-12");
        }
        long months = ChronoUnit.MONTHS.between(from, to) + 1;
        if (months < 1 || months > MAX_MONTHS) {
            throw new InvalidFieldException("to", "must be 0 to " + (MAX_MONTHS - 1) + " months after from");
        }
    }
}
