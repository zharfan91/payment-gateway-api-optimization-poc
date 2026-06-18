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
