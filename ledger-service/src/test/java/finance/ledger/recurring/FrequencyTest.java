package finance.ledger.recurring;

import static org.assertj.core.api.Assertions.assertThat;

import java.time.LocalDate;
import java.util.stream.Collectors;
import java.util.stream.Stream;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.CsvSource;

class FrequencyTest {

    @ParameterizedTest
    @CsvSource({
        "DAILY,   2026-12-30, 2026-12-30 2026-12-31 2027-01-01 2027-01-02",
        "WEEKLY,  2026-12-24, 2026-12-24 2026-12-31 2027-01-07 2027-01-14",
        "MONTHLY, 2026-12-01, 2026-12-01 2027-01-01 2027-02-01 2027-03-01",
        "MONTHLY, 2027-01-31, 2027-01-31 2027-02-28 2027-03-31 2027-04-30",
        "MONTHLY, 2027-12-30, 2027-12-30 2028-01-30 2028-02-29 2028-03-30",
        "YEARLY,  2028-02-29, 2028-02-29 2029-02-28 2030-02-28 2031-02-28 2032-02-29"
    })
    void series(Frequency frequency, LocalDate start, String expected) {
        String dates = Stream.iterate(start, date -> frequency.firstOnOrAfter(start, date.plusDays(1)))
                .limit(expected.split(" ").length).map(LocalDate::toString).collect(Collectors.joining(" "));
        assertThat(dates).isEqualTo(expected);
    }

    @ParameterizedTest
    @CsvSource({
        "MONTHLY, 2026-01-31, 2025-06-01, 2026-01-31",
        "MONTHLY, 2026-01-31, 2026-02-28, 2026-02-28",
        "MONTHLY, 2026-01-31, 2026-03-01, 2026-03-31",
        "WEEKLY,  2026-12-24, 2027-01-01, 2027-01-07"
    })
    void firstOnOrAfter(Frequency frequency, LocalDate start, LocalDate date, LocalDate expected) {
        assertThat(frequency.firstOnOrAfter(start, date)).isEqualTo(expected);
    }
}
