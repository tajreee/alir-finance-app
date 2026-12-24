package finance.ledger.transaction;

import finance.ledger.security.CurrentUser;
import jakarta.validation.Valid;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.Pattern;
import java.time.Instant;
import java.time.LocalDate;
import java.util.List;
import java.util.UUID;
import org.springframework.data.domain.Page;
import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestHeader;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.ResponseStatus;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/transactions")
class TransactionController {

    record Response(UUID id, TransactionType type, UUID accountId, UUID toAccountId, UUID categoryId, long amount,
            String currency, LocalDate date, String description, Instant createdAt) {

        static Response of(Transaction t) {
            return new Response(t.getId(), t.getType(), t.getAccountId(), t.getToAccountId(), t.getCategoryId(),
                    t.getAmount(), t.getCurrency(), t.getDate(), t.getDescription(), t.getCreatedAt());
        }
    }

    /** One page of a longer list. Total counts all pages. */
    record PageResponse(List<Response> items, int page, int size, long total) {}

    private final TransactionService transactions;

    TransactionController(TransactionService transactions) {
        this.transactions = transactions;
    }

    @GetMapping
    PageResponse list(@CurrentUser UUID userId,
            @RequestParam(required = false) LocalDate from,
            @RequestParam(required = false) LocalDate to,
            @RequestParam(required = false) UUID accountId,
            @RequestParam(required = false) UUID categoryId,
            @RequestParam(defaultValue = "0") @Min(0) @Max(100_000) int page,
            @RequestParam(defaultValue = "50") @Min(1) @Max(100) int size) {
        Page<Transaction> found = transactions.list(userId,
                new TransactionService.Filter(from, to, accountId, categoryId), page, size);
        return new PageResponse(found.map(Response::of).getContent(), page, size, found.getTotalElements());
    }

    @GetMapping("/{id}")
    Response get(@CurrentUser UUID userId, @PathVariable UUID id) {
        return Response.of(transactions.get(userId, id));
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    Response create(@CurrentUser UUID userId, @Valid @RequestBody TransactionDetails body,
            @RequestHeader(name = "Idempotency-Key", required = false)
            @Pattern(regexp = "[!-~]{1,100}", message = "must be 1 to 100 visible ASCII characters") String idempotencyKey) {
        return Response.of(transactions.create(userId, body, idempotencyKey));
    }

    @PutMapping("/{id}")
    Response update(@CurrentUser UUID userId, @PathVariable UUID id, @Valid @RequestBody TransactionDetails body) {
        return Response.of(transactions.update(userId, id, body));
    }

    @DeleteMapping("/{id}")
    @ResponseStatus(HttpStatus.NO_CONTENT)
    void delete(@CurrentUser UUID userId, @PathVariable UUID id) {
        transactions.delete(userId, id);
    }
}
