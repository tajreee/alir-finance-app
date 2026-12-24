package finance.ledger.solace;

import com.solacesystems.jcsmp.JCSMPChannelProperties;
import com.solacesystems.jcsmp.JCSMPException;
import com.solacesystems.jcsmp.JCSMPFactory;
import com.solacesystems.jcsmp.JCSMPProperties;
import com.solacesystems.jcsmp.JCSMPSession;
import finance.ledger.outbox.OutboxReader;
import finance.ledger.user.RegistrationHandler;
import org.springframework.boot.autoconfigure.condition.ConditionalOnExpression;
import org.springframework.boot.context.properties.ConfigurationProperties;
import org.springframework.boot.context.properties.EnableConfigurationProperties;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import tools.jackson.databind.json.JsonMapper;

/** Starts the two Solace workers, if a broker is configured. */
@Configuration
@ConditionalOnExpression("!'${ledger.solace.host:}'.isEmpty()")
@EnableConfigurationProperties(SolaceConfiguration.Settings.class)
class SolaceConfiguration {

    /** The part of application.yaml under ledger.solace. */
    @ConfigurationProperties("ledger.solace")
    record Settings(String host, String vpn, String username, String password) {

        /** Opens a connection to the broker. A session is one login. */
        JCSMPSession connect() throws JCSMPException {
            var properties = new JCSMPProperties();
            properties.setProperty(JCSMPProperties.HOST, host);
            properties.setProperty(JCSMPProperties.VPN_NAME, vpn);
            properties.setProperty(JCSMPProperties.USERNAME, username);
            properties.setProperty(JCSMPProperties.PASSWORD, password);

            // After a short interruption the library reconnects by itself. If
            // that takes longer than about 10 seconds, SolaceWorker starts over.
            var channel = new JCSMPChannelProperties();
            channel.setConnectTimeoutInMillis(5000);
            channel.setReconnectRetries(3);
            channel.setReconnectRetryWaitInMillis(3000);
            properties.setProperty(JCSMPProperties.CLIENT_CHANNEL_PROPERTIES, channel);

            JCSMPSession session = JCSMPFactory.onlyInstance().createSession(properties);
            try {
                session.connect();
            } catch (JCSMPException e) {
                session.closeSession();
                throw e;
            }
            return session;
        }

        @Override
        public String toString() {
            return "Solace settings for " + username; // never the password
        }
    }

    @Bean
    UserEventsConsumer userEventsConsumer(Settings settings, RegistrationHandler handler, JsonMapper json) {
        return new UserEventsConsumer(settings::connect, handler, json);
    }

    @Bean
    EventPublisher eventPublisher(Settings settings, OutboxReader outbox) {
        return new EventPublisher(settings::connect, outbox);
    }
}
