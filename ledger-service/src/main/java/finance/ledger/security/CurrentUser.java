package finance.ledger.security;

import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;
import org.springframework.security.core.annotation.AuthenticationPrincipal;

/**
 * The ID of the signed-in user, taken from the access token. It never comes from the address or the
 * body, so nobody can ask for someone else's data.
 */
@AuthenticationPrincipal(expression = "T(java.util.UUID).fromString(subject)")
@Target(ElementType.PARAMETER)
@Retention(RetentionPolicy.RUNTIME)
public @interface CurrentUser {}
