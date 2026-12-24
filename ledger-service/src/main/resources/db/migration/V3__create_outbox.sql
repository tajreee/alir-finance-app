-- Events that are waiting to be sent to Solace. Works like the table with the
-- same name in user-service.
CREATE TABLE outbox_events (
    id           uuid        PRIMARY KEY,
    position     bigint      GENERATED ALWAYS AS IDENTITY UNIQUE,
    topic        text        NOT NULL,
    payload      text        NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    -- Empty until the broker confirms that it stored the event.
    published_at timestamptz
);
CREATE INDEX outbox_events_waiting ON outbox_events (position) WHERE published_at IS NULL;

-- Events that were already handled. Solace can deliver an event twice.
CREATE TABLE processed_events (
    event_id     uuid        PRIMARY KEY,
    processed_at timestamptz NOT NULL DEFAULT now()
);
