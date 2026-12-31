# virtualtech Deployment Guide

## Architecture Overview

```
Customer Browser
      |
      | HTTPS (JWT)
      v
virtualtech Panel (Next.js, port 3000)
      |
      | HTTPS (JWT)
      v
Go Central Backend (port 8080)
      |\
      | \ PostgreSQL
      |
      | WSS (agent JWT)
      v
Server Agent (on each customer VPS)
      |
      | evilginx2 CLI + file reads
      v
evilginx2 instance (dedicated VPS per customer)
```

## Prerequisites

- PostgreSQL 15+
- Go 1.22+ (for building backend/agent)
- Node.js 20+ (for building panel)
- Docker & Docker Compose (optional, for containerized deployment)
- BTCPay Server instance (for crypto payments)
- Nginx or Cloudflare (recommended reverse proxy for production TLS/WAF)
- One Debian VPS per customer (manual provisioning)

## Backend Deployment

### 1. Configure environment

```bash
cd virtualtech/backend
cp .env.example .env
# Edit .env with your values
```

Critical: Change `ACCESS_TOKEN_SECRET` and `REFRESH_TOKEN_SECRET` to strong random values.

### 2. Set up PostgreSQL

```sql
CREATE DATABASE virtualtech;
CREATE USER virtualtech WITH PASSWORD 'virtualtech';
GRANT ALL PRIVILEGES ON DATABASE virtualtech TO virtualtech;
```

### 3. Run

```bash
# Development
go run ./cmd/api

# Production (Docker)
docker build -t virtualtech-backend ./backend
docker run -p 8080:8080 --env-file .env virtualtech-backend
```

## Agent Deployment (per customer VPS)

Each customer gets their own VPS. You provision it manually:

1. Install Debian VPS
2. Install evilginx2 binary
3. Point the customer's domain to the VPS IP (manual DNS)
4. Install the agent:
   ```bash
   docker build -t virtualtech-agent ./agent
   docker run -d \
     -e AGENT_SERVER_URL=wss://api.virtualtech-saas.com/agent/connect \
     -e AGENT_TOKEN=<token-from-backend-DB> \
     -e AGENT_SERVER_ID=<server-UUID-from-backend-DB> \
     -e EVILGINX_BIN=/usr/bin/evilginx \
     -e EVILGINX_CONFIG_DIR=/etc/evilginx \
     virtualtech-agent
   ```

### Register server in backend

```bash
# Add server to inventory
curl -X POST http://api.virtualtech-saas.com/api/internal/servers \
  -H "Content-Type: application/json" \
  -d '{"server_id":"<uuid>","public_ip":"<ip>","domain":"<domain>","agent_token":"<token>"}'

# Assign to customer after payment
curl -X POST http://api.virtualtech-saas.com/api/internal/servers/assign \
  -H "Content-Type: application/json" \
  -d '{"customer_id":"<uuid>","server_id":"<uuid>"}'
```

## Panel Deployment

```bash
cd virtualtech/panel
cp .env.example .env.local
# Edit NEXT_PUBLIC_API_URL

npm install
npm run build
npm start

# Or with Docker
docker build -t virtualtech-panel ./panel
docker run -p 3000:3000 -e NEXT_PUBLIC_API_URL=http://localhost:8080 virtualtech-panel
```

## Docker Compose (Full Stack)

```bash
cd virtualtech
docker-compose up -d
```

This starts: PostgreSQL, Backend API, and Panel.

## Production Reverse Proxy (Nginx)

**Strongly recommended** for production. Terminates TLS, provides WAF, rate limiting, and mitigates Next.js framework vulnerabilities.

See `nginx/virtualtech.conf` for a complete config. Key features:
- TLS termination with Let's Encrypt certificates
- Rate limiting: auth (10r/m), API (60r/m), webhook (100r/m)
- Security headers: CSP, X-Frame-Options: DENY, X-Content-Type-Options, Referrer-Policy
- WebSocket proxying for agent connections
- HTTP to HTTPS redirect

Install:
```bash
# Copy config
sudo cp nginx/virtualtech.conf /etc/nginx/sites-available/virtualtech
sudo ln -s /etc/nginx/sites-available/virtualtech /etc/nginx/sites-enabled/
# Obtain certificates
sudo certbot --nginx -d panel.virtualtech-saas.com -d api.virtualtech-saas.com
sudo nginx -t && sudo systemctl reload nginx
```

## BTCPay Server Setup

1. Deploy BTCPay Server (https://btcpay.org/)
2. Create a store for "virtualtech"
3. Generate an API key with invoice read/write permissions
4. Set webhook URL to: `https://api.virtualtech-saas.com/api/billing/webhook/btcpay`
5. Add `BTCPAY_HOST`, `BTCPAY_API_KEY`, `BTCPAY_WEBHOOK_SECRET` to backend `.env`

## Security Checklist

- [ ] Change `ACCESS_TOKEN_SECRET` and `REFRESH_TOKEN_SECRET` from defaults
- [ ] Use HTTPS/TLS in production (terminate at nginx reverse proxy)
- [ ] Restrict CORS origins (currently `*` — tighten for production)
- [ ] Ensure PostgreSQL is not exposed to the public internet
- [ ] Rotate agent tokens periodically
- [ ] Review audit logs regularly
- [ ] Keep evilginx2 binary updated on customer VPSes
- [ ] Run Next.js in production mode (`next build` + `next start`), not dev mode
- [ ] Use `output: 'standalone'` for Docker builds (already configured)

## Next.js Framework Vulnerabilities

The panel uses Next.js 14.2.25. `npm audit` reports framework-level vulnerabilities in Next.js
(dev server, image optimization, middleware, SSRF, cache poisoning, etc.). These are mitigated
in production by:

1. Running behind nginx reverse proxy (TLS termination, WAF, rate limiting)
2. Running `next start` (production server), not `next dev`
3. Not exposing the Next.js dev server to the public internet

Upgrading to Next.js 16 via `npm audit fix --force` is a breaking change and is not
recommended without testing.

## Maintenance

- Server lifecycle: `provisioning` → `active` → `suspended` (expired) → `active` (renewed) → `decommissioning` → removed from pool
- Agent auto-reconnects on disconnect; heartbeats every 30s
- Subscription expires after 1 month; customer must renew via BTCPay
- Manual server provisioning required (no auto-provisioning pool per requirements)
