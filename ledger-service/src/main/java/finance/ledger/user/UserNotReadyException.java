package finance.ledger.user;

/**
 * The access token is genuine, but the ledger has not heard of the user yet. Normally the event
 * arrives within a second after registration.
 */
public class UserNotReadyException extends RuntimeException {}
