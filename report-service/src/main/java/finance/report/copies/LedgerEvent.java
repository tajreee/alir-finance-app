package finance.report.copies;

import com.fasterxml.jackson.annotation.JsonIgnore;
import jakarta.validation.constraints.AssertTrue;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import java.time.LocalDate;
import java.util.UUID;

/** The content of the ledger's events, as described in contracts/events. */
public sealed interface LedgerEvent {

    /** ledger.account.changed.v1 */
    record AccountChanged(@NotNull UUID accountId, @NotNull UUID userId, @NotNull @Min(0) Integer version,
            @NotNull AccountType type, @NotNull Long openingBalance) implements LedgerEvent {}

    /** ledger.category.changed.v1 */
    record CategoryChanged(@NotNull UUID categoryId, @NotNull UUID userId, @NotNull @Min(0) Integer version,
            @NotBlank String name, @NotNull Category.Kind kind) implements LedgerEvent {}

    /** ledger.transaction.created.v1 and ledger.transaction.updated.v1 */
    record TransactionChanged(@NotNull UUID transactionId, @NotNull UUID userId, @NotNull @Min(0) Integer version,
            @NotNull Transaction.Type type, @NotNull UUID accountId, UUID toAccountId, UUID categoryId,
            @NotNull @Min(1) Long amount, @NotNull LocalDate date) implements LedgerEvent {

        /** A transfer has a second account, everything else has a category. */
        @JsonIgnore
        @AssertTrue
        boolean isComplete() {
            boolean transfer = type == Transaction.Type.TRANSFER;
            return transfer == (toAccountId != null) && transfer == (categoryId == null);
        }
    }

    /** ledger.transaction.deleted.v1 */
    record TransactionDeleted(@NotNull UUID transactionId, @NotNull UUID userId, @NotNull @Min(0) Integer version)
            implements LedgerEvent {}
}
