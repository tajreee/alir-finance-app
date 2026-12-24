package finance.report.support;

import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.SQLException;
import java.util.UUID;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.context.DynamicPropertyRegistry;
import org.springframework.test.context.DynamicPropertySource;

/**
 * Starts the service with a real PostgreSQL, in its own temporary schema. The real tables are never
 * touched. All tests share the schema, so each uses its own users.
 */
@SpringBootTest
@AutoConfigureMockMvc
@ActiveProfiles("test")
public abstract class DatabaseTest {

    private static final String SCHEMA = "test_" + UUID.randomUUID().toString().replace("-", "");
    private static final String URL = setting("DATABASE_URL");

    static {
        run("CREATE SCHEMA " + SCHEMA);
        Runtime.getRuntime().addShutdownHook(new Thread(() -> run("DROP SCHEMA " + SCHEMA + " CASCADE")));
    }

    @DynamicPropertySource
    static void useTemporarySchema(DynamicPropertyRegistry properties) {
        properties.add("spring.datasource.url", () -> URL + "&currentSchema=" + SCHEMA);
    }

    private static void run(String statement) {
        try (Connection connection = DriverManager.getConnection(URL, setting("DATABASE_USERNAME"), setting("DATABASE_PASSWORD"));
                var s = connection.createStatement()) {
            s.execute(statement);
        } catch (SQLException e) {
            throw new IllegalStateException(e);
        }
    }

    private static String setting(String name) {
        String value = System.getenv(name);
        if (value == null) {
            throw new IllegalStateException(name + " is not set. Run the tests with dev.ps1.");
        }
        return value;
    }
}
