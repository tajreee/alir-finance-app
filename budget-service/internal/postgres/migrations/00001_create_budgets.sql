-- +goose Up
-- Copies of data that ledger-service owns. They are built from its events, so
-- budgets still work while the ledger is down.
CREATE TABLE categories (
    id       uuid    PRIMARY KEY,
    user_id  uuid    NOT NULL,
    name     text    NOT NULL,
    kind     text    NOT NULL,
    archived boolean NOT NULL,
    version  integer NOT NULL,
    UNIQUE (id, user_id)
);

CREATE TABLE transactions (
    id          uuid    PRIMARY KEY,
    user_id     uuid    NOT NULL,
    version     integer NOT NULL,
    -- A deleted transaction leaves its row behind. Otherwise a late event about
    -- its creation would bring it back.
    deleted     boolean NOT NULL,
    type        text,
    category_id uuid,
    amount      bigint,
    date        date
);
CREATE INDEX transactions_expenses ON transactions (user_id, category_id, date) WHERE type = 'EXPENSE' AND NOT deleted;

-- What this service owns itself.
CREATE TABLE budgets (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      uuid        NOT NULL,
    category_id  uuid        NOT NULL,
    limit_amount bigint      NOT NULL CHECK (limit_amount > 0),
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, category_id),
    FOREIGN KEY (category_id, user_id) REFERENCES categories (id, user_id)
);

CREATE TABLE alerts (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      uuid        NOT NULL,
    budget_id    uuid        NOT NULL REFERENCES budgets ON DELETE CASCADE,
    month        date        NOT NULL, -- the first day of the month
    threshold    integer     NOT NULL, -- 80 or 100 percent
    limit_amount bigint      NOT NULL,
    spent        bigint      NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    read_at      timestamptz,
    -- At most one alert per month and threshold. A new limit counts as a new
    -- budget, so it can give a new alert.
    UNIQUE (budget_id, month, threshold, limit_amount)
);
CREATE INDEX alerts_user ON alerts (user_id, created_at DESC);

-- +goose Down
DROP TABLE alerts;
DROP TABLE budgets;
DROP TABLE transactions;
DROP TABLE categories;
