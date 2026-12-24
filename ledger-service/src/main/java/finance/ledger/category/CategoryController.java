package finance.ledger.category;

import finance.ledger.security.CurrentUser;
import finance.ledger.web.InvalidFieldException;
import finance.ledger.web.Name;
import jakarta.validation.Valid;
import jakarta.validation.constraints.NotNull;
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
@RequestMapping("/api/v1/categories")
class CategoryController {

    record CreateRequest(@NotNull @Name String name, @NotNull CategoryKind kind) {}

    record UpdateRequest(@Name String name, Boolean archived) {}

    record Response(UUID id, String name, CategoryKind kind, boolean archived) {

        static Response of(Category c) {
            return new Response(c.getId(), c.getName(), c.getKind(), c.isArchived());
        }
    }

    private final CategoryService categories;

    CategoryController(CategoryService categories) {
        this.categories = categories;
    }

    @GetMapping
    List<Response> list(@CurrentUser UUID userId) {
        return categories.list(userId).stream().map(Response::of).toList();
    }

    @PostMapping
    @ResponseStatus(HttpStatus.CREATED)
    Response create(@CurrentUser UUID userId, @Valid @RequestBody CreateRequest body) {
        return Response.of(categories.create(userId, body.name(), body.kind()));
    }

    @PatchMapping("/{id}")
    Response update(@CurrentUser UUID userId, @PathVariable UUID id, @Valid @RequestBody UpdateRequest body) {
        if (body.name() == null && body.archived() == null) {
            throw new InvalidFieldException("name", "send at least one of name and archived");
        }
        return Response.of(categories.update(userId, id, body.name(), body.archived()));
    }
}
