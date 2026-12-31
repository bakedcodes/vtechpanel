package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Customer struct {
	CustomerID         string    `json:"customer_id"`
	Email              string    `json:"email"`
	PasswordHash       string    `json:"-"`
	SubscriptionStatus string    `json:"subscription_status"`
	SubscriptionExpires *time.Time `json:"subscription_expires_at,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type Server struct {
	ServerID      string    `json:"server_id"`
	PublicIP      string    `json:"public_ip"`
	Domain        string    `json:"domain"`
	Status        string    `json:"status"`
	CustomerID    *string   `json:"customer_id,omitempty"`
	AssignedAt    *time.Time `json:"assigned_at,omitempty"`
	LastHeartbeat *time.Time `json:"last_heartbeat,omitempty"`
	AgentVersion  string    `json:"agent_version,omitempty"`
	APINendpoint  *string   `json:"api_endpoint,omitempty"`
	AgentToken    *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
}

type ServerAssignment struct {
	AssignmentID string    `json:"assignment_id"`
	CustomerID   string    `json:"customer_id"`
	ServerID     string    `json:"server_id"`
	AssignedAt   time.Time `json:"assigned_at"`
	AssignedBy   string    `json:"assigned_by,omitempty"`
	IsActive     bool      `json:"is_active"`
}

type Subscription struct {
	SubscriptionID string    `json:"subscription_id"`
	CustomerID     string    `json:"customer_id"`
	Plan           string    `json:"plan"`
	Status         string    `json:"status"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	BTCPayInvoiceID *string  `json:"btcpay_invoice_id,omitempty"`
	StartsAt       *time.Time `json:"starts_at,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at"`
	CreatedAt      time.Time `json:"created_at"`
}

type AuditLog struct {
	LogID     string    `json:"log_id"`
	CustomerID *string   `json:"customer_id,omitempty"`
	Action    string    `json:"action"`
	ResourceType *string `json:"resource_type,omitempty"`
	ResourceID *string   `json:"resource_id,omitempty"`
	Detail    string    `json:"detail,omitempty"`
	IPAddress string    `json:"ip_address,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) CreateCustomer(email, passwordHash string) (*Customer, error) {
	id := uuid.New().String()
	var c Customer
	err := s.DB.QueryRow(`
		INSERT INTO customers (customer_id, email, password_hash, subscription_status)
		VALUES ($1, $2, $3, 'pending_payment')
		RETURNING customer_id, email, password_hash, subscription_status, subscription_expires_at, created_at, updated_at
	`, id, email, passwordHash).Scan(
		&c.CustomerID, &c.Email, &c.PasswordHash, &c.SubscriptionStatus,
		&c.SubscriptionExpires, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) GetCustomerByEmail(email string) (*Customer, error) {
	var c Customer
	err := s.DB.QueryRow(`
		SELECT customer_id, email, password_hash, subscription_status, subscription_expires_at, created_at, updated_at
		FROM customers WHERE email = $1
	`, email).Scan(
		&c.CustomerID, &c.Email, &c.PasswordHash, &c.SubscriptionStatus,
		&c.SubscriptionExpires, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) GetCustomerByID(id string) (*Customer, error) {
	var c Customer
	err := s.DB.QueryRow(`
		SELECT customer_id, email, password_hash, subscription_status, subscription_expires_at, created_at, updated_at
		FROM customers WHERE customer_id = $1
	`, id).Scan(
		&c.CustomerID, &c.Email, &c.PasswordHash, &c.SubscriptionStatus,
		&c.SubscriptionExpires, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) UpdateSubscriptionStatus(customerID, status string, expiresAt *time.Time) error {
	_, err := s.DB.Exec(`
		UPDATE customers
		SET subscription_status = $2, subscription_expires_at = $3, updated_at = NOW()
		WHERE customer_id = $1
	`, customerID, status, expiresAt)
	return err
}

func (s *Store) GetAvailableServer() (*Server, error) {
	var srv Server
	var customerID sql.NullString
	var assignedAt, lastHeartbeat sql.NullTime
	var agentVersion, apiEndpoint, agentToken sql.NullString

	err := s.DB.QueryRow(`
		SELECT server_id, public_ip, domain, status, customer_id, assigned_at, last_heartbeat, agent_version, api_endpoint, agent_token, created_at
		FROM servers
		WHERE status = 'active' AND customer_id IS NULL
		ORDER BY created_at ASC
		LIMIT 1
	`).Scan(
		&srv.ServerID, &srv.PublicIP, &srv.Domain, &srv.Status,
		&customerID, &assignedAt, &lastHeartbeat, &agentVersion,
		&apiEndpoint, &agentToken, &srv.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if customerID.Valid {
		srv.CustomerID = &customerID.String
	}
	if assignedAt.Valid {
		srv.AssignedAt = &assignedAt.Time
	}
	if lastHeartbeat.Valid {
		srv.LastHeartbeat = &lastHeartbeat.Time
	}
	if agentVersion.Valid {
		srv.AgentVersion = agentVersion.String
	}
	if apiEndpoint.Valid {
		srv.APINendpoint = &apiEndpoint.String
	}
	if agentToken.Valid {
		srv.AgentToken = &agentToken.String
	}

	return &srv, nil
}

func (s *Store) AssignServer(customerID, serverID, assignedBy string) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		UPDATE servers SET customer_id = $1, status = 'active', assigned_at = NOW()
		WHERE server_id = $2 AND customer_id IS NULL
	`, customerID, serverID)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(`
		INSERT INTO server_assignments (customer_id, server_id, assigned_by, is_active)
		VALUES ($1, $2, $3, TRUE)
	`, customerID, serverID, assignedBy)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (s *Store) ListServersByCustomer(customerID string) ([]*Server, error) {
	rows, err := s.DB.Query(`
		SELECT server_id, public_ip, domain, status, customer_id, assigned_at, last_heartbeat, agent_version, api_endpoint, created_at
		FROM servers
		WHERE customer_id = $1
		ORDER BY created_at DESC
	`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var servers []*Server
	for rows.Next() {
		var srv Server
		var customerID sql.NullString
		var assignedAt, lastHeartbeat sql.NullTime
		var agentVersion, apiEndpoint sql.NullString

		err := rows.Scan(
			&srv.ServerID, &srv.PublicIP, &srv.Domain, &srv.Status,
			&customerID, &assignedAt, &lastHeartbeat, &agentVersion,
			&apiEndpoint, &srv.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if customerID.Valid {
			srv.CustomerID = &customerID.String
		}
		if assignedAt.Valid {
			srv.AssignedAt = &assignedAt.Time
		}
		if lastHeartbeat.Valid {
			srv.LastHeartbeat = &lastHeartbeat.Time
		}
		if agentVersion.Valid {
			srv.AgentVersion = agentVersion.String
		}
		if apiEndpoint.Valid {
			srv.APINendpoint = &apiEndpoint.String
		}
		servers = append(servers, &srv)
	}
	return servers, nil
}

func (s *Store) GetServerByID(serverID string) (*Server, error) {
	var srv Server
	var customerID sql.NullString
	var assignedAt, lastHeartbeat sql.NullTime
	var agentVersion, apiEndpoint, agentToken sql.NullString

	err := s.DB.QueryRow(`
		SELECT server_id, public_ip, domain, status, customer_id, assigned_at, last_heartbeat, agent_version, api_endpoint, agent_token, created_at
		FROM servers WHERE server_id = $1
	`, serverID).Scan(
		&srv.ServerID, &srv.PublicIP, &srv.Domain, &srv.Status,
		&customerID, &assignedAt, &lastHeartbeat, &agentVersion,
		&apiEndpoint, &agentToken, &srv.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if customerID.Valid {
		srv.CustomerID = &customerID.String
	}
	if assignedAt.Valid {
		srv.AssignedAt = &assignedAt.Time
	}
	if lastHeartbeat.Valid {
		srv.LastHeartbeat = &lastHeartbeat.Time
	}
	if agentVersion.Valid {
		srv.AgentVersion = agentVersion.String
	}
	if apiEndpoint.Valid {
		srv.APINendpoint = &apiEndpoint.String
	}
	if agentToken.Valid {
		srv.AgentToken = &agentToken.String
	}

	return &srv, nil
}

func (s *Store) CreateSubscription(customerID, plan, status string, amount float64, currency, invoiceID string, startsAt, expiresAt *time.Time) (*Subscription, error) {
	id := uuid.New().String()
	var sub Subscription
	err := s.DB.QueryRow(`
		INSERT INTO subscriptions (subscription_id, customer_id, plan, status, amount, currency, btcpay_invoice_id, starts_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING subscription_id, customer_id, plan, status, amount, currency, btcpay_invoice_id, starts_at, expires_at, created_at
	`, id, customerID, plan, status, amount, currency, invoiceID, startsAt, expiresAt).Scan(
		&sub.SubscriptionID, &sub.CustomerID, &sub.Plan, &sub.Status,
		&sub.Amount, &sub.Currency, &sub.BTCPayInvoiceID, &sub.StartsAt,
		&sub.ExpiresAt, &sub.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (s *Store) GetSubscriptionByInvoiceID(invoiceID string) (*Subscription, error) {
	var sub Subscription
	var customerID sql.NullString
	var invoiceIDCol sql.NullString
	var startsAt, expiresAt sql.NullTime

	err := s.DB.QueryRow(`
		SELECT subscription_id, customer_id, plan, status, amount, currency, btcpay_invoice_id, starts_at, expires_at, created_at
		FROM subscriptions
		WHERE btcpay_invoice_id = $1
		LIMIT 1
	`, invoiceID).Scan(
		&sub.SubscriptionID, &customerID, &sub.Plan, &sub.Status,
		&sub.Amount, &sub.Currency, &invoiceIDCol, &startsAt, &expiresAt, &sub.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if customerID.Valid {
		sub.CustomerID = customerID.String
	}
	if invoiceIDCol.Valid {
		sub.BTCPayInvoiceID = &invoiceIDCol.String
	}
	if startsAt.Valid {
		sub.StartsAt = &startsAt.Time
	}
	if expiresAt.Valid {
		sub.ExpiresAt = &expiresAt.Time
	}

	return &sub, nil
}

func (s *Store) UpdateSubscriptionBTCPayInvoiceID(subscriptionID, invoiceID string) error {
	_, err := s.DB.Exec(`
		UPDATE subscriptions SET btcpay_invoice_id = $2
		WHERE subscription_id = $1
	`, subscriptionID, invoiceID)
	return err
}

func (s *Store) GetActiveSubscription(customerID string) (*Subscription, error) {
	var sub Subscription
	var invoiceID sql.NullString
	var startsAt, expiresAt sql.NullTime

	err := s.DB.QueryRow(`
		SELECT subscription_id, customer_id, plan, status, amount, currency, btcpay_invoice_id, starts_at, expires_at, created_at
		FROM subscriptions
		WHERE customer_id = $1 AND status = 'active'
		ORDER BY created_at DESC
		LIMIT 1
	`, customerID).Scan(
		&sub.SubscriptionID, &sub.CustomerID, &sub.Plan, &sub.Status,
		&sub.Amount, &sub.Currency, &invoiceID, &startsAt, &expiresAt, &sub.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if invoiceID.Valid {
		sub.BTCPayInvoiceID = &invoiceID.String
	}
	if startsAt.Valid {
		sub.StartsAt = &startsAt.Time
	}
	if expiresAt.Valid {
		sub.ExpiresAt = &expiresAt.Time
	}

	return &sub, nil
}

func (s *Store) VerifyServerOwnership(serverID, customerID string) bool {
	var count int
	err := s.DB.QueryRow(`
		SELECT COUNT(*) FROM servers WHERE server_id = $1 AND customer_id = $2
	`, serverID, customerID).Scan(&count)
	return err == nil && count > 0
}

func (s *Store) CreateAuditLog(customerID *string, action, resourceType, resourceID, detail, ipAddress string) error {
	_, err := s.DB.Exec(`
		INSERT INTO audit_logs (customer_id, action, resource_type, resource_id, detail, ip_address)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, customerID, action, resourceType, resourceID, detail, ipAddress)
	return err
}

func (s *Store) InsertServer(serverID, publicIP, domain, agentToken string) error {
	_, err := s.DB.Exec(`
		INSERT INTO servers (server_id, public_ip, domain, status, agent_token)
		VALUES ($1, $2, $3, 'provisioning', $4)
	`, serverID, publicIP, domain, agentToken)
	return err
}

func (s *Store) UpdateServerHeartbeat(serverID string) error {
	_, err := s.DB.Exec(`
		UPDATE servers SET last_heartbeat = NOW(), status = 'active'
		WHERE server_id = $1
	`, serverID)
	return err
}

var _ = fmt.Sprintf
