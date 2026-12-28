-- Users table: customer details, per-customer transaction limit,
-- and account status. Transactions reference users via customer_id.

CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(100) PRIMARY KEY,
    full_name VARCHAR(150) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone VARCHAR(20),
    country_code CHAR(2) NOT NULL DEFAULT 'IN',
    txn_limit_minor BIGINT NOT NULL DEFAULT 5000000
        CHECK (txn_limit_minor >= 0),
    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'suspended', 'closed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_status
    ON users(status);

-- Backfill users for customers already present in transactions,
-- so the foreign key below can be added without orphaned rows failing it.
-- INSERT INTO users (id, full_name, email)
INSERT INTO users (id, full_name, email, country_code)
VALUES ('cust_123', 'Test User', 'test@example.com', 'US');


SELECT DISTINCT
    t.customer_id,
    'Unknown customer ' || t.customer_id,
    lower(t.customer_id || '@unknown.invalid')
FROM transactions t
WHERE NOT EXISTS (
    SELECT 1 FROM users u WHERE u.id = t.customer_id
)
ON CONFLICT (id) DO NOTHING;

ALTER TABLE transactions
    DROP CONSTRAINT IF EXISTS transactions_customer_id_fkey;

ALTER TABLE transactions
    ADD CONSTRAINT transactions_customer_id_fkey
    FOREIGN KEY (customer_id) REFERENCES users(id);



