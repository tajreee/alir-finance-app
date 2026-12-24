package finance.ledger.recurring;

import finance.ledger.web.InvalidFieldException;
import java.time.Clock;
import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.scheduling.annotation.EnableScheduling;
import org.springframework.scheduling.annotation.Scheduled;
import org.springframework.stereotype.Component;

/**
 * Creates the transactions of recurring rules when their day has come.
 *
 * <p>It runs every few minutes and not once a day, because the day starts at another moment in each
 * timezone. Running too often does no harm: each date is only used once.
 */
@Component
public class RecurringJob {

    private static final Logger log = LoggerFactory.getLogger(RecurringJob.class);

    private final RecurringRuleService rules;

    RecurringJob(RecurringRuleService rules) {
        this.rules = rules;
    }

    @Scheduled(cron = "${ledger.recurring.cron}")
    public void run() {
        for (UUID id : rules.findDue()) {
            try {
                int created = rules.createDue(id);
                if (created > 0) {
                    log.info("recurring rule {} created {} transaction(s)", id, created);
                }
            } catch (InvalidFieldException e) {
                // Trying again would fail every time. The user has to decide.
                String reason = e.getField() + " " + e.getMessage();
                log.warn("recurring rule {} is paused: {}", id, reason);
                rules.pauseBecause(id, reason);
            } catch (RuntimeException e) {
                // One broken rule must not stop the others. The next run tries again.
                log.error("recurring rule {} failed", id, e);
            }
        }
    }

    @Configuration
    @EnableScheduling
    static class Setup {

        /** Tests replace this to choose what day it is. */
        @Bean
        Clock clock() {
            return Clock.systemUTC();
        }
    }
}
