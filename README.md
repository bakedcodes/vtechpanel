# virtualtech

Premium phishing simulation SaaS platform built on top of [evilginx2](https://github.com/kgretzky/evilginx2).

Each customer gets their own dedicated evilginx2 instance on a separate VPS for maximum isolation. The central backend manages customer accounts, subscriptions (crypto via BTCPay Server), server inventory, and customer-to-server assignments.

## Repository Structure

```
virtualtech/
├── backend/        # Go API server (auth, billing, server inventory, agent relay)
├── agent/          # Go agent running on each customer VPS (reverse WebSocket to backend)
├── panel/          # Next.js customer-facing panel (vintage-modern design)
└── docker-compose.yml
```

## Quick Start

### Backend
```bash
cd backend
cp .env.example .env
# Edit .env (set DB credentials, JWT secrets, BTCPay keys)
go run ./cmd/api
```

### Agent (on each customer VPS)
```bash
cd agent
# Build and deploy with AGENT_TOKEN, AGENT_SERVER_ID, EVILGINX_BIN env vars
go build -o agent ./cmd/agent
./agent
```

### Panel
```bash
cd panel
cp .env.example .env.local
npm install
npm run dev
```

## Architecture Decisions

- **One evilginx2 instance per customer VPS** — maximum tenant isolation
- **Agent-initiated reverse WebSocket** — customer VPSes need no inbound ports
- **evilginx2 CLI via agent** — no modifications to evilginx2 source code
- **Manual server provisioning** — operator adds servers to inventory manually
- **BTCPay Server** — crypto-only payments (BTC/USDT), 1-month subscriptions
- **PostgreSQL** — central backend database
- **No Redis/RabbitMQ in Phase 1** — WebSocket is the command channel

## Security

- JWT access + refresh tokens, bcrypt password hashing
- Per-IP rate limiting on auth and API endpoints
- Security headers (CSP, X-Frame-Options, etc.)
- Tenant isolation: all SQL filtered by `customer_id`
- Audit logging for all customer actions

See `DEPLOYMENT.md` for detailed deployment instructions.
