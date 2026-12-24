package finance.ledger.user;

import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.Valid;
import java.util.UUID;

/** The event in contracts/events/user.account.registered.v1.schema.json. */
public record UserRegistered(
        @NotNull UUID eventId,
        @NotNull @Pattern(regexp = "user\\.account\\.registered\\.v1") String eventType,
        @NotNull @Valid Data data) {

    public record Data(
            @NotNull UUID userId,
            @Min(1) int version,
            @NotNull @Pattern(regexp = "[A-Z]{3}") String currency,
            @NotBlank String timezone) {}
}
