package finance.ledger.account;

/** The balance of a credit card or loan is normally negative: it is money you owe. */
public enum AccountType {
    CASH,
    BANK,
    E_WALLET,
    CREDIT_CARD,
    LOAN;

    boolean isDebt() {
        return this == CREDIT_CARD || this == LOAN;
    }
}
