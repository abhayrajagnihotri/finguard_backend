INSERT INTO transactions (
    customer_id,
    amount_minor,
    currency,
    merchant_id,
    country_code,
    payment_method,
    risk_score,
    triggered_rule_ids,
    decision,
    assessed_at
)
VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8::jsonb, $9, $10
)
RETURNING *;
CREATE EXTENSION IF NOT EXISTS pgcrypto ;
Create Table if not exists transactions (
    id UUID
)
ALTER TABLE transactions
    ADD COLUMN IF NOT EXISTS risk_score INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS triggered_rule_ids JSONB NOT NULL
        DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS decision TEXT NOT NULL DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS assessed_at TIMESTAMPTZ;
