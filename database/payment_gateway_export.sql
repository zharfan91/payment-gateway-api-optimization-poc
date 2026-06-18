CREATE TABLE IF NOT EXISTS merchants (
	id BIGSERIAL PRIMARY KEY,
	merchant_id VARCHAR(32) NOT NULL,
	client_id VARCHAR(128) NOT NULL,
	client_secret_hash TEXT NOT NULL,
	name VARCHAR(255) NOT NULL,
	status VARCHAR(16) NOT NULL DEFAULT 'active',
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	CONSTRAINT merchants_status_check CHECK (status IN ('active', 'inactive'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_merchants_merchant_id_unique ON merchants (merchant_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_merchants_client_id_unique ON merchants (client_id);

CREATE TABLE IF NOT EXISTS transactions (
	id BIGSERIAL PRIMARY KEY,
	request_id VARCHAR(64) NOT NULL,
	customer_pan VARCHAR(32) NOT NULL,
	amount NUMERIC(18,2) NOT NULL,
	transaction_datetime TIMESTAMPTZ NOT NULL,
	rrn VARCHAR(32) NOT NULL,
	bill_number VARCHAR(64) NOT NULL,
	customer_name VARCHAR(255) NOT NULL,
	merchant_id VARCHAR(32) NOT NULL,
	merchant_name VARCHAR(255) NOT NULL,
	merchant_city VARCHAR(128) NOT NULL,
	currency_code VARCHAR(3) NOT NULL,
	payment_status VARCHAR(8) NOT NULL,
	payment_description VARCHAR(255) NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_request_id_unique ON transactions (request_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_rrn_unique ON transactions (rrn);
CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_bill_number_unique ON transactions (bill_number);
CREATE INDEX IF NOT EXISTS idx_transactions_transaction_datetime ON transactions (transaction_datetime);
CREATE INDEX IF NOT EXISTS idx_transactions_merchant_id ON transactions (merchant_id);
CREATE INDEX IF NOT EXISTS idx_transactions_bill_number_transaction_datetime ON transactions (bill_number, transaction_datetime);

CREATE TABLE IF NOT EXISTS audit_logs (
	id BIGSERIAL PRIMARY KEY,
	event_type VARCHAR(128) NOT NULL,
	reference_id VARCHAR(128) NOT NULL,
	payload JSONB NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_event_type ON audit_logs (event_type);
CREATE INDEX IF NOT EXISTS idx_audit_logs_reference_id ON audit_logs (reference_id);

INSERT INTO merchants (merchant_id, client_id, client_secret_hash, name, status)
VALUES (
	'008800223497',
	'merchant-client-id',
	'$2a$10$KJBXZo51e9JacTe9KU4dLe.c3h2mYMWyOPCkWV3cVwHYQZosWyzVa',
	'Sukses Makmur Bendungan Hilir',
	'active'
)
ON CONFLICT (client_id) DO UPDATE SET
	merchant_id = EXCLUDED.merchant_id,
	client_secret_hash = EXCLUDED.client_secret_hash,
	name = EXCLUDED.name,
	status = EXCLUDED.status,
	updated_at = NOW();
