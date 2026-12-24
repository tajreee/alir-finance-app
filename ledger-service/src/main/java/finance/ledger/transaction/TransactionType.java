package finance.ledger.transaction;

public enum TransactionType {
    INCOME,
    EXPENSE,
    /** Moves money between two accounts of the same user. Neither income nor expense. */
    TRANSFER
}
