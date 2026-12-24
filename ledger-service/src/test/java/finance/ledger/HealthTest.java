package finance.ledger;

import static org.assertj.core.api.Assertions.assertThat;

import org.junit.jupiter.api.Nested;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.condition.EnabledIfEnvironmentVariable;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.test.web.servlet.assertj.MockMvcTester;

class HealthTest {

    @Nested
    @SpringBootTest
    @AutoConfigureMockMvc
    @EnabledIfEnvironmentVariable(named = "DATABASE_URL", matches = ".+", disabledReason = "run the tests with dev.ps1")
    class WithDatabase {

        @Autowired
        MockMvcTester http;

        @Test
        void isHealthy() {
            assertThat(http.get().uri("/healthz")).hasStatusOk();
        }

        @Test
        void otherManagementAddressesAreClosed() {
            for (String path : new String[] {"/env", "/actuator", "/actuator/env", "/beans", "/heapdump"}) {
                assertThat(http.get().uri(path)).as(path).hasStatus(404).hasContentType("application/problem+json");
            }
        }
    }

    @Nested
    @SpringBootTest(properties = {
        // Port 1 is never a PostgreSQL server.
        "spring.datasource.url=jdbc:postgresql://127.0.0.1:1/none",
        "spring.datasource.username=nobody",
        "spring.datasource.password=hunter2",
        "spring.datasource.hikari.connection-timeout=300"
    })
    @AutoConfigureMockMvc
    class WithoutDatabase {

        @Autowired
        MockMvcTester http;

        @Test
        void isUnhealthyAndDoesNotSayWhy() {
            assertThat(http.get().uri("/healthz")).hasStatus(503).bodyText()
                    .doesNotContain("127.0.0.1", "PSQLException", "hunter2");
        }
    }
}
