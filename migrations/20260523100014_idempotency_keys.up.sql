CREATE TABLE idempotency_keys (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id      UUID        NOT NULL REFERENCES users(id),
    endpoint      TEXT        NOT NULL,
    idem_key      TEXT        NOT NULL,
    status_code   INT         NOT NULL,
    response_body JSONB       NOT NULL DEFAULT '{}',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at    TIMESTAMPTZ NOT NULL,
    CONSTRAINT uq_idempotency_keys UNIQUE (actor_id, endpoint, idem_key)
);
CREATE INDEX idx_idempotency_keys_expires ON idempotency_keys (expires_at);
