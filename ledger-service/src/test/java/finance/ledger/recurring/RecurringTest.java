package finance.ledger.recurring;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.argThat;
import static org.mockito.BDDMockito.given;
import static org.mockito.Mockito.doThrow;

import finance.ledger.support.ApiTest;
import finance.ledger.transaction.TransactionService;
import java.time.Clock;
import java.time.Instant;
import java.util.Collections;
import java.util.List;
import java.util.UUID;
import java.util.concurrent.Callable;
import java.util.concurrent.Executors;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.HttpMethod;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.context.bean.override.mockito.MockitoSpyBean;
import tools.jackson.databind.JsonNode;

class RecurringTest extends ApiTest {

    @Autowired
    private RecurringJob job;
    @MockitoBean
    private Clock clock;
    @MockitoSpyBean
    private TransactionService transactions;

    private String bank;
    private String housing;

    @BeforeEach
    void prepare() {
        bank = account(ana, "BCA", 0);
        housing = category(ana, "Housing", "EXPENSE");
        itIs("2027-01-01T03:00:00Z"); // 10:00 in Jakarta
    }

    private void itIs(String instant) {
        given(clock.instant()).willReturn(Instant.parse(instant));
    }

    private String rule(String frequency, String start, String more) {
        return "{'type':'EXPENSE','accountId':'%s','categoryId':'%s','amount':300,'description':'rent','frequency':'%s','startDate':'%s'%s}"
                .formatted(bank, housing, frequency, start, more);
    }

    private String create(String body) {
        return ok(post(ana, "/recurring-rules", body)).get("id").asString();
    }

    private JsonNode read(String id) {
        return ok(get(ana, "/recurring-rules/" + id));
    }

    private JsonNode patch(String id, boolean paused) {
        return ok(send(HttpMethod.PATCH, ana, "/recurring-rules/" + id, "{'paused':" + paused + "}"));
    }

    /** Dates of Ana's transactions, oldest first. */
    private List<String> dates() {
        return ok(get(ana, "/transactions?size=100")).get("items").valueStream().map(t -> t.get("date").asString()).toList().reversed();
    }

    @Test
    void createsATransactionOnEachDateAndOnlyOnce() {
        String id = create(rule("MONTHLY", "2027-01-31", ""));
        assertThat(read(id).get("nextDate").asString()).isEqualTo("2027-01-31");
        job.run();
        assertThat(dates()).isEmpty();

        itIs("2027-01-31T03:00:00Z");
        job.run();
        job.run();
        assertThat(dates()).containsExactly("2027-01-31");
        assertThat(read(id).get("nextDate").asString()).isEqualTo("2027-02-28");
        assertThat(balance(ana, bank)).isEqualTo(-300);
        assertThat(events(ana).getLast().topic()).isEqualTo("finance/ledger/transaction/created/v1");
        assertThat(ok(get(ana, "/transactions")).at("/items/0/description").asString()).isEqualTo("rent");
    }

    @Test
    void theDayStartsWhereTheUserIs() {
        create(rule("DAILY", "2027-01-02", ""));
        itIs("2027-01-01T16:59:59Z"); // 23:59:59 in Jakarta
        job.run();
        assertThat(dates()).isEmpty();
        itIs("2027-01-01T17:00:00Z"); // midnight in Jakarta, still the day before in London
        job.run();
        assertThat(dates()).containsExactly("2027-01-02");
    }

    @Test
    void missedDatesAreMadeUp() {
        create(rule("WEEKLY", "2027-01-01", ",'endDate':'2027-01-20'"));
        itIs("2027-03-01T03:00:00Z"); // the service was off for two months
        job.run();
        assertThat(dates()).containsExactly("2027-01-01", "2027-01-08", "2027-01-15");
        assertThat(ok(get(ana, "/recurring-rules")).get(0).get("nextDate").isNull()).isTrue(); // it has ended
    }

    @Test
    void twoServicesAtTheSameTimeCreateOneTransaction() throws Exception {
        create(rule("DAILY", "2027-01-01", ""));
        Callable<Void> run = () -> {
            job.run();
            return null;
        };
        try (var threads = Executors.newFixedThreadPool(6)) {
            for (var result : threads.invokeAll(Collections.nCopies(6, run))) {
                result.get();
            }
        }
        assertThat(dates()).containsExactly("2027-01-01");
    }

    @Test
    void aDeletedTransactionDoesNotComeBack() {
        String id = create(rule("DAILY", "2027-01-01", ""));
        job.run();
        String transaction = ok(get(ana, "/transactions")).at("/items/0/id").asString();
        send(HttpMethod.DELETE, ana, "/transactions/" + transaction, null);
        // Changing the schedule on the same day must not create it again either.
        var changed = ok(send(HttpMethod.PUT, ana, "/recurring-rules/" + id, rule("WEEKLY", "2027-01-01", "")));
        assertThat(changed.get("nextDate").asString()).isEqualTo("2027-01-08");
        job.run();
        assertThat(dates()).isEmpty();
    }

    @Test
    void aChangeCountsFromNowOn() {
        String id = create(rule("DAILY", "2027-01-01", ""));
        job.run();
        itIs("2027-01-03T03:00:00Z"); // the 2nd was missed, and must not get lost by a new amount
        ok(send(HttpMethod.PUT, ana, "/recurring-rules/" + id, rule("DAILY", "2027-01-01", "").replace("300", "500")));
        job.run();
        assertThat(ok(get(ana, "/transactions")).get("items").valueStream().map(t -> t.get("amount").asLong()))
                .containsExactly(500L, 500L, 300L);
    }

    @Test
    void datesDuringAPauseAreSkipped() {
        String id = create(rule("DAILY", "2027-01-01", ""));
        job.run();
        assertThat(patch(id, true).get("nextDate").isNull()).isTrue();
        itIs("2027-01-05T03:00:00Z");
        job.run();
        assertThat(patch(id, false).get("nextDate").asString()).isEqualTo("2027-01-05");
        job.run();
        assertThat(dates()).containsExactly("2027-01-01", "2027-01-05");
    }

    @Test
    void aRuleThatCannotWorkIsPausedAndTheOthersContinue() {
        String cash = account(ana, "Cash", 0);
        String broken = create(rule("DAILY", "2027-01-01", "").replace(bank, cash));
        create(rule("DAILY", "2027-01-01", ""));
        ok(send(HttpMethod.PATCH, ana, "/accounts/" + cash, "{'archived':true}"));
        job.run();
        assertThat(dates()).hasSize(1);
        assertThat(read(broken).get("paused").asBoolean()).isTrue();
        assertThat(read(broken).get("pausedReason").asString()).isEqualTo("accountId is archived");

        assertThat(problem(send(HttpMethod.PATCH, ana, "/recurring-rules/" + broken, "{'paused':false}"), 400)).containsExactly("accountId");
        ok(send(HttpMethod.PATCH, ana, "/accounts/" + cash, "{'archived':false}"));
        assertThat(patch(broken, false).get("pausedReason").isNull()).isTrue();
        job.run();
        assertThat(dates()).hasSize(2);
    }

    @Test
    void nothingIsHalfDoneWhenItFails() {
        String id = create(rule("DAILY", "2027-01-01", ""));
        itIs("2027-01-03T03:00:00Z");
        // The first of three dates works, the second does not.
        doThrow(new IllegalStateException("a bug")).when(transactions)
                .create(any(), argThat(d -> d != null && d.date().toString().equals("2027-01-02")), any());
        job.run();
        assertThat(dates()).isEmpty();
        assertThat(read(id).get("nextDate").asString()).isEqualTo("2027-01-01");
        org.mockito.Mockito.reset(transactions);
        job.run();
        assertThat(dates()).containsExactly("2027-01-01", "2027-01-02", "2027-01-03");
    }

    @Test
    void refuseImpossibleRules() {
        assertField("startDate", rule("DAILY", "2026-12-31", ""));
        assertField("endDate", rule("DAILY", "2027-01-05", ",'endDate':'2027-01-04'"));
        assertField("amount", rule("DAILY", "2027-01-05", "").replace("300", "0"));
        assertField("categoryId", rule("DAILY", "2027-01-05", "").replace("EXPENSE", "INCOME"));
        assertField("frequency", rule("DAILY", "2027-01-05", "").replace("'DAILY'", "null"));
        problem(post(ana, "/recurring-rules", rule("SOMETIMES", "2027-01-05", "")), 400);
        assertThat(ok(get(ana, "/recurring-rules"))).isEmpty();
    }

    private void assertField(String field, String body) {
        assertThat(problem(post(ana, "/recurring-rules", body), 400)).as(body).containsExactly(field);
    }

    @Test
    void otherUsersCannotReachIt() {
        String id = create(rule("DAILY", "2027-01-01", ""));
        UUID budi = newUser();
        problem(get(budi, "/recurring-rules/" + id), 404);
        problem(send(HttpMethod.PATCH, budi, "/recurring-rules/" + id, "{'paused':true}"), 404);
        problem(send(HttpMethod.DELETE, budi, "/recurring-rules/" + id, null), 404);
        assertThat(problem(post(budi, "/recurring-rules", rule("DAILY", "2027-01-01", "")), 400)).containsExactly("accountId");
        assertThat(ok(get(budi, "/recurring-rules"))).isEmpty();
    }

    @Test
    void deletingARuleKeepsItsTransactions() {
        String id = create(rule("DAILY", "2027-01-01", ""));
        job.run();
        assertThat(send(HttpMethod.DELETE, ana, "/recurring-rules/" + id, null)).hasStatus(204);
        problem(get(ana, "/recurring-rules/" + id), 404);
        itIs("2027-01-02T03:00:00Z");
        job.run();
        assertThat(dates()).containsExactly("2027-01-01");
    }
}
