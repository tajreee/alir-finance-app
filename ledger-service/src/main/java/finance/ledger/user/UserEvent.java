package finance.ledger.user;

import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.Valid;
import java.util.UUID;

/**
 * An event about a user: user.account.registered.v1 or user.account.updated.v1 in contracts/events.
 * Both carry the complete current state, so they can be handled the same way.
 */
public record UserEvent(
        @NotNull UUID eventId,
        @NotNull @Pattern(regexp = "user\\.account\\.(registered|updated)\\.v1") String eventType,
        @NotNull @Valid Data data) {

    public record Data(
            @NotNull UUID userId,
            @Min(1) int version,
            @NotNull @Pattern(regexp = "[A-Z]{3}") String currency,
            @NotBlank String timezone) {}
}
