package finance.ledger;

import static org.assertj.core.api.Assertions.assertThat;

import finance.ledger.support.ApiTest;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import org.springframework.http.HttpMethod;

class CategoryTest extends ApiTest {

    @Test
    void createChangeAndList() {
        String food = category(ana, "Food", "EXPENSE");
        category(ana, "Salary", "INCOME");
        ok(send(HttpMethod.PATCH, ana, "/categories/" + food, "{'name':'Groceries','archived':true}"));
        assertThat(ok(get(ana, "/categories"))).extracting(c -> c.get("name").asString() + " " + c.get("archived").asBoolean())
                .containsExactly("Groceries true", "Salary false");
        assertThat(events(ana)).extracting(e -> e.data().get("name").asString() + " " + e.data().get("version").asInt())
                .containsExactly("Food 0", "Salary 0", "Groceries 1");
    }

    @Test
    void namesAreUniquePerKind() {
        category(ana, "Food", "EXPENSE");
        String gifts = category(ana, "Gifts", "EXPENSE");
        category(ana, "Gifts", "INCOME");
        problem(post(ana, "/categories", "{'name':' food','kind':'EXPENSE'}"), 409);
        problem(send(HttpMethod.PATCH, ana, "/categories/" + gifts, "{'name':'FOOD'}"), 409);
        category(newUser(), "Food", "EXPENSE");
        assertThat(events(ana)).hasSize(3);
    }

    @Test
    void otherUsersCannotReachIt() {
        String id = category(ana, "Food", "EXPENSE");
        UUID budi = newUser();
        problem(send(HttpMethod.PATCH, budi, "/categories/" + id, "{'name':'Mine'}"), 404);
        assertThat(ok(get(budi, "/categories"))).isEmpty();
    }
}
