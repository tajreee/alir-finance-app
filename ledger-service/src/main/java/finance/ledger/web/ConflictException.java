package finance.ledger.web;

/** The request does not fit what is already stored. */
public class ConflictException extends RuntimeException {

    public ConflictException(String message) {
        super(message);
    }
}
