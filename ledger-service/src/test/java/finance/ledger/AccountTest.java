package finance.ledger;

import static org.assertj.core.api.Assertions.assertThat;

import finance.ledger.support.ApiTest;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;
import org.springframework.http.HttpMethod;

class AccountTest extends ApiTest {

    @Test
    void createAndRead() {
        var created = ok(post(ana, "/accounts", "{'name':' BCA ','type':'BANK','openingBalance':100000000}"));
        assertThat(created.get("name").asString()).isEqualTo("BCA");
        assertThat(created.get("currency").asString()).isEqualTo("IDR");
        assertThat(created.get("balance").asLong()).isEqualTo(100000000);
        assertThat(ok(get(ana, "/accounts/" + created.get("id").asString()))).isEqualTo(created);
        assertThat(ok(get(ana, "/accounts"))).singleElement().isEqualTo(created);

        assertThat(events(ana)).singleElement().satisfies(event -> {
            assertThat(event.topic()).isEqualTo("finance/ledger/account/changed/v1");
            assertThat(event.data().get("version").asInt()).isZero();
            assertThat(event.data().get("openingBalance").asLong()).isEqualTo(100000000);
        });
    }

    @Test
    void changeNameAndArchive() {
        String id = account(ana, "BCA", 0);
        var changed = ok(send(HttpMethod.PATCH, ana, "/accounts/" + id, "{'name':'BCA lama'}"));
        assertThat(changed.get("name").asString()).isEqualTo("BCA lama");
        assertThat(changed.get("archived").asBoolean()).isFalse();
        changed = ok(send(HttpMethod.PATCH, ana, "/accounts/" + id, "{'archived':true}"));
        assertThat(changed.get("name").asString()).isEqualTo("BCA lama");
        assertThat(changed.get("archived").asBoolean()).isTrue();
        ok(send(HttpMethod.PATCH, ana, "/accounts/" + id, "{'archived':true}")); // nothing changes, so no event

        assertThat(events(ana)).extracting(e -> e.data().get("version").asInt()).containsExactly(0, 1, 2);
    }

    @Test
    void setMoneyAside() {
        var created = ok(post(ana, "/accounts", "{'name':'Tabungan','type':'BANK','savings':true}"));
        assertThat(created.get("savings").asBoolean()).isTrue();
        String id = account(ana, "BCA", 0);
        assertThat(ok(get(ana, "/accounts/" + id)).get("savings").asBoolean()).isFalse();

        var changed = ok(send(HttpMethod.PATCH, ana, "/accounts/" + id, "{'savings':true}"));
        assertThat(changed.get("savings").asBoolean()).isTrue();
        assertThat(changed.get("name").asString()).isEqualTo("BCA");
        ok(send(HttpMethod.PATCH, ana, "/accounts/" + id, "{'name':'BCA lama'}"));
        assertThat(ok(get(ana, "/accounts/" + id)).get("savings").asBoolean()).isTrue();
    }

    @Test
    void aDebtIsNeverSavings() {
        assertThat(problem(post(ana, "/accounts", "{'name':'Visa','type':'CREDIT_CARD','savings':true}"), 400))
                .containsExactly("savings");
        String loan = ok(post(ana, "/accounts", "{'name':'KPR','type':'LOAN','savings':false}")).get("id").asString();
        assertThat(problem(send(HttpMethod.PATCH, ana, "/accounts/" + loan, "{'name':'New','savings':true}"), 400))
                .containsExactly("savings");
        assertThat(ok(get(ana, "/accounts/" + loan)).get("name").asString()).isEqualTo("KPR");
    }

    @ParameterizedTest
    @CsvSource(quoteCharacter = '`', textBlock = """
            `{}`                                                             | name,type
            `{'name':'  ','type':'BANK'}`                                    | name
            `{'name':'A\\u0000','type':'BANK'}`                              | name
            `{'name':'BCA','type':'BANK','openingBalance':100000000000001}`  | openingBalance
            """, delimiter = '|')
    void refuseInvalidFields(String body, String fields) {
        assertThat(problem(post(ana, "/accounts", body), 400)).containsExactlyInAnyOrder(fields.split(","));
        assertThat(events(ana)).isEmpty();
    }

    @ParameterizedTest
    @CsvSource(quoteCharacter = '`', textBlock = """
            `not json`
            `{'name':'BCA','type':'PIGGY_BANK'}`
            `{'name':'BCA','type':1}`
            `{'name':'BCA','type':'BANK','openingBalance':1.5}`
            `{'name':'BCA','type':'BANK','openingBalance':'5'}`
            `{'name':'BCA','type':'BANK','userId':'0b9a1c55-3f0a-4f6e-8a0f-1f1f5f7f9a01'}`
            """, delimiter = '|')
    void refuseWrongJson(String body) {
        assertThat(problem(post(ana, "/accounts", body), 400)).isEmpty();
    }

    @Test
    void otherUsersCannotReachIt() {
        String id = account(ana, "BCA", 0);
        UUID budi = newUser();
        problem(get(budi, "/accounts/" + id), 404);
        problem(send(HttpMethod.PATCH, budi, "/accounts/" + id, "{'name':'Mine'}"), 404);
        assertThat(ok(get(budi, "/accounts"))).isEmpty();
        assertThat(ok(get(ana, "/accounts/" + id)).get("name").asString()).isEqualTo("BCA");
    }

    @Test
    void askToRetryWhenTheUserIsNotKnownYet() {
        var result = post(stranger, "/accounts", "{'name':'BCA','type':'BANK'}");
        problem(result, 503);
        assertThat(result).hasHeader("Retry-After", "2");
        assertThat(ok(get(stranger, "/accounts"))).isEmpty();
    }
}
