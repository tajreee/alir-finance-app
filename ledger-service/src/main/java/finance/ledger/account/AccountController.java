package finance.ledger.account;

import finance.ledger.security.CurrentUser;
import finance.ledger.web.InvalidFieldException;
import finance.ledger.web.Money;
import finance.ledger.web.Name;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;
import java.time.Instant;
import java.util.List;
import java.util.UUID;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PatchMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/accounts")
class AccountController {

    record CreateRequest(
            @NotNull @Name String name,
            @NotNull AccountType type,
            @Min(-Money.MAX) @Max(Money.MAX) Long openingBalance,
            Boolean savings) {}

    record UpdateRequest(@Name String name, Boolean archived, Boolean savings) {}

    record Response(UUID id, String name, AccountType type, String currency, long openingBalance, long balance,
            boolean archived, boolean savings, Instant createdAt) {

        static Response of(AccountWithBalance a) {
            return new Response(a.account().getId(), a.account().getName(), a.account().getType(),
                    a.account().getCurrency(), a.account().getOpeningBalance(), a.balance(),
                    a.account().isArchived(), a.account().isSavings(), a.account().getCreatedAt());
        }
    }

    private final AccountService accounts;

    AccountController(AccountService accounts) {
        this.accounts = accounts;
    }

    @GetMapping
    List<Response> list(@CurrentUser UUID userId) {
        return accounts.list(userId).stream().map(Response::of).toList();
    }

    @GetMapping("/{id}")
    Response get(@CurrentUser UUID userId, @PathVariable UUID id) {
        return Response.of(accounts.get(userId, id));
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    Response create(@CurrentUser UUID userId, @Valid @RequestBody CreateRequest body) {
        long openingBalance = body.openingBalance() == null ? 0 : body.openingBalance();
        return Response.of(accounts.create(userId, body.name(), body.type(), openingBalance,
                Boolean.TRUE.equals(body.savings())));
    }

    @PatchMapping("/{id}")
    Response update(@CurrentUser UUID userId, @PathVariable UUID id, @Valid @RequestBody UpdateRequest body) {
        if (body.name() == null && body.archived() == null && body.savings() == null) {
            throw new InvalidFieldException("name", "send at least one of name, archived and savings");
        }
        return Response.of(accounts.update(userId, id, body.name(), body.archived(), body.savings()));
    }
}
