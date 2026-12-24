package finance.ledger.recurring;

import finance.ledger.transaction.TransactionService;
import finance.ledger.user.LedgerUserRepository;
import finance.ledger.web.InvalidFieldException;
import finance.ledger.web.NotFoundException;
import java.time.Clock;
import java.time.DateTimeException;
import java.time.LocalDate;
import java.time.ZoneId;
import java.time.ZoneOffset;
import java.util.List;
import java.util.Objects;
import java.util.UUID;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

/** The rules for recurring rules. Every method is one database transaction. */
@Service
@Transactional
public class RecurringRuleService {

    private static final Logger log = LoggerFactory.getLogger(RecurringRuleService.class);

    private final RecurringRuleRepository rules;
    private final TransactionService transactions;
    private final LedgerUserRepository users;
    private final Clock clock;

    RecurringRuleService(RecurringRuleRepository rules, TransactionService transactions, LedgerUserRepository users, Clock clock) {
        this.rules = rules;
        this.transactions = transactions;
        this.users = users;
        this.clock = clock;
    }

    @Transactional(readOnly = true)
    public List<RecurringRule> list(UUID userId) {
        return rules.findByUserIdOrderByCreatedAtAscIdAsc(userId);
    }

    @Transactional(readOnly = true)
    public RecurringRule get(UUID userId, UUID id) {
        return rules.findByIdAndUserId(id, userId)
                .orElseThrow(() -> new NotFoundException("This recurring rule does not exist."));
    }

    public RecurringRule create(UUID userId, RuleDetails details) {
        LocalDate today = today(userId);
        check(userId, details);
        checkStart(details, today);
        RecurringRule rule = new RecurringRule(userId, details);
        rule.setNextDate(rule.firstOnOrAfter(today));
        return rules.saveAndFlush(rule);
    }

    /** Changes a rule from now on. Transactions that it already created stay as they are. */
    public RecurringRule update(UUID userId, UUID id, RuleDetails details) {
        RecurringRule rule = get(userId, id);
        LocalDate today = today(userId);
        RuleDetails before = rule.details();
        check(userId, details);
        if (!details.startDate().equals(before.startDate())) {
            checkStart(details, today);
        }
        rule.change(details);
        if (details.frequency() != before.frequency() || !details.startDate().equals(before.startDate())
                || !Objects.equals(details.endDate(), before.endDate())) {
            rule.setNextDate(nextFree(rule, today));
        }
        rules.flush();
        return rule;
    }

    /** Dates that pass while a rule is paused are skipped, not made up for later. */
    public RecurringRule setPaused(UUID userId, UUID id, boolean paused) {
        RecurringRule rule = get(userId, id);
        if (paused && !rule.isPaused()) {
            rule.pause(null);
        } else if (!paused && rule.isPaused()) {
            check(userId, rule.details()); // the reason for the pause may still be there
            rule.resume();
            rule.setNextDate(nextFree(rule, today(userId)));
        }
        rules.flush();
        return rule;
    }

    public void delete(UUID userId, UUID id) {
        rules.delete(get(userId, id));
    }

    // The methods below are for the job.

    /** Rules that may have something to do. Whether it is really time depends on the user's timezone. */
    @Transactional(readOnly = true)
    public List<UUID> findDue() {
        // The date in the timezone where a new day starts first.
        return rules.findDue(LocalDate.ofInstant(clock.instant(), ZoneOffset.ofHours(14)));
    }

    /**
     * Creates the transactions of a rule up to today, including dates that were missed while the
     * service was not running. Either all of them are saved, together with the new next date, or none.
     *
     * @return how many were created
     */
    public int createDue(UUID id) {
        RecurringRule rule = rules.findAndLock(id).orElse(null);
        if (rule == null || rule.isPaused()) {
            return 0;
        }
        LocalDate today = today(rule.getUserId());
        int created = 0;
        while (rule.getNextDate() != null && !rule.getNextDate().isAfter(today)) {
            LocalDate date = rule.getNextDate();
            if (rules.addOccurrence(id, date) == 1) {
                transactions.create(rule.getUserId(), rule.details().on(date), null);
                created++;
            }
            rule.setNextDate(rule.firstOnOrAfter(date.plusDays(1)));
        }
        return created;
    }

    /** Stops a rule that cannot work any more, for example because its account was archived. */
    public void pauseBecause(UUID id, String reason) {
        rules.findAndLock(id).ifPresent(rule -> rule.pause(reason));
    }

    private void check(UUID userId, RuleDetails d) {
        transactions.check(userId, d.on(d.startDate()));
        if (d.endDate() != null && d.endDate().isBefore(d.startDate())) {
            throw new InvalidFieldException("endDate", "must not be before startDate");
        }
    }

    private static void checkStart(RuleDetails d, LocalDate today) {
        if (d.startDate().isBefore(today)) {
            throw new InvalidFieldException("startDate", "must not be in the past");
        }
    }

    /** The next date from today on that has no transaction yet. Only today can already have one. */
    private LocalDate nextFree(RecurringRule rule, LocalDate today) {
        LocalDate next = rule.firstOnOrAfter(today);
        return next != null && rules.hasOccurrence(rule.getId(), next) ? rule.firstOnOrAfter(next.plusDays(1)) : next;
    }

    /** The date where the user is. In Jayapura a new day starts two hours earlier than in Jakarta. */
    private LocalDate today(UUID userId) {
        String timezone = users.require(userId).getTimezone();
        ZoneId zone;
        try {
            zone = ZoneId.of(timezone);
        } catch (DateTimeException e) {
            log.warn("Java does not know the timezone {}, using UTC", timezone);
            zone = ZoneOffset.UTC;
        }
        return LocalDate.ofInstant(clock.instant(), zone);
    }
}
