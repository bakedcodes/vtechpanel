# Security Policy

## Supported Versions

| Version | Supported |
|---------|-----------|
| 1.0     | ✅        |

## Reporting a Vulnerability

Please disclose security issues responsibly. Do not create public issues for vulnerabilities.

## Security Features

### Authentication
- JWT access tokens (15 min expiry) + refresh tokens (7 day expiry)
- bcrypt password hashing (default cost)
- Cookie-based token storage in the panel
- Automatic token refresh on 401 responses

### Authorization
- Every API request validates JWT and checks `server.customer_id == authenticated.customer_id`
- All SQL queries filtered by `customer_id` for tenant isolation
- Server agent authenticated via per-server agent token

### Transport Security
- TLS required for all customer-facing and agent-to-backend communication (terminate at reverse proxy)
- Security headers: CSP, X-Frame-Options: DENY, X-Content-Type-Options, Referrer-Policy
- CORS configurable (currently permissive for development)

### Rate Limiting
- Auth endpoints: 10 requests/minute per IP
- Webhook: 100 requests/minute per IP
- General API: 60 requests/minute per IP

### Audit Logging
- All HTTP requests logged with customer ID, action, resource, IP address
- Payment confirmations, server assignments, subscription changes all audited

### Secrets Management
- JWT secrets via environment variables
- BTCPay API key and webhook secret via environment variables
- Agent tokens stored in database (per-server)

## Known Limitations

- CORS is set to `*` for development; tighten for production
- No IP allowlisting on agent connections (agent token is the secret)
- Rate limiter is in-memory (resets on restart); use Redis for distributed deployments
- Manual server provisioning (no automated VPS creation)
