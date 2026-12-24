package finance.ledger.support;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.security.test.web.servlet.request.SecurityMockMvcRequestPostProcessors.jwt;

import com.networknt.schema.InputFormat;
import com.networknt.schema.SchemaRegistry;
import com.networknt.schema.SpecificationVersion;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.UUID;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.HttpMethod;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.assertj.MockMvcTester;
import org.springframework.test.web.servlet.assertj.MvcTestResult;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/** Sends requests as a signed-in user and looks at the events that were saved. */
public abstract class ApiTest extends DatabaseTest {

    /** An event from the outbox. */
    protected record Event(String topic, JsonNode data) {}

    @Autowired
    private MockMvcTester http;
    @Autowired
    private JsonMapper json;

    protected MvcTestResult send(HttpMethod method, UUID user, String path, String body, String... headers) {
        var request = http.method(method).uri("/api/v1" + path).with(jwt().jwt(token -> token.subject(user.toString())));
        if (body != null) {
            request.contentType(MediaType.APPLICATION_JSON).content(body.replace('\'', '"'));
        }
        for (int i = 0; i < headers.length; i += 2) {
            request.header(headers[i], headers[i + 1]);
        }
        return request.exchange();
    }

    protected MvcTestResult get(UUID user, String path) {
        return send(HttpMethod.GET, user, path, null);
    }

    protected MvcTestResult post(UUID user, String path, String body, String... headers) {
        return send(HttpMethod.POST, user, path, body, headers);
    }

    protected JsonNode body(MvcTestResult result) {
        try {
            return json.readTree(result.getResponse().getContentAsByteArray());
        } catch (Exception e) {
            throw new AssertionError(e);
        }
    }

    protected JsonNode ok(MvcTestResult result) {
        assertThat(result).hasStatus2xxSuccessful();
        return body(result);
    }

    /** Checks the status and returns the names of the invalid fields. */
    protected List<String> problem(MvcTestResult result, int status) {
        assertThat(result).hasStatus(status).hasContentType(MediaType.APPLICATION_PROBLEM_JSON);
        return body(result).path("errors").valueStream().map(e -> e.get("field").asString()).toList();
    }

    protected String account(UUID user, String name, long openingBalance) {
        return ok(post(user, "/accounts", "{'name':'%s','type':'BANK','openingBalance':%d}".formatted(name, openingBalance)))
                .get("id").asString();
    }

    protected String category(UUID user, String name, String kind) {
        return ok(post(user, "/categories", "{'name':'%s','kind':'%s'}".formatted(name, kind))).get("id").asString();
    }

    protected long balance(UUID user, String accountId) {
        return ok(get(user, "/accounts/" + accountId)).get("balance").asLong();
    }

    /** All events about a user, oldest first. Each is compared with its file in contracts/events. */
    protected List<Event> events(UUID user) {
        return sql.sql("SELECT topic, payload FROM outbox_events WHERE payload::jsonb #>> '{data,userId}' = ? ORDER BY position")
                .param(user.toString())
                .query((row, i) -> {
                    String payload = row.getString("payload");
                    JsonNode event = json.readTree(payload);
                    String type = event.get("eventType").asString();
                    assertThat(row.getString("topic")).isEqualTo("finance/" + type.replace('.', '/'));
                    assertMatchesContract(type, payload);
                    return new Event(row.getString("topic"), event.get("data"));
                })
                .list();
    }

    private static void assertMatchesContract(String type, String payload) {
        try {
            String schema = Files.readString(Path.of("..", "contracts", "events", type + ".schema.json"));
            var errors = SchemaRegistry.withDefaultDialect(SpecificationVersion.DRAFT_2020_12)
                    .getSchema(schema, InputFormat.JSON)
                    .validate(payload, InputFormat.JSON, context -> context.executionConfig(c -> c.formatAssertionsEnabled(true)));
            assertThat(errors).as(payload).isEmpty();
        } catch (java.io.IOException e) {
            throw new AssertionError(e);
        }
    }
}
