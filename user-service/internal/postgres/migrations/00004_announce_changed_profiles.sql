-- +goose Up
-- Profiles that were changed before the "updated" event existed: tell the other
-- services now. Later changes do this by themselves.
INSERT INTO outbox_events (id, topic, payload)
SELECT event_id, 'finance/user/account/updated/v1', jsonb_build_object(
    'eventId', event_id,
    'eventType', 'user.account.updated.v1',
    'occurredAt', to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
    'data', jsonb_build_object('userId', id, 'version', version, 'currency', currency, 'timezone', timezone))
FROM (SELECT *, gen_random_uuid() AS event_id FROM users WHERE version > 1) AS changed;

-- +goose Down
SELECT 1; -- a sent event cannot be taken back
