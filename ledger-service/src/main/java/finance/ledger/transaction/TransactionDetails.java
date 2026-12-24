package finance.ledger.transaction;

import finance.ledger.web.Money;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;
import java.time.LocalDate;
import java.util.UUID;

/**
 * Everything a user can fill in. The amount is always positive: the type says in which direction the
 * money goes. The date has no time, so it can never move to another month with a timezone.
 */
public record TransactionDetails(
        @NotNull TransactionType type,
        @NotNull UUID accountId,
        UUID toAccountId,
        UUID categoryId,
        @NotNull @Min(1) @Max(Money.MAX) Long amount,
        @NotNull LocalDate date,
        @Size(max = 500) @Pattern(regexp = "\\P{Cntrl}*", message = "must not contain control characters")
        String description) {

    public TransactionDetails {
        description = description == null ? "" : description.strip();
    }
}
