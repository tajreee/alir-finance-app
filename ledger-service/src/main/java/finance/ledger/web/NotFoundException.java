package finance.ledger.web;

/**
 * There is no such thing for this user. Also used if it belongs to someone else, so nobody can find
 * out which IDs exist.
 */
public class NotFoundException extends RuntimeException {

    public NotFoundException(String message) {
        super(message);
    }
}
