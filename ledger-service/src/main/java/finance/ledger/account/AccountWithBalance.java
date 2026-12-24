package finance.ledger.account;

/** An account and what is in it now, in minor units. */
public record AccountWithBalance(Account account, long balance) {}
