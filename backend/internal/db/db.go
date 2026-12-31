package db

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type Store struct {
	DB *sql.DB
}

func NewStore(host, port, user, password, name, sslMode string) (*Store, error) {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, name, sslMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &Store{DB: db}, nil
}

func (s *Store) Close() error {
	return s.DB.Close()
}

func (s *Store) Migrate() error {
	queries := []string{
		// Customers
		`CREATE TABLE IF NOT EXISTS customers (
			customer_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			subscription_status VARCHAR(50) DEFAULT 'pending_payment',
			subscription_expires_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)`,

		// Servers
		`CREATE TABLE IF NOT EXISTS servers (
			server_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			public_ip VARCHAR(45) NOT NULL,
			domain VARCHAR(255) NOT NULL,
			status VARCHAR(50) DEFAULT 'provisioning',
			customer_id UUID REFERENCES customers(customer_id),
			assigned_at TIMESTAMP,
			last_heartbeat TIMESTAMP,
			agent_version VARCHAR(50),
			api_endpoint TEXT,
			agent_token VARCHAR(255),
			created_at TIMESTAMP DEFAULT NOW()
		)`,

		// Server assignments
		`CREATE TABLE IF NOT EXISTS server_assignments (
			assignment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			customer_id UUID REFERENCES customers(customer_id),
			server_id UUID REFERENCES servers(server_id),
			assigned_at TIMESTAMP DEFAULT NOW(),
			assigned_by VARCHAR(255),
			is_active BOOLEAN DEFAULT TRUE
		)`,

		// Subscriptions
		`CREATE TABLE IF NOT EXISTS subscriptions (
			subscription_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			customer_id UUID REFERENCES customers(customer_id),
			plan VARCHAR(50) NOT NULL,
			status VARCHAR(50) NOT NULL,
			amount DECIMAL(10,2),
			currency VARCHAR(3) DEFAULT 'USD',
			btcpay_invoice_id VARCHAR(255),
			starts_at TIMESTAMP,
			expires_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT NOW()
		)`,

		// Audit logs
		`CREATE TABLE IF NOT EXISTS audit_logs (
			log_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			customer_id UUID,
			action VARCHAR(255) NOT NULL,
			resource_type VARCHAR(50),
			resource_id VARCHAR(255),
			detail TEXT,
			ip_address VARCHAR(45),
			created_at TIMESTAMP DEFAULT NOW()
		)`,
	}

	for _, q := range queries {
		if _, err := s.DB.Exec(q); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	// Indexes for common lookups
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_servers_customer_id ON servers(customer_id)`,
		`CREATE INDEX IF NOT EXISTS idx_servers_status ON servers(status)`,
		`CREATE INDEX IF NOT EXISTS idx_server_assignments_customer_id ON server_assignments(customer_id)`,
		`CREATE INDEX IF NOT EXISTS idx_subscriptions_customer_id ON subscriptions(customer_id)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_customer_id ON audit_logs(customer_id)`,
	}

	for _, q := range indexes {
		if _, err := s.DB.Exec(q); err != nil {
			return fmt.Errorf("index creation failed: %w", err)
		}
	}

	return nil
}
