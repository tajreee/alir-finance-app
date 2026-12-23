-- +goose Up
CREATE TABLE outbox_events (
    id           uuid        PRIMARY KEY,
    -- Publishing order. An id is random, so it cannot be used for this.
    position     bigint      GENERATED ALWAYS AS IDENTITY UNIQUE,
    topic        text        NOT NULL,
    payload      jsonb       NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    -- Empty until the broker confirms that it stored the event.
    published_at timestamptz
);

-- Keeps finding waiting events fast, however many were already published.
CREATE INDEX outbox_events_waiting ON outbox_events (position) WHERE published_at IS NULL;

-- +goose Down
DROP TABLE outbox_events;
