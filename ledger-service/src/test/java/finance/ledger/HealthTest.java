package finance.ledger;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.BDDMockito.given;

import finance.ledger.support.DatabaseTest;
import java.sql.SQLException;
import javax.sql.DataSource;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.security.test.context.support.WithMockUser;
import org.springframework.test.context.bean.override.mockito.MockitoSpyBean;
import org.springframework.test.web.servlet.assertj.MockMvcTester;

class HealthTest extends DatabaseTest {

    @Autowired
    private MockMvcTester http;
    @MockitoSpyBean
    private DataSource database;

    @Test
    void isHealthy() {
        assertThat(http.get().uri("/healthz")).hasStatusOk().bodyText().isEqualTo("{\"status\":\"UP\"}");
    }

    @Test
    void doesNotSayWhyItIsUnhealthy() throws SQLException {
        given(database.getConnection()).willThrow(new SQLException("password hunter2 for 10.0.0.1"));
        assertThat(http.get().uri("/healthz")).hasStatus(503).bodyText().isEqualTo("{\"status\":\"DOWN\"}");
    }

    @Test
    @WithMockUser
    void otherManagementAddressesAreClosed() {
        for (String path : new String[] {"/env", "/actuator", "/actuator/env", "/beans", "/heapdump"}) {
            assertThat(http.get().uri(path)).as(path).hasStatus(404).hasContentType("application/problem+json");
        }
    }
}
