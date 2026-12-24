package finance.report.reports;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;

import finance.report.copies.AccountType;
import finance.report.copies.Category;
import finance.report.copies.LedgerEvent;
import finance.report.copies.LedgerEventHandler;
import finance.report.copies.Transaction.Type;
import finance.report.support.DatabaseTest;
import java.time.LocalDate;
import java.util.List;
import java.util.UUID;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.test.web.servlet.assertj.MockMvcTester;
import org.springframework.test.web.servlet.assertj.MvcTestResult;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

class ReportTest extends DatabaseTest {

    @Autowired
    private LedgerEventHandler events;
    @Autowired
    private MockMvcTester http;
    @Autowired
    private JsonMapper json;

    private UUID ana;
    private UUID bank;
    private UUID card;
    private UUID salary;
    private UUID food;

    @BeforeEach
    void prepare() {
        ana = UUID.randomUUID();
        bank = account(AccountType.BANK, 1000);
        card = account(AccountType.CREDIT_CARD, -200);
        salary = category("Salary", Category.Kind.INCOME);
        food = category("Food", Category.Kind.EXPENSE);
    }

    private UUID account(AccountType type, long openingBalance) {
        UUID id = UUID.randomUUID();
        events.handle(new LedgerEvent.AccountChanged(id, ana, 0, type, openingBalance));
        return id;
    }

    private UUID category(String name, Category.Kind kind) {
        UUID id = UUID.randomUUID();
        events.handle(new LedgerEvent.CategoryChanged(id, ana, 0, name, kind));
        return id;
    }

    private UUID record(Type type, UUID account, UUID categoryOrAccount, long amount, String date) {
        UUID id = UUID.randomUUID();
        change(id, 0, type, account, categoryOrAccount, amount, date);
        return id;
    }

    private void change(UUID id, int version, Type type, UUID account, UUID categoryOrAccount, long amount, String date) {
        boolean transfer = type == Type.TRANSFER;
        events.handle(new LedgerEvent.TransactionChanged(id, ana, version, type, account,
                transfer ? categoryOrAccount : null, transfer ? null : categoryOrAccount, amount, LocalDate.parse(date)));
    }

    private MvcTestResult get(UUID user, String path) {
        return http.get().uri("/api/v1/reports/" + path).with(jwt().jwt(token -> token.subject(user.toString()))).exchange();
    }

    private JsonNode read(UUID user, String path) {
        MvcTestResult result = get(user, path);
        assertThat(result).hasStatusOk();
        return json.readTree(result.getResponse().getContentAsByteArray());
    }

    private List<String> months(String path) {
        JsonNode report = read(ana, path);
        return (report.isArray() ? report : report.get("months")).valueStream()
                .map(m -> m.valueStream().map(JsonNode::asString).reduce((a, b) -> a + " " + b).orElseThrow()).toList();
    }

    @Test
    void incomeStatement() {
        record(Type.INCOME, bank, salary, 5000, "2026-10-31");
        record(Type.INCOME, bank, salary, 5000, "2026-12-01");
        record(Type.EXPENSE, bank, food, 300, "2026-12-01");
        record(Type.EXPENSE, card, food, 200, "2026-12-31");
        record(Type.EXPENSE, bank, food, 999, "2027-01-01");
        record(Type.TRANSFER, bank, card, 700, "2026-12-15"); // neither income nor expense

        assertThat(months("income-statement?from=2026-10&to=2026-12"))
                .containsExactly("2026-10 5000 0 5000", "2026-11 0 0 0", "2026-12 5000 500 4500");
        JsonNode report = read(ana, "income-statement?from=2026-10&to=2026-12");
        assertThat(report.get("income").asLong()).isEqualTo(10000);
        assertThat(report.get("expenses").asLong()).isEqualTo(500);
        assertThat(report.get("net").asLong()).isEqualTo(9500);
    }

    @Test
    void categories() {
        UUID rent = category("Housing", Category.Kind.EXPENSE);
        record(Type.EXPENSE, bank, rent, 600, "2026-12-01");
        record(Type.EXPENSE, bank, food, 100, "2026-12-02");
        record(Type.EXPENSE, card, food, 200, "2026-12-03");
        record(Type.EXPENSE, bank, food, 5000, "2026-11-30");
        record(Type.INCOME, bank, salary, 5000, "2026-12-01");

        JsonNode report = read(ana, "categories?from=2026-12&to=2026-12");
        assertThat(report.get("total").asLong()).isEqualTo(900);
        assertThat(report.get("categories")).extracting(c -> c.get("name").asString() + " " + c.get("amount").asLong() + " " + c.get("percent").asDouble())
                .containsExactly("Housing 600 66.7", "Food 300 33.3");
        report = read(ana, "categories?from=2026-12&to=2026-12&kind=INCOME");
        assertThat(report.at("/categories/0/name").asString()).isEqualTo("Salary");
        assertThat(read(ana, "categories?from=2020-01&to=2020-01").get("categories")).isEmpty();
    }

    @Test
    void netWorth() {
        record(Type.INCOME, bank, salary, 5000, "2025-03-10"); // long before the report starts
        record(Type.EXPENSE, card, food, 300, "2026-11-20"); // paid by credit card: the debt grows
        record(Type.TRANSFER, bank, card, 500, "2026-12-05"); // the debt is paid
        record(Type.EXPENSE, bank, food, 100, "2026-12-06");
        record(Type.EXPENSE, bank, food, 9999, "2027-01-01"); // after the report

        // month, assets, liabilities, net worth
        assertThat(months("net-worth?from=2026-10&to=2026-12"))
                .containsExactly("2026-10 6000 200 5800", "2026-11 6000 500 5500", "2026-12 5400 0 5400");
        // The same month gives the same numbers, wherever the report starts.
        assertThat(months("net-worth?from=2026-12&to=2026-12")).containsExactly("2026-12 5400 0 5400");
    }

    @Test
    void reportsFollowTheLedger() {
        UUID lunch = record(Type.EXPENSE, bank, food, 300, "2026-12-02");
        change(lunch, 1, Type.EXPENSE, bank, food, 350, "2026-11-02");
        change(lunch, 0, Type.EXPENSE, bank, food, 300, "2026-12-02"); // arrives twice, and late
        assertThat(months("income-statement?from=2026-11&to=2026-12")).containsExactly("2026-11 0 350 -350", "2026-12 0 0 0");

        change(lunch, 2, Type.TRANSFER, bank, card, 350, "2026-11-02");
        assertThat(months("income-statement?from=2026-11&to=2026-11")).containsExactly("2026-11 0 0 0");
        assertThat(months("net-worth?from=2026-11&to=2026-11")).containsExactly("2026-11 650 -150 800");

        events.handle(new LedgerEvent.TransactionDeleted(lunch, ana, 3));
        change(lunch, 2, Type.TRANSFER, bank, card, 350, "2026-11-02");
        assertThat(months("net-worth?from=2026-11&to=2026-11")).containsExactly("2026-11 1000 200 800");

        events.handle(new LedgerEvent.CategoryChanged(food, ana, 2, "Groceries", Category.Kind.EXPENSE));
        events.handle(new LedgerEvent.CategoryChanged(food, ana, 1, "Old name", Category.Kind.EXPENSE));
        record(Type.EXPENSE, bank, food, 1, "2026-12-02");
        assertThat(read(ana, "categories?from=2026-12&to=2026-12").at("/categories/0/name").asString()).isEqualTo("Groceries");
    }

    @Test
    void eventsCanArriveInAnyOrder() {
        UUID deleted = UUID.randomUUID();
        events.handle(new LedgerEvent.TransactionDeleted(deleted, ana, 1));
        change(deleted, 0, Type.EXPENSE, bank, food, 500, "2026-12-02");
        UUID later = UUID.randomUUID();
        record(Type.EXPENSE, bank, later, 40, "2026-12-02");
        JsonNode report = read(ana, "categories?from=2026-12&to=2026-12");
        assertThat(report.get("total").asLong()).isEqualTo(40);
        assertThat(report.at("/categories/0/name").isNull()).isTrue();
        events.handle(new LedgerEvent.CategoryChanged(later, ana, 0, "New", Category.Kind.EXPENSE));
        assertThat(read(ana, "categories?from=2026-12&to=2026-12").at("/categories/0/name").asString()).isEqualTo("New");
    }

    @Test
    void otherUsersSeeNothing() {
        record(Type.EXPENSE, bank, food, 300, "2026-12-02");
        UUID budi = UUID.randomUUID();
        assertThat(read(budi, "income-statement?from=2026-12&to=2026-12").get("expenses").asLong()).isZero();
        assertThat(read(budi, "categories?from=2026-12&to=2026-12").get("categories")).isEmpty();
        assertThat(read(budi, "net-worth?from=2026-12&to=2026-12").at("/0/netWorth").asLong()).isZero();
        assertThat(http.get().uri("/api/v1/reports/net-worth?from=2026-12&to=2026-12")).hasStatus(401);
    }

    @ParameterizedTest
    @CsvSource({
        "income-statement?from=2026-12",
        "income-statement?from=2026-13&to=2026-12",
        "income-statement?from=yesterday&to=2026-12",
        "income-statement?from=2026-12&to=2026-11",
        "income-statement?from=2016-12&to=2026-12",
        "net-worth?from=1969-12&to=1970-01",
        "net-worth?from=999999999-12&to=999999999-12",
        "categories?from=2026-12&to=2026-12&kind=OTHER"
    })
    void refuseImpossibleRanges(String path) {
        assertThat(get(ana, path)).hasStatus(400).hasContentType("application/problem+json");
    }
}
