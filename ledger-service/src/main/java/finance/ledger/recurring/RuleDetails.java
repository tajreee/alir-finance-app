package finance.ledger.recurring;

import finance.ledger.transaction.TransactionDetails;
import finance.ledger.transaction.TransactionType;
import finance.ledger.web.Money;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;
import java.time.LocalDate;
import java.util.UUID;

/** Everything a user can fill in: what each transaction looks like, and when to create one. */
public record RuleDetails(
        @NotNull TransactionType type,
        @NotNull UUID accountId,
        UUID toAccountId,
        UUID categoryId,
        @NotNull @Min(1) @Max(Money.MAX) Long amount,
        @Size(max = 500) @Pattern(regexp = "\\P{Cntrl}*", message = "must not contain control characters")
        String description,
        @NotNull Frequency frequency,
        @NotNull LocalDate startDate,
        LocalDate endDate) {

    public RuleDetails {
        description = description == null ? "" : description.strip();
    }

    /** The transaction for one date. */
    TransactionDetails on(LocalDate date) {
        return new TransactionDetails(type, accountId, toAccountId, categoryId, amount, date, description);
    }
}
