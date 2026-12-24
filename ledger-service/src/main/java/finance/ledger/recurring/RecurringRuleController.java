package finance.ledger.recurring;

import finance.ledger.security.CurrentUser;
import finance.ledger.transaction.TransactionType;
import jakarta.validation.Valid;
import jakarta.validation.constraints.NotNull;
import java.time.Instant;
import java.time.LocalDate;
import java.util.List;
import java.util.UUID;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/recurring-rules")
class RecurringRuleController {

    record PauseRequest(@NotNull Boolean paused) {}

    record Response(UUID id, TransactionType type, UUID accountId, UUID toAccountId, UUID categoryId, long amount,
            String description, Frequency frequency, LocalDate startDate, LocalDate endDate, LocalDate nextDate,
            boolean paused, String pausedReason, Instant createdAt) {

        static Response of(RecurringRule r) {
            RuleDetails d = r.details();
            return new Response(r.getId(), d.type(), d.accountId(), d.toAccountId(), d.categoryId(), d.amount(),
                    d.description(), d.frequency(), d.startDate(), d.endDate(), r.isPaused() ? null : r.getNextDate(),
                    r.isPaused(), r.getPausedReason(), r.getCreatedAt());
        }
    }

    private final RecurringRuleService rules;

    RecurringRuleController(RecurringRuleService rules) {
        this.rules = rules;
    }

    @GetMapping
    List<Response> list(@CurrentUser UUID userId) {
        return rules.list(userId).stream().map(Response::of).toList();
    }

    @GetMapping("/{id}")
    Response get(@CurrentUser UUID userId, @PathVariable UUID id) {
        return Response.of(rules.get(userId, id));
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    Response create(@CurrentUser UUID userId, @Valid @RequestBody RuleDetails body) {
        return Response.of(rules.create(userId, body));
    }

    @PutMapping("/{id}")
    Response update(@CurrentUser UUID userId, @PathVariable UUID id, @Valid @RequestBody RuleDetails body) {
        return Response.of(rules.update(userId, id, body));
    }

    @PatchMapping("/{id}")
    Response setPaused(@CurrentUser UUID userId, @PathVariable UUID id, @Valid @RequestBody PauseRequest body) {
        return Response.of(rules.setPaused(userId, id, body.paused()));
    }

    @DeleteMapping("/{id}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    void delete(@CurrentUser UUID userId, @PathVariable UUID id) {
        rules.delete(userId, id);
    }
}
