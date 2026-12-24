package finance.ledger.support;

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.Base64;
import java.util.UUID;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/**
 * A temporary message VPN on the real broker, with the same queues, limits and publishing rules as
 * the real one. Real queues never see a message from a test.
 */
public final class TestBroker {

    public static final String PASSWORD = "only-for-tests";
    private static final JsonMapper JSON = new JsonMapper();

    private final HttpClient http = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(5)).build();
    public final String vpn = "test-" + UUID.randomUUID().toString().substring(0, 8);

    public TestBroker() {
        create("", "{'msgVpnName':'%s','enabled':true,'maxMsgSpoolUsage':10,'authenticationBasicType':'internal'}".formatted(vpn));
        Runtime.getRuntime().addShutdownHook(new Thread(this::delete));
        request("PATCH", "config", "/clientProfiles/default", "{'allowGuaranteedMsgSendEnabled':true,'allowGuaranteedMsgReceiveEnabled':true}");
        user("ledger-service", "finance/ledger/>");
        user("user-service", "finance/user/>");
        queue("q.ledger.user-events", "finance/user/account/registered/v1");
        create("/queues/q.ledger.user-events/subscriptions", "{'subscriptionTopic':'finance/user/account/updated/v1'}");
        queue("q.report.ledger-events", "finance/ledger/>");
    }

    private void user(String name, String mayPublish) {
        create("/aclProfiles", "{'aclProfileName':'%s','clientConnectDefaultAction':'allow'}".formatted(name));
        create("/aclProfiles/" + name + "/publishTopicExceptions",
                "{'publishTopicException':'%s','publishTopicExceptionSyntax':'smf'}".formatted(mayPublish));
        create("/clientUsernames", "{'clientUsername':'%s','password':'%s','aclProfileName':'%s','enabled':true}".formatted(name, PASSWORD, name));
    }

    private void queue(String name, String topic) {
        create("/queues", "{'queueName':'%s_dmq','ingressEnabled':true,'egressEnabled':true}".formatted(name));
        create("/queues", "{'queueName':'%s','ingressEnabled':true,'egressEnabled':true,'owner':'ledger-service','permission':'no-access','maxRedeliveryCount':5,'deadMsgQueue':'%s_dmq'}".formatted(name, name));
        create("/queues/" + name + "/subscriptions", "{'subscriptionTopic':'%s'}".formatted(topic));
    }

    /** How many messages are in the queue, including those that a consumer has not confirmed yet. */
    public int messages(String queue) {
        return request("GET", "monitor", "/queues/" + queue + "?select=msgs.count", null).at("/collections/msgs/count").asInt();
    }

    /** Opens or closes the queue for consumers. */
    public void setDelivering(String queue, boolean on) {
        request("PATCH", "config", "/queues/" + queue, "{'egressEnabled':" + on + "}");
    }

    /** Cuts the connections of all clients, as a network problem would. */
    public void disconnectClients() {
        for (JsonNode client : request("GET", "monitor", "/clients?select=clientName,clientUsername&count=100", null).get("data")) {
            if (client.get("clientUsername").asString().equals("ledger-service")) {
                String name = java.net.URLEncoder.encode(client.get("clientName").asString(), StandardCharsets.UTF_8);
                request("PUT", "action", "/clients/" + name + "/disconnect", "{}");
            }
        }
    }

    private void delete() {
        request("PATCH", "config", "", "{'enabled':false}");
        for (String user : new String[] {"ledger-service", "user-service"}) {
            request("DELETE", "config", "/clientUsernames/" + user, null);
            request("DELETE", "config", "/aclProfiles/" + user, null);
        }
        for (String queue : new String[] {"q.ledger.user-events", "q.report.ledger-events"}) {
            request("DELETE", "config", "/queues/" + queue, null);
            request("DELETE", "config", "/queues/" + queue + "_dmq", null);
        }
        request("DELETE", "config", "", null);
    }

    private void create(String path, String body) {
        send("POST", "config", path.isEmpty() ? "" : "/" + vpn + path, body);
    }

    private JsonNode request(String method, String api, String path, String body) {
        return send(method, api, "/" + vpn + path, body);
    }

    private JsonNode send(String method, String api, String path, String body) {
        String password = System.getenv("SOLACE_ADMIN_PASSWORD");
        String login = Base64.getEncoder().encodeToString(("admin:" + password).getBytes(StandardCharsets.UTF_8));
        var request = HttpRequest.newBuilder(URI.create(System.getenv("SOLACE_SEMP_URL") + "/SEMP/v2/" + api + "/msgVpns" + path))
                .timeout(Duration.ofSeconds(20))
                .header("Authorization", "Basic " + login).header("Content-Type", "application/json")
                .method(method, body == null ? HttpRequest.BodyPublishers.noBody() : HttpRequest.BodyPublishers.ofString(body.replace('\'', '"')))
                .build();
        try {
            var response = http.send(request, HttpResponse.BodyHandlers.ofString());
            if (response.statusCode() != 200) {
                throw new IllegalStateException(method + " " + path + ": " + response.body());
            }
            return JSON.readTree(response.body());
        } catch (IOException e) {
            throw new IllegalStateException(e);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException(e);
        }
    }
}
