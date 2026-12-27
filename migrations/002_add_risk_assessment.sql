ALTER TABLE transactions
    ADD COLUMN IF NOT EXISTS triggered_rule_ids JSONB NOT NULL
        DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS assessed_at TIMESTAMPTZ;
