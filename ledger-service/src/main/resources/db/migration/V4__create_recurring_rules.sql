CREATE TABLE recurring_rules (
    id            uuid        PRIMARY KEY,
    user_id       uuid        NOT NULL REFERENCES users,
    -- What each transaction looks like. The same rules as in the table transactions.
    type          text        NOT NULL,
    account_id    uuid        NOT NULL,
    to_account_id uuid,
    category_id   uuid,
    amount        bigint      NOT NULL CHECK (amount > 0),
    description   text        NOT NULL,
    -- When
    frequency     text        NOT NULL CHECK (frequency IN ('DAILY', 'WEEKLY', 'MONTHLY', 'YEARLY')),
    start_date    date        NOT NULL,
    end_date      date        CHECK (end_date >= start_date),
    -- The next date to create a transaction for. Empty when the rule has ended.
    next_date     date,
    paused        boolean     NOT NULL,
    paused_reason text,
    version       integer     NOT NULL,
    created_at    timestamptz NOT NULL,
    CHECK (
        (type = 'TRANSFER' AND to_account_id IS NOT NULL AND to_account_id <> account_id AND category_id IS NULL)
        OR (type IN ('INCOME', 'EXPENSE') AND to_account_id IS NULL AND category_id IS NOT NULL)
    ),
    FOREIGN KEY (account_id, user_id) REFERENCES accounts (id, user_id),
    FOREIGN KEY (to_account_id, user_id) REFERENCES accounts (id, user_id),
    FOREIGN KEY (category_id, user_id) REFERENCES categories (id, user_id)
);
CREATE INDEX recurring_rules_user ON recurring_rules (user_id);
CREATE INDEX recurring_rules_due ON recurring_rules (next_date) WHERE NOT paused;

-- The dates for which a rule has created its transaction. The primary key makes
-- a second one for the same date impossible. Kept even if the user deletes the
-- transaction, so it does not come back.
CREATE TABLE recurring_occurrences (
    rule_id uuid NOT NULL REFERENCES recurring_rules ON DELETE CASCADE,
    date    date NOT NULL,
    PRIMARY KEY (rule_id, date)
);
