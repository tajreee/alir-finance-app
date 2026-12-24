package finance.ledger.recurring;

import java.time.LocalDate;
import java.time.temporal.ChronoUnit;

/** How often a rule repeats. */
public enum Frequency {
    DAILY(ChronoUnit.DAYS),
    WEEKLY(ChronoUnit.WEEKS),
    MONTHLY(ChronoUnit.MONTHS),
    YEARLY(ChronoUnit.YEARS);

    private final ChronoUnit unit;

    Frequency(ChronoUnit unit) {
        this.unit = unit;
    }

    /**
     * The first date of the series that is not before the given date.
     *
     * <p>Each date is counted from the start, not from the previous one. A rule that starts on 31
     * January gives 28 February, and then 31 March again. Counting from 28 February would give 28
     * March, and the rule would stay on the 28th forever.
     */
    LocalDate firstOnOrAfter(LocalDate start, LocalDate date) {
        if (!date.isAfter(start)) {
            return start;
        }
        long steps = unit.between(start, date);
        LocalDate result = start.plus(steps, unit);
        while (result.isBefore(date)) {
            result = start.plus(++steps, unit);
        }
        return result;
    }
}
