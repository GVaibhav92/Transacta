CREATE TABLE IF NOT EXISTS webhooks (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id  UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    
    url          VARCHAR(2048) NOT NULL,
    secret_hash  VARCHAR(255) NOT NULL,

    -- events is a JSONB array: ["payment.succeeded", "payment.failed"]
    events       JSONB        NOT NULL DEFAULT '[]',

    is_active    BOOLEAN      NOT NULL DEFAULT true,

    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_webhooks_merchant_id
    ON webhooks(merchant_id);

CREATE INDEX IF NOT EXISTS idx_webhooks_merchant_active
    ON webhooks(merchant_id, is_active)
    WHERE is_active = true;