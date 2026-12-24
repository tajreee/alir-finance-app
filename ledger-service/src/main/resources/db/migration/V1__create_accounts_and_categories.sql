-- What the ledger knows about a user. A copy: user-service owns this data and
-- sends it in the "registered" event.
CREATE TABLE users (
    id       uuid    PRIMARY KEY,
    currency text    NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    timezone text    NOT NULL,
    version  integer NOT NULL
);

-- Money is stored in minor units: 1 rupiah is 100 sen, so Rp 50.000 is 5000000.
CREATE TABLE accounts (
    id              uuid        PRIMARY KEY,
    user_id         uuid        NOT NULL REFERENCES users,
    name            text        NOT NULL,
    type            text        NOT NULL CHECK (type IN ('CASH', 'BANK', 'E_WALLET', 'CREDIT_CARD', 'LOAN')),
    currency        text        NOT NULL,
    opening_balance bigint      NOT NULL,
    archived        boolean     NOT NULL,
    version         integer     NOT NULL,
    created_at      timestamptz NOT NULL,
    -- Lets transactions refer to an account together with its owner.
    UNIQUE (id, user_id)
);
CREATE INDEX accounts_user ON accounts (user_id);

CREATE TABLE categories (
    id         uuid        PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users,
    name       text        NOT NULL,
    kind       text        NOT NULL CHECK (kind IN ('INCOME', 'EXPENSE')),
    archived   boolean     NOT NULL,
    version    integer     NOT NULL,
    created_at timestamptz NOT NULL,
    UNIQUE (id, user_id)
);
CREATE UNIQUE INDEX categories_unique_name ON categories (user_id, kind, lower(name));
