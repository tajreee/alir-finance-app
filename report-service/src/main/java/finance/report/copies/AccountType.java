package finance.report.copies;

/** The types that the ledger knows. */
public enum AccountType {
    CASH(false),
    BANK(false),
    E_WALLET(false),
    CREDIT_CARD(true),
    LOAN(true);

    private final boolean liability;

    AccountType(boolean liability) {
        this.liability = liability;
    }

    /** Whether this is money you owe. */
    public boolean isLiability() {
        return liability;
    }
}
