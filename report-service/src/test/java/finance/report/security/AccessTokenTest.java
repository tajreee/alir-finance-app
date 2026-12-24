package finance.report.security;

import static org.assertj.core.api.Assertions.assertThat;

import com.nimbusds.jose.JWSAlgorithm;
import com.nimbusds.jose.JWSHeader;
import com.nimbusds.jose.crypto.MACSigner;
import com.nimbusds.jose.crypto.RSASSASigner;
import com.nimbusds.jose.jwk.JWKSet;
import com.nimbusds.jose.jwk.KeyUse;
import com.nimbusds.jose.jwk.RSAKey;
import com.nimbusds.jose.jwk.gen.RSAKeyGenerator;
import com.nimbusds.jwt.JWTClaimsSet;
import com.nimbusds.jwt.PlainJWT;
import com.nimbusds.jwt.SignedJWT;
import com.sun.net.httpserver.HttpServer;
import finance.report.support.DatabaseTest;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.Date;
import java.util.UUID;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;
import org.springframework.test.web.servlet.assertj.MockMvcTester;
import org.springframework.test.web.servlet.assertj.MvcTestResult;

/** Checks real tokens with keys from a fake user-service. */
class AccessTokenTest extends DatabaseTest {

    private static final RSAKey KEY = newKey("key-1");
    private static final HttpServer USER_SERVICE = start();
    private static volatile boolean userServiceIsUp;

    @Autowired
    private MockMvcTester http;

    @DynamicPropertySource
    static void useFakeUserService(DynamicPropertyRegistry properties) {
        properties.add("report.jwks-url", () -> "http://127.0.0.1:" + USER_SERVICE.getAddress().getPort() + "/");
    }

    private static HttpServer start() {
        try {
            var server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
            server.createContext("/", exchange -> {
                byte[] body = new JWKSet(KEY).toString().getBytes(StandardCharsets.UTF_8);
                exchange.sendResponseHeaders(userServiceIsUp ? 200 : 500, body.length);
                exchange.getResponseBody().write(body);
                exchange.close();
            });
            server.start();
            return server;
        } catch (java.io.IOException e) {
            throw new IllegalStateException(e);
        }
    }

    private static RSAKey newKey(String id) {
        try {
            return new RSAKeyGenerator(2048).keyID(id).keyUse(KeyUse.SIGNATURE).algorithm(JWSAlgorithm.RS256).generate();
        } catch (com.nimbusds.jose.JOSEException e) {
            throw new IllegalStateException(e);
        }
    }

    private static JWTClaimsSet.Builder claims() {
        return new JWTClaimsSet.Builder().issuer("finance-user-service").audience("finance-api")
                .subject(UUID.randomUUID().toString()).expirationTime(new Date(System.currentTimeMillis() + 60_000));
    }

    private static String sign(RSAKey key, JWTClaimsSet claims) throws Exception {
        var token = new SignedJWT(new JWSHeader.Builder(JWSAlgorithm.RS256).keyID(key.getKeyID()).build(), claims);
        token.sign(new RSASSASigner(key));
        return token.serialize();
    }

    private MvcTestResult list(String token) {
        return http.get().uri("/api/v1/reports/net-worth?from=2026-12&to=2026-12").header("Authorization", "Bearer " + token).exchange();
    }

    @Test
    void onlyGenuineTokensAreAccepted() throws Exception {
        String good = sign(KEY, claims().build());
        assertThat(list(good)).hasStatus(503).hasContentType("application/problem+json"); // no keys yet, so not 401
        userServiceIsUp = true;
        assertThat(list(good)).hasStatusOk();

        assertThat(http.get().uri("/api/v1/reports/net-worth?from=2026-12&to=2026-12")).hasStatus(401).hasHeader("WWW-Authenticate", "Bearer")
                .hasContentType("application/problem+json");
        assertThat(http.get().uri("/healthz")).hasStatusOk();

        refuse("not signed", new PlainJWT(claims().build()).serialize());
        refuse("other key", sign(newKey("key-1"), claims().build()));
        refuse("expired", sign(KEY, claims().expirationTime(new Date(System.currentTimeMillis() - 60_000)).build()));
        refuse("never expires", sign(KEY, claims().expirationTime(null).build()));
        refuse("other issuer", sign(KEY, claims().issuer("someone").build()));
        refuse("other audience", sign(KEY, claims().audience("someone").build()));
        refuse("no audience", sign(KEY, claims().audience((String) null).build()));

        // The classic attack: use the public key, which everyone has, as a shared secret.
        var forged = new SignedJWT(new JWSHeader.Builder(JWSAlgorithm.HS256).keyID("key-1").build(), claims().build());
        forged.sign(new MACSigner(KEY.toRSAPublicKey().getEncoded()));
        refuse("public key as secret", forged.serialize());

        userServiceIsUp = false;
        assertThat(list(good)).hasStatusOk(); // the keys are in memory
    }

    private void refuse(String name, String token) {
        assertThat(list(token)).as(name).hasStatus(401).hasContentType("application/problem+json")
                .hasHeader("WWW-Authenticate", "Bearer error=\"invalid_token\"");
    }
}
