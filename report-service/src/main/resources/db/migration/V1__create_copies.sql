-- Copies of data that ledger-service owns, built from its events. If they are
-- ever wrong, they can be deleted and built again. There are no foreign keys,
-- because events can arrive in any order: an expense before its category.
CREATE TABLE accounts (
    id              uuid    PRIMARY KEY,
    user_id         uuid    NOT NULL,
    type            text    NOT NULL,
    opening_balance bigint  NOT NULL,
    version         integer NOT NULL
);
CREATE INDEX accounts_user ON accounts (user_id);

CREATE TABLE categories (
    id      uuid    PRIMARY KEY,
    user_id uuid    NOT NULL,
    name    text    NOT NULL,
    kind    text    NOT NULL,
    version integer NOT NULL
);

CREATE TABLE transactions (
    id            uuid    PRIMARY KEY,
    user_id       uuid    NOT NULL,
    version       integer NOT NULL,
    -- A deleted transaction leaves its row behind. Otherwise a late event about
    -- its creation would bring it back.
    deleted       boolean NOT NULL,
    type          text,
    account_id    uuid,
    to_account_id uuid,
    category_id   uuid,
    amount        bigint,
    date          date
);
CREATE INDEX transactions_user_date ON transactions (user_id, date) WHERE NOT deleted;
