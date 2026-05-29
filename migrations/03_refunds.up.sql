CREATE TABLE IF NOT EXISTS refunds (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id  UUID        NOT NULL REFERENCES payments(id) ON DELETE RESTRICT,
    merchant_id UUID        NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    amount      BIGINT      NOT NULL CHECK (amount > 0),
    reason      TEXT,

    status      VARCHAR(20) NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'processing', 'succeeded', 'failed')),

    failure_reason TEXT,

    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_refunds_payment_id
    ON refunds(payment_id);

CREATE INDEX IF NOT EXISTS idx_refunds_merchant_id
    ON refunds(merchant_id);