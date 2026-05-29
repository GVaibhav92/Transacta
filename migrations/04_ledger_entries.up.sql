CREATE TABLE IF NOT EXISTS ledger_entries (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    reference_id   UUID        NOT NULL,
    reference_type VARCHAR(20) NOT NULL CHECK (reference_type IN ('payment', 'refund')),
    account_id   VARCHAR(255) NOT NULL,
    entry_type   VARCHAR(10) NOT NULL CHECK (entry_type IN ('debit', 'credit')),
    amount       BIGINT      NOT NULL CHECK (amount > 0),
    currency     VARCHAR(3)  NOT NULL,

    description  TEXT,

    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ledger_reference
    ON ledger_entries(reference_id, reference_type);

CREATE INDEX IF NOT EXISTS idx_ledger_account_id
    ON ledger_entries(account_id);

CREATE INDEX IF NOT EXISTS idx_ledger_account_currency
    ON ledger_entries(account_id, currency);