package finance.ledger;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import finance.ledger.support.ApiTest;
import java.util.ArrayList;
import java.util.UUID;
import java.util.concurrent.Callable;
import java.util.concurrent.Executors;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.dao.DataIntegrityViolationException;
import org.springframework.http.HttpMethod;

class TransactionTest extends ApiTest {

    private String bank;
    private String cash;
    private String food;
    private String salary;

    @BeforeEach
    void prepare() {
        bank = account(ana, "BCA", 1000);
        cash = account(ana, "Cash", 0);
        food = category(ana, "Food", "EXPENSE");
        salary = category(ana, "Salary", "INCOME");
    }

    private static String entry(String type, String account, String category, long amount, String date) {
        return "{'type':'%s','accountId':'%s','categoryId':'%s','amount':%d,'date':'%s'}".formatted(type, account, category, amount, date);
    }

    private static String transfer(String from, String to, long amount) {
        return "{'type':'TRANSFER','accountId':'%s','toAccountId':'%s','amount':%d,'date':'2026-12-24'}".formatted(from, to, amount);
    }

    private String record(String body) {
        return ok(post(ana, "/transactions", body)).get("id").asString();
    }

    @Test
    void balancesFollowEveryChange() {
        record(entry("INCOME", bank, salary, 5000, "2026-12-01"));
        String lunch = record(entry("EXPENSE", bank, food, 300, "2026-12-02"));
        String withdrawal = record(transfer(bank, cash, 700));
        assertThat(balance(ana, bank)).isEqualTo(1000 + 5000 - 300 - 700);
        assertThat(balance(ana, cash)).isEqualTo(700);

        // The lunch was paid in cash, and cost more.
        ok(send(HttpMethod.PUT, ana, "/transactions/" + lunch, entry("EXPENSE", cash, food, 350, "2026-12-02")));
        assertThat(balance(ana, bank)).isEqualTo(1000 + 5000 - 700);
        assertThat(balance(ana, cash)).isEqualTo(700 - 350);

        assertThat(send(HttpMethod.DELETE, ana, "/transactions/" + withdrawal, null)).hasStatus(204);
        assertThat(balance(ana, bank)).isEqualTo(1000 + 5000);
        assertThat(balance(ana, cash)).isEqualTo(-350);
        problem(get(ana, "/transactions/" + withdrawal), 404);
        assertThat(ok(get(ana, "/accounts"))).extracting(a -> a.get("balance").asLong()).containsExactly(6000L, -350L);
    }

    @Test
    void everyChangeIsAnnounced() {
        String id = record(entry("EXPENSE", bank, food, 300, "2026-12-02").replace("}", ",'description':'lunch with Budi'}"));
        String change = transfer(bank, cash, 300);
        ok(send(HttpMethod.PUT, ana, "/transactions/" + id, change));
        ok(send(HttpMethod.PUT, ana, "/transactions/" + id, change)); // nothing changes, so no event
        send(HttpMethod.DELETE, ana, "/transactions/" + id, null);

        var events = events(ana).stream().filter(e -> e.data().has("transactionId")).toList();
        assertThat(events).extracting(e -> e.topic() + " " + e.data().get("version").asInt()).containsExactly(
                "finance/ledger/transaction/created/v1 0",
                "finance/ledger/transaction/updated/v1 1",
                "finance/ledger/transaction/deleted/v1 2");
        assertThat(events.toString()).doesNotContain("lunch");
    }

    @Test
    void refuseImpossibleTransactions() {
        UUID budi = newUser();
        String budisAccount = account(budi, "Mandiri", 0);
        String budisCategory = category(budi, "Food", "EXPENSE");
        String none = UUID.randomUUID().toString();

        assertField("accountId", entry("EXPENSE", none, food, 1, "2026-12-24"));
        assertField("accountId", entry("EXPENSE", budisAccount, food, 1, "2026-12-24"));
        assertField("categoryId", entry("EXPENSE", bank, budisCategory, 1, "2026-12-24"));
        assertField("categoryId", entry("EXPENSE", bank, salary, 1, "2026-12-24"));
        assertField("categoryId", "{'type':'EXPENSE','accountId':'%s','amount':1,'date':'2026-12-24'}".formatted(bank));
        assertField("toAccountId", transfer(bank, budisAccount, 1));
        assertField("toAccountId", transfer(bank, bank, 1));
        assertField("toAccountId", "{'type':'TRANSFER','accountId':'%s','amount':1,'date':'2026-12-24'}".formatted(bank));
        assertField("categoryId", transfer(bank, cash, 1).replace("}", ",'categoryId':'" + food + "'}"));
        assertField("toAccountId", entry("EXPENSE", bank, food, 1, "2026-12-24").replace("}", ",'toAccountId':'" + cash + "'}"));
        assertField("amount", entry("EXPENSE", bank, food, 0, "2026-12-24"));
        assertField("amount", entry("EXPENSE", bank, food, -5, "2026-12-24"));
        assertField("amount", entry("EXPENSE", bank, food, 100000000000001L, "2026-12-24"));
        assertField("date", entry("EXPENSE", bank, food, 1, "1969-12-31"));
        assertField("description", entry("EXPENSE", bank, food, 1, "2026-12-24").replace("}", ",'description':'a\\u0000'}"));
        problem(post(ana, "/transactions", entry("EXPENSE", bank, food, 1, "2026-02-30")), 400);
        assertThat(balance(ana, bank)).isEqualTo(1000);
    }

    private void assertField(String field, String body) {
        assertThat(problem(post(ana, "/transactions", body), 400)).as(body).containsExactly(field);
    }

    @Test
    void archivedAccountsAndCategoriesAreOnlyForOldTransactions() {
        String id = record(entry("EXPENSE", bank, food, 300, "2026-12-02"));
        ok(send(HttpMethod.PATCH, ana, "/accounts/" + bank, "{'archived':true}"));
        assertField("accountId", entry("EXPENSE", bank, food, 1, "2026-12-24"));
        assertField("toAccountId", transfer(cash, bank, 1));
        ok(send(HttpMethod.PATCH, ana, "/categories/" + food, "{'archived':true}"));
        assertField("categoryId", entry("EXPENSE", cash, food, 1, "2026-12-24"));
        ok(send(HttpMethod.PUT, ana, "/transactions/" + id, entry("EXPENSE", bank, food, 250, "2026-12-02")));
        assertThat(balance(ana, bank)).isEqualTo(750);
    }

    @Test
    void otherUsersCannotReachIt() {
        String id = record(entry("EXPENSE", bank, food, 300, "2026-12-02"));
        UUID budi = newUser();
        String budisAccount = account(budi, "Mandiri", 0);
        String budisCategory = category(budi, "Food", "EXPENSE");
        problem(get(budi, "/transactions/" + id), 404);
        problem(send(HttpMethod.PUT, budi, "/transactions/" + id, entry("EXPENSE", budisAccount, budisCategory, 1, "2026-12-02")), 404);
        problem(send(HttpMethod.DELETE, budi, "/transactions/" + id, null), 404);
        assertThat(ok(get(budi, "/transactions?accountId=" + bank)).get("total").asInt()).isZero();
        assertThat(balance(ana, bank)).isEqualTo(700);

        // Even a mistake in the Java code could not mix up two users: the database refuses it.
        assertThatThrownBy(() -> sql.sql("UPDATE transactions SET account_id = ?::uuid WHERE id = ?::uuid")
                .params(budisAccount, id).update()).isInstanceOf(DataIntegrityViolationException.class);
    }

    @Test
    void listFiltersAndPages() {
        for (int day = 1; day <= 5; day++) {
            record(entry("EXPENSE", bank, food, day, "2026-12-0" + day));
        }
        record(transfer(bank, cash, 99));
        assertThat(amounts("")).containsExactly(99L, 5L, 4L, 3L, 2L, 1L);
        assertThat(amounts("?from=2026-12-02&to=2026-12-03")).containsExactly(3L, 2L);
        assertThat(amounts("?accountId=" + cash)).containsExactly(99L);
        assertThat(amounts("?categoryId=" + food + "&size=2&page=1")).containsExactly(3L, 2L);
        assertThat(ok(get(ana, "/transactions?size=2")).get("total").asInt()).isEqualTo(6);
        assertThat(problem(get(ana, "/transactions?size=101"), 400)).containsExactly("size");
        problem(get(ana, "/transactions?from=yesterday"), 400);
    }

    private java.util.List<Long> amounts(String query) {
        return ok(get(ana, "/transactions" + query)).get("items").valueStream().map(t -> t.get("amount").asLong()).toList();
    }

    @Test
    void repeatingARequestRecordsItOnce() {
        String body = entry("EXPENSE", bank, food, 300, "2026-12-02");
        var first = ok(post(ana, "/transactions", body, "Idempotency-Key", "key-1"));
        assertThat(ok(post(ana, "/transactions", body, "Idempotency-Key", "key-1"))).isEqualTo(first);
        assertThat(balance(ana, bank)).isEqualTo(700);

        problem(post(ana, "/transactions", entry("EXPENSE", bank, food, 301, "2026-12-02"), "Idempotency-Key", "key-1"), 409);
        assertThat(problem(post(ana, "/transactions", body, "Idempotency-Key", "with space"), 400)).containsExactly("idempotencyKey");

        // A key belongs to one user.
        UUID budi = newUser();
        ok(post(budi, "/transactions", entry("EXPENSE", account(budi, "A", 0), category(budi, "B", "EXPENSE"), 1, "2026-12-02"),
                "Idempotency-Key", "key-1"));

        // A late retry must not bring back what the user deleted.
        send(HttpMethod.DELETE, ana, "/transactions/" + first.get("id").asString(), null);
        problem(post(ana, "/transactions", body, "Idempotency-Key", "key-1"), 409);
        assertThat(balance(ana, bank)).isEqualTo(1000);

        // A request that was refused does not use up its key.
        problem(post(ana, "/transactions", entry("EXPENSE", bank, salary, 1, "2026-12-02"), "Idempotency-Key", "key-2"), 400);
        ok(post(ana, "/transactions", body, "Idempotency-Key", "key-2"));
    }

    @Test
    void simultaneousRepeatsRecordItOnce() throws Exception {
        String body = entry("EXPENSE", bank, food, 300, "2026-12-02");
        var attempts = new ArrayList<Callable<String>>();
        for (int i = 0; i < 8; i++) {
            attempts.add(() -> ok(post(ana, "/transactions", body, "Idempotency-Key", "same")).get("id").asString());
        }
        try (var threads = Executors.newFixedThreadPool(8)) {
            var ids = new ArrayList<String>();
            for (var result : threads.invokeAll(attempts)) {
                ids.add(result.get());
            }
            assertThat(ids).hasSize(8).containsOnly(ids.getFirst());
        }
        assertThat(balance(ana, bank)).isEqualTo(700);
    }
}
