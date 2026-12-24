package finance.ledger.web;

/**
 * Limits for amounts in minor units. Money is never a floating point number, because those cannot
 * hold values such as 0.1 exactly.
 */
public final class Money {

    /** One trillion rupiah. Far below the limit of a long, so adding up many amounts is safe. */
    public static final long MAX = 100_000_000_000_000L;

    private Money() {}
}
