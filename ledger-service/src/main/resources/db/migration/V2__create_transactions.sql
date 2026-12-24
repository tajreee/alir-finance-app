CREATE TABLE transactions (
    id            uuid        PRIMARY KEY,
    user_id       uuid        NOT NULL,
    type          text        NOT NULL,
    account_id    uuid        NOT NULL,
    to_account_id uuid,
    category_id   uuid,
    amount        bigint      NOT NULL CHECK (amount > 0),
    currency      text        NOT NULL,
    date          date        NOT NULL,
    description   text        NOT NULL,
    version       integer     NOT NULL,
    created_at    timestamptz NOT NULL,

    -- A transfer has two accounts and no category. Being one row, it can never
    -- take money from one account without adding it to the other.
    CHECK (
        (type = 'TRANSFER' AND to_account_id IS NOT NULL AND to_account_id <> account_id AND category_id IS NULL)
        OR (type IN ('INCOME', 'EXPENSE') AND to_account_id IS NULL AND category_id IS NOT NULL)
    ),
    -- The user is part of each reference, so the database itself refuses a
    -- transaction that uses someone else's account or category.
    FOREIGN KEY (account_id, user_id) REFERENCES accounts (id, user_id),
    FOREIGN KEY (to_account_id, user_id) REFERENCES accounts (id, user_id),
    FOREIGN KEY (category_id, user_id) REFERENCES categories (id, user_id)
);
CREATE INDEX transactions_user_date ON transactions (user_id, date DESC, created_at DESC, id DESC);
CREATE INDEX transactions_account ON transactions (account_id);
CREATE INDEX transactions_to_account ON transactions (to_account_id);
CREATE INDEX transactions_category ON transactions (category_id);

-- Remembers which requests were already carried out, so a repeated one does
-- not record the same expense twice. Kept even if the transaction is deleted.
CREATE TABLE idempotency_keys (
    user_id        uuid        NOT NULL REFERENCES users,
    key            text        NOT NULL,
    request_hash   text        NOT NULL,
    transaction_id uuid        NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, key)
);
