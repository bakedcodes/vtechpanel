VIRTUALTECH MASTER PROJECT HANDOVER DOCUMENT

SECTION 1 PROJECT HISTORY AND PURPOSE
VirtualTech is a SaaS management panel built on top of the evilginx2 phishing simulation framework. The project was created to transform evilginx2 from a single-instance penetration testing tool into a multi-tenant SaaS platform where each customer gets their own dedicated evilginx2 server instance, automatically assigned upon subscription payment.

The intended purpose is to provide customers with isolated phishing simulation infrastructure for security training and awareness purposes. The business model is subscription-based with a 1-month subscription required before access is granted. Payment is processed through BTCPay Server for cryptocurrency (BTC and USDT).

The project evolved from the evilginx2 codebase. The original evilginx2 tool is a single-instance penetration testing framework that uses phishlets, lures, and session capture to proxy and harvest credentials from target websites. VirtualTech wraps this functionality into a customer-facing web panel with authentication, subscription management, server assignment, and remote agent management.

Major development milestones:
Stage 1 Core Backend and Database. Go API server with PostgreSQL, JWT authentication, customer and server management.
Stage 2 BTCPay Server Integration. Crypto payment processing with webhook confirmation and automatic subscription activation.
Stage 3 Server Agent. Go binary running on customer VPSes, reverse WebSocket communication to backend, evilginx2 CLI command execution.
Stage 4 Customer Web Panel. Next.js frontend with landing page, authentication, dashboard, server management, billing, and settings.
Stage 5 Hardening and Polish. Rate limiting, security headers, Docker configuration, deployment documentation.
Original architectural decisions:
Separate backend from evilginx2 source code. No modifications to evilginx2 itself.
Dedicated evilginx2 instance per customer on separate VPS for maximum tenant isolation.
Agent-based management rather than exposing evilginx2 API directly.
Internal UUIDs for resource identity instead of IP addresses or domains.
Payment before access. Subscription payment required before server assignment.
Agent-initiated outbound WebSocket connections so customer VPSes need no inbound ports.
Features already implemented:
Customer registration, login, and JWT authentication.
Subscription management with 1-month plans.
BTCPay Server crypto payment integration with webhook handling.
Server inventory and customer-to-server assignment.
Server agent with reverse WebSocket communication.
evilginx2 CLI command execution through agent.
Customer dashboard with server status, phishlet management, lure management, session viewing.
Billing and subscription status pages.
Audit logging.
Rate limiting on auth and API endpoints.
Security headers including CSP, X-Frame-Options, etc.
Nginx reverse proxy with SSL/TLS termination.
Docker configuration for backend, agent, and panel.
Features planned but not completed:
Automated server provisioning pool. Currently manual operator provisioning.
DNS automation. Currently manual domain configuration by operator.
Redis/RabbitMQ message queue. Currently direct WebSocket command channel.
Two-factor authentication.
Email notifications.
Advanced analytics and reporting.
API rate limiting per customer tier.
White-label domain options for customers.
Previous bugs and their causes:
1. Next.js standalone output mode caused _next/static asset 404 errors because standalone build did not copy static files. Fixed by removing output: standalone from next.config.js and using npm start instead.
2. JWT authentication created infinite login loop because backend returned tokens in JSON body but never set them as cookies. Middleware only checked Authorization header, not cookies. Browser could not send localStorage tokens across subdomain boundary. Fixed by adding http.SetCookie on login/register with HttpOnly Secure SameSite=Lax attributes, adding credentials: include to frontend fetch calls, and updating middleware to fall back to cookie when no Authorization header present.
3. Duplicate credentials property in login page.tsx from sed command duplication during emergency fixes. Caused TypeScript build failure. Fixed by removing duplicate line.
4. colSpan attribute used string value instead of number in React table cells. Fixed by using colSpan={4} and colSpan={5} syntax.
5. LockKey icon does not exist in lucide-react library. Replaced with Lock icon.
6. CheckCircle import missing in billing page causing build failure. Added import.
7. forwardRef missing import in badge.tsx causing build failure. Added import.
8. Optional chaining on subscription?.status caused TypeScript strict mode error. Fixed by using conditional check.
9. useParams id can be string | string[] in Next.js dynamic routes. Fixed by extracting first element if array.
Important design decisions:
PostgreSQL chosen over SQLite for multi-tenant production use.
Go chosen for backend to match evilginx2 language ecosystem.
No Redis or RabbitMQ in Phase 1. Agent WebSocket serves as command channel.
Manual server provisioning instead of auto-provisioning pool to reduce operational cost.
No modifications to evilginx2 source code to maintain compatibility with upstream updates.
Known limitations and technical debt:
Server provisioning is manual. Operator must insert server records into database manually.
Domain/DNS configuration is manual. Operator points customer domains to VPS IPs manually.
No DNS automation integration. Cloudflare API not implemented.
Rate limiter is in-memory and resets on backend restart.
CORS currently allows panel.virtualtech.dev origin specifically.
Agent token is stored in database and must be manually matched during server onboarding.
No automated SSL certificate renewal for customer domains. Only for panel and API domains.
Subscription payment is crypto-only via BTCPay Server. No fiat payment options.
Outstanding issues or unfinished work:
Stage 5 hardening not fully verified in production.
BTCPay Server integration exists but requires actual BTCPay server deployment and API key configuration.
Agent deployment to customer VPSes not yet tested end-to-end.
No automated backup strategy documented for PostgreSQL.
No monitoring dashboards. Prometheus/Grafana mentioned in plan but not deployed.
SECTION 2 RELATIONSHIP BETWEEN VIRTUALTECH AND EVILGINX2
VirtualTech is not an isolated application. It is a SaaS management panel for another application called evilginx2.
The other application is evilginx2. It is a phishing simulation framework used for security awareness training and penetration testing. evilginx2 proxies traffic to legitimate websites and captures credentials, session cookies, and tokens from victims who visit phishing URLs.
Repository location: The evilginx2 source code is at https://github.com/kgretzky/evilginx2. This OpenCode instance does NOT have access to the evilginx2 folder because it resides on a different server than the VirtualTech panel.
Architecture and technologies of evilginx2:
Written in Go.
Uses buntdb for local session storage.
Uses Viper for configuration management.
Uses certmagic/lego for automatic TLS certificate management.
Exposes a local API used by its own web interface.
Has phishlet system for defining proxy targets.
Has lure system for generating phishing URLs.
Captures sessions including credentials and session tokens.
Single-tenant by design. One evilginx2 instance serves one set of phishlets and lures.
How VirtualTech communicates with evilginx2:
VirtualTech does NOT communicate directly with evilginx2's API. Instead, it communicates through a lightweight Go server agent that runs on each customer VPS alongside the evilginx2 instance. The agent:
1. Initiates an outbound reverse WebSocket connection to https://api.virtualtech.dev/agent/connect.
2. Authenticates using an agent JWT token.
3. Sends periodic heartbeats every 30 seconds.
4. Receives commands from the VirtualTech backend through the WebSocket.
5. Executes evilginx2 CLI commands locally such as phishlets enable, lures create.
6. Reads local evilginx2 files such as config.json, phishlet YAML files, session data.
7. Streams command results and session data back to the VirtualTech backend.
How VirtualTech provisions, configures, manages, or controls evilginx2:
Operator manually provisions a Debian VPS for each customer.
Operator installs evilginx2 binary on the customer VPS.
Operator installs and configures the VirtualTech agent on the customer VPS.
Operator points the customer's domain to the VPS IP address manually.
Operator inserts the server record into the VirtualTech PostgreSQL database with server_id, public_ip, domain, and agent_token.
Operator assigns the server to a customer after payment confirmation.
Customer can then manage phishlets, lures, and sessions through the VirtualTech dashboard.
Agent executes evilginx2 CLI commands on behalf of the customer.
How customer instances are created and maintained:
1. Customer signs up on VirtualTech panel and pays via BTCPay Server.
2. BTCPay webhook confirms payment and activates subscription.
3. Operator manually provisions a server or assigns an existing available server to the customer.
4. Agent on the customer VPS connects to VirtualTech backend via reverse WebSocket.
5. Customer accesses dashboard to manage their evilginx2 instance.
6. Server heartbeat is monitored by backend.
7. On subscription expiry, server is suspended.
8. On renewal, server is reactivated.
9. On cancellation, server is decommissioned and returned to unassigned pool.
How remote servers are connected and managed:
Agent initiates outbound WebSocket to backend. No inbound ports required on customer VPS.
Agent authenticates with agent token and server ID.
Backend tracks active agent connections in a connection manager.
Customer panel sends commands to backend API.
Backend forwards commands to appropriate agent through WebSocket connection.
Agent executes evilginx2 CLI commands and returns results.
How authentication, credentials, APIs, and communication work between the two applications:
VirtualTech backend authenticates customers with JWT access and refresh tokens.
VirtualTech agent authenticates with backend using agent JWT token.
Agent executes evilginx2 CLI commands locally. evilginx2 itself does not authenticate with VirtualTech.
evilginx2 stores sessions locally in buntdb.
Agent reads evilginx2 session files and streams data back to VirtualTech backend.
VirtualTech backend stores customer-server assignments in PostgreSQL.
No direct API communication between VirtualTech backend and evilginx2 instance.
Responsibilities belonging to VirtualTech:
Customer authentication and authorization.
Subscription and billing management.
Server inventory and customer-to-server assignment.
Agent connection management and heartbeat monitoring.
Command relay from customer panel to agent.
Session data aggregation and display.
Audit logging.
SSL/TLS termination for panel and API domains.
Responsibilities belonging to evilginx2:
Phishing proxy traffic handling.
TLS certificate management for phishing domains.
Phishlet execution and proxy rule matching.
Credential and session token capture.
Local session storage in buntdb.
Local configuration in config.json.
DNS resolution for phishing domains.
Complete customer lifecycle:
 1. Customer visits panel.virtualtech.dev.
 2. Customer registers with email and password.
 3. Customer completes crypto payment via BTCPay Server. 1-month subscription.
 4. BTCPay webhook confirms payment to VirtualTech backend.
 5. Backend activates subscription and assigns server to customer.
 6. Customer logs into dashboard.
 7. Customer views server status online/offline, phishlets, lures, sessions.
 8. Customer manages phishlets enable, disable, set hostname.
 9. Customer manages lures create, view URLs.
10. Customer views captured sessions credentials, tokens.
11. Customer exports session data.
12. Subscription expires. Server suspended.
13. Customer renews. Server reactivated.
14. Customer cancels. Server decommissioned.
SECTION 3 COMPLETE VIRTUALTECH ARCHITECTURE
Frontend architecture and technologies:
Next.js 14.2.25 with React 18.
TypeScript.
Tailwind CSS with custom vintage color palette.
Playfair Display serif font for headings, Inter sans-serif for body.
Lucide React for icons.
Framer Motion for animations.
React Hook Form for form validation.
js-cookie for token storage.
Axios for API requests.
Deployed as standalone Node.js application on port 3000.
Backend architecture and technologies:
Go 1.22.
Standard library net/http with ServeMux pattern.
gorilla/websocket for WebSocket connections.
golang-jwt/jwt/v5 for JWT token management.
google/uuid for UUID generation.
golang.org/x/crypto/bcrypt for password hashing.
lib/pq for PostgreSQL driver.
Deployed as compiled binary on port 8080.
Database technology, schema, and important relationships:
PostgreSQL 17.
Tables: customers, servers, server_assignments, subscriptions, audit_logs.
customers table: customer_id UUID PK, email VARCHAR unique, password_hash VARCHAR, subscription_status VARCHAR, subscription_expires_at TIMESTAMP, created_at TIMESTAMP, updated_at TIMESTAMP.
servers table: server_id UUID PK, public_ip VARCHAR, domain VARCHAR, status VARCHAR, customer_id UUID nullable FK, assigned_at TIMESTAMP, last_heartbeat TIMESTAMP, agent_version VARCHAR, api_endpoint TEXT, agent_token VARCHAR, created_at TIMESTAMP.
server_assignments table: assignment_id UUID PK, customer_id UUID FK, server_id UUID FK, assigned_at TIMESTAMP, assigned_by VARCHAR, is_active BOOLEAN.
subscriptions table: subscription_id UUID PK, customer_id UUID FK, plan VARCHAR, status VARCHAR, amount DECIMAL, currency VARCHAR, btcpay_invoice_id VARCHAR, starts_at TIMESTAMP, expires_at TIMESTAMP, created_at TIMESTAMP.
audit_logs table: log_id UUID PK, customer_id UUID nullable, action VARCHAR, resource_type VARCHAR, resource_id VARCHAR, detail TEXT, ip_address VARCHAR, created_at TIMESTAMP.
Indexes on servers.customer_id, servers.status, server_assignments.customer_id, subscriptions.customer_id, audit_logs.customer_id.
Authentication and authorization:
JWT access tokens 15 minute expiry and refresh tokens 7 day expiry.
bcrypt password hashing with default cost.
Cookies set with HttpOnly, Secure, SameSite=Lax, Path=/.
Middleware checks Authorization header first, falls back to vt_access_token cookie.
Every server access request verified: server.customer_id must equal authenticated.customer_id.
Tenant isolation enforced at database query level WHERE customer_id = ?.
API architecture and endpoint organization:
Public endpoints:
POST /api/auth/register Customer registration with BTCPay invoice creation.
POST /api/auth/login Customer login, sets auth cookies.
POST /api/auth/refresh Refresh access token using refresh token.
POST /api/billing/webhook/btcpay BTCPay payment webhook public.
Protected endpoints JWT required:
GET /api/auth/me Current user profile.
GET /api/servers List customer's assigned servers.
GET /api/servers/id Get server details ownership checked.
POST /api/servers/id/command Send command to customer's server agent.
GET /api/billing/subscription Subscription details.
Operator/internal endpoints:
POST /api/internal/servers Manually insert server into inventory.
POST /api/internal/servers/assign Assign server to customer.
Agent endpoint:
GET /api/agent/connect WebSocket connection for server agents.
Background jobs and scheduled processes:
Agent heartbeat every 30 seconds agent-side.
No backend background job scheduler implemented.
No cron jobs for subscription expiration checking. Handled on access via subscription status check.
Server provisioning and remote execution:
Manual server provisioning by operator.
Operator inserts server record via POST /api/internal/servers.
Operator assigns server via POST /api/internal/servers/assign.
Agent on customer VPS executes evilginx2 CLI commands received via WebSocket.
Agent reads/writes evilginx2 local files config.json, phishlet YAMLs.
Customer isolation and multi-tenancy:
Each customer gets dedicated evilginx2 instance on separate VPS.
Database queries always filter by customer_id.
Middleware verifies server ownership on every request.
No shared evilginx2 instances between customers.
Server agent tokens are unique per server.
Billing, subscriptions, and payment integration:
BTCPay Server integration for crypto payments.
1-month subscription plan at $49.99 USD.
Supported currencies: BTC, USDT ERC20/TRC20.
Payment flow: Register. Create subscription pending_payment. Create BTCPay invoice. Customer pays. Webhook confirms. Subscription active. Server assigned.
Webhook endpoint POST /api/billing/webhook/btcpay.
Webhook signature verification using HMAC-SHA256.
Domain and DNS management:
Manual domain configuration by operator.
No DNS automation API integration.
Customer domains pointed to VPS IPs manually by operator.
Panel and API domains panel.virtualtech.dev, api.virtualtech.dev use Let's Encrypt SSL via nginx.
Logging, monitoring, and error handling:
Audit logging table records customer actions, server assignments, subscription changes.
Audit middleware logs all HTTP requests with customer ID, method, path, IP address.
Go standard log package for backend logging.
No centralized logging ELK deployed yet.
No Prometheus/Grafana monitoring deployed yet.
Error handling via HTTP status codes and JSON error responses.
External services and integrations:
BTCPay Server for cryptocurrency payment processing.
Let's Encrypt for SSL/TLS certificates panel and API domains only.
Cloudflare for DNS panel and API domains, managed manually by operator.
Deployment architecture and infrastructure:
Single Debian 13 EC2 instance hosts backend, panel, and PostgreSQL.
nginx reverse proxy terminates SSL and routes to backend port 8080 and panel port 3000.
systemd services: vt-backend, vt-panel, postgresql, nginx.
Panel agent runs in tmux session for persistence.
Customer VPSes are separate Debian instances running evilginx2 plus VirtualTech agent.
SECTION 4 ACTUAL IMPLEMENTATION
Directory structure:
virtualtech/
backend/ Go API server
cmd/api/main.go Application entrypoint, route wiring, server startup.
internal/config/config.go Environment configuration loader.
internal/db/db.go PostgreSQL connection and schema migration.
internal/db/store.go Data access layer customers, servers, subscriptions, audit logs.
internal/auth/auth.go JWT token manager access/refresh.
internal/middleware/auth.go JWT authentication middleware with cookie fallback.
internal/middleware/context.go Context helpers for customer ID.
internal/middleware/audit.go Audit logging middleware.
internal/middleware/ratelimit.go Per-IP rate limiter.
internal/middleware/security.go Security headers middleware.
internal/btcpay/client.go BTCPay API client invoice creation, webhook verification.
internal/routes/auth.go Auth handlers register, login, refresh, me.
internal/routes/server.go Server handlers list, get, command, insert, assign.
internal/routes/subscription.go Subscription handlers get, create, confirm, webhook.
internal/server/agent.go Agent connection manager WebSocket connections.
.env.example Environment variable template.
agent/ Go server agent
cmd/agent/main.go Agent entrypoint, config loading, heartbeat, shutdown handling.
internal/config/config.go Agent environment configuration.
internal/command/command.go evilginx2 CLI command execution, file read/write, status.
internal/transport/transport.go WebSocket client for backend communication.
internal/agent/agent.go Agent main loop, connect/reconnect, heartbeat sender.
panel/ Next.js frontend
app/layout.tsx Root layout with AuthProvider.
app/globals.css Tailwind CSS and vintage theme styles.
app/page.tsx Landing page.
app/login/page.tsx Customer login.
app/signup/page.tsx Customer registration.
app/dashboard/page.tsx Customer dashboard.
app/server/id/page.tsx Individual server management.
app/billing/page.tsx Subscription and billing.
app/settings/page.tsx Account settings.
components/ui/button.tsx Vintage-styled button component.
components/ui/card.tsx Card component with header/content/footer.
components/ui/input.tsx Vintage input field.
components/ui/badge.tsx Status badges online/offline/etc.
components/ui/navbar.tsx Top navigation bar.
components/ui/layout-wrapper.tsx Page wrapper with navbar.
contexts/auth-context.tsx JWT auth context cookies.
lib/api.ts Axios API client with auth interceptor.
middleware.ts Route protection middleware auth redirects.
tailwind.config.js Vintage color palette and theme.
next.config.js Next.js configuration.
.env.example Environment variable template.
nginx/virtualtech.conf Nginx reverse proxy configuration.
docker-compose.yml Multi-service Docker deployment.
backend/Dockerfile Backend container.
agent/Dockerfile Agent container.
panel/Dockerfile Panel container.
DEPLOYMENT.md Deployment guide.
README.md Project overview.
SECURITY.md Security policy.
Important execution flows:
Customer registration flow:
 1. Customer submits email and password on /signup.
 2. Frontend POST /api/auth/register with credentials: include.
 3. Backend creates customer record subscription_status pending_payment.
 4. Backend creates subscription record pending_payment 1-month expiry.
 5. Backend creates BTCPay invoice, returns invoice_url.
 6. Frontend displays invoice URL to customer.
 7. Customer pays via BTCPay.
 8. BTCPay webhook POST /api/billing/webhook/btcpay.
 9. Backend verifies webhook signature, finds subscription by invoice ID.
10. Backend sets subscription status to active.
11. Backend finds available server status=active, customer_id=NULL.
12. Backend assigns server to customer, updates servers.customer_id.
13. Backend creates server_assignments record.
14. Customer can now access dashboard.
Server command flow:
1. Customer opens /server/id in dashboard.
2. Customer clicks action enable phishlet, create lure, etc.
3. Frontend POST /api/servers/id/command with type and args.
4. Backend verifies customer owns server VerifyServerOwnership.
5. Backend looks up active agent connection for server_id.
6. Backend sends command JSON through WebSocket to agent.
7. Agent receives command, executes evilginx2 CLI command.
8. Agent sends command_result back through WebSocket.
9. Backend could forward result to customer current implementation sends status only.
Authentication flow:
 1. Customer submits login credentials on /login.
 2. Frontend POST /api/auth/login with credentials: include.
 3. Backend verifies credentials, generates access and refresh JWT.
 4. Backend sets Set-Cookie vt_access_token and vt_refresh_token.
 5. Backend returns 200 with tokens in JSON body.
 6. Frontend navigates to /dashboard.
 7. Next.js middleware intercepts /dashboard request.
 8. Middleware checks Authorization header none, falls back to cookie.
 9. Middleware finds vt_access_token cookie, validates JWT.
10. Middleware sets customer_id in request context.
11. Dashboard loads successfully.
SECTION 5 INFRASTRUCTURE AND DEPLOYMENT
Production architecture:
Single Debian 13 EC2 instance in AWS us-east-2 region.
Instance type: t3.medium 2 vCPU, 4 GiB RAM.
Storage: 50 GiB gp3 EBS volume.
Elastic IP assigned for stable public IP.
Security group allows SSH 22, HTTP 80, HTTPS 443.
PostgreSQL listens on localhost only not exposed publicly.
Operating system and dependencies:
Debian 13 trixie.
Go 1.22 for backend and agent.
Node.js 20 for panel.
PostgreSQL 17.
nginx 1.26.
certbot for Let's Encrypt certificates.
Application deployment locations:
/opt/vtechpanel/backend/ Backend Go application.
/opt/vtechpanel/panel/ Next.js frontend.
/opt/vtechpanel/agent/ Go agent source built separately for customer VPSes.
Running services and systemd configurations:
vt-backend.service Runs /usr/local/bin/vt-backend with EnvironmentFile from /opt/vtechpanel/backend/.env.
vt-panel.service Runs npm start from /opt/vtechpanel/panel.
postgresql.service PostgreSQL database.
nginx.service Reverse proxy and SSL termination.
Reverse proxy configuration:
nginx listens on ports 80 and 443.
HTTP to HTTPS redirect for panel.virtualtech.dev and api.virtualtech.dev.
SSL certificates from Let's Encrypt for both domains.
panel.virtualtech.dev proxies to 127.0.0.1:3000.
api.virtualtech.dev proxies to 127.0.0.1:8080.
WebSocket upgrade supported at /api/agent/connect.
Rate limiting: auth endpoints 10 req/min, API endpoints 60 req/min, webhook 100 req/min.
Security headers: X-Content-Type-Options, X-Frame-Options, Referrer-Policy, CSP.
Domains and subdomains:
panel.virtualtech.dev Customer-facing panel. A record to EC2 IP, proxied through Cloudflare.
api.virtualtech.dev Backend API. A record to EC2 IP, proxied through Cloudflare.
wss://api.virtualtech.dev/agent/connect Agent WebSocket endpoint.
Application ports and upstream services:
Port 8080: Backend API localhost only, accessed via nginx.
Port 3000: Next.js panel localhost only, accessed via nginx.
Port 5432: PostgreSQL localhost only, not exposed publicly.
Port 80/443: nginx public, SSL terminated.
Database location and connection:
PostgreSQL 17 running on localhost.
Database name: vtechpanel.
Database user: vtechpanel.
Connection via lib/pq Go driver with sslmode=disable.
Backend connects using environment variables DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME, DB_SSLMODE.
Environment variables and configuration:
Backend .env:
SERVER_PORT=8080.
DB_HOST=localhost.
DB_PORT=5432.
DB_USER=vtechpanel.
DB_PASSWORD=<redacted>.
DB_NAME=vtechpanel.
DB_SSLMODE=disable.
ACCESS_TOKEN_SECRET=<redacted>.
REFRESH_TOKEN_SECRET=<redacted>.
BTCPAY_HOST=<redacted>.
BTCPAY_API_KEY=<redacted>.
BTCPAY_WEBHOOK_SECRET=<redacted>.
Panel .env.local:
NEXT_PUBLIC_API_URL=https://api.virtualtech.dev.
Agent customer VPS:
AGENT_SERVER_URL=wss://api.virtualtech.dev/agent/connect.
AGENT_TOKEN=<redacted>.
AGENT_SERVER_ID=<redacted>.
EVILGINX_BIN=/usr/local/bin/evilginx.
EVILGINX_CONFIG_DIR=/etc/evilginx.
SSL/TLS and networking:
Let's Encrypt certificates for panel.virtualtech.dev and api.virtualtech.dev.
Certbot with nginx plugin for certificate management.
nginx handles SSL termination.
Traffic between nginx and backend/panel is plain HTTP on localhost.
WebSocket connections upgraded at /api/agent/connect.
Deployment and restart procedures:
Backend: systemctl restart vt-backend.
Panel: tmux kill-session -t panel; tmux new -d -s panel 'cd /opt/vtechpanel/panel && npm start'.
Nginx: nginx -t && systemctl reload nginx.
PostgreSQL: systemctl restart postgresql.
Backup and recovery:
No automated backup strategy documented.
PostgreSQL data directory should be backed up manually.
No point-in-time recovery configured.
Verified production configuration:
Backend running as systemd service on port 8080.
Panel running as tmux session on port 3000.
Nginx reverse proxy with SSL for both domains.
PostgreSQL running and accessible.
Login authentication working with cookie-based sessions.
Historical/development configuration:
Earlier version used output: standalone in next.config.js caused static asset 404s, removed.
Earlier version stored tokens in localStorage only caused login loop, moved to cookies.
Earlier version had CORS set to * restricted to panel.virtualtech.dev.
SECTION 6 BUSINESS LOGIC AND CUSTOMER WORKFLOWS
Registration and authentication:
 1. Customer visits https://panel.virtualtech.dev.
 2. Clicks sign up or goes to /signup.
 3. Enters email and password.
 4. Submits registration form.
 5. Backend creates customer with subscription_status pending_payment.
 6. Backend creates subscription record.
 7. Backend creates BTCPay invoice.
 8. Customer pays invoice via BTCPay Server.
 9. Webhook confirms payment, activates subscription.
10. Customer logs in at /login.
11. Backend sets auth cookies, returns tokens.
12. Customer redirected to /dashboard.
Accessing the dashboard:
1. Customer visits /dashboard.
2. Next.js middleware checks for vt_access_token cookie.
3. If valid, dashboard loads with customer info.
4. If invalid or missing, redirected to /login.
Creating or ordering a service:
1. Customer completes registration and payment.
2. Subscription becomes active.
3. Customer is assigned an evilginx2 server.
4. Customer can access /server/id to manage the instance.
Customer/server provisioning:
Manual by operator via POST /api/internal/servers and POST /api/internal/servers/assign.
No customer self-service server provisioning.
Application installation and configuration:
Operator manually installs evilginx2 on customer VPS.
Operator manually installs VirtualTech agent.
Operator manually configures domain DNS.
Customer manages phishlets and lures through dashboard.
Managing an existing deployment:
1. Customer visits /server/id.
2. Views server status online/offline, last heartbeat.
3. Manages phishlets enable/disable, set hostname.
4. Manages lures create, view URLs.
5. Views captured sessions credentials, tokens.
6. Exports session data.
Monitoring status:
Dashboard shows server status badge online/offline.
Last heartbeat timestamp displayed.
Agent connection status tracked by backend.
Updating or modifying services:
Customer modifies phishlet and lure settings through dashboard.
Agent executes evilginx2 CLI commands.
Changes take effect immediately on evilginx2 instance.
Billing and subscription management:
Customer views subscription status on /billing.
Shows plan monthly, status active/pending_payment/expired, expiration date.
Payment via BTCPay Server crypto.
Manual renewal by creating new payment.
Administrative intervention:
Operator manually onboards servers via API.
Operator manually assigns servers to customers.
Operator can inspect audit logs in database.
Operator manages BTCPay Server configuration.
Error handling and recovery:
Invalid login returns 401 with error message.
Unauthorized server access returns 404.
Rate limited requests return 429 with Retry-After header.
Webhook failures logged but do not fail registration.
Agent reconnects automatically on connection loss.
Incomplete workflows:
Server provisioning is not automated manual operator step.
Domain/DNS configuration is not automated manual operator step.
Subscription expiration does not automatically suspend servers checked on access.
No automated server decommissioning workflow.
No email notifications for subscription events.
SECTION 7 KNOWN PROBLEMS AND PREVIOUS DEBUGGING
Login and authentication problems:
Issue: Infinite login loop after successful login.
Root cause: Backend returned tokens in JSON body but never set them as cookies. Middleware only checked Authorization header, not cookies. Browser could not send localStorage tokens across subdomain boundary panel.virtualtech.dev to api.virtualtech.dev.
Resolution: Added http.SetCookie for vt_access_token and vt_refresh_token on login/register with HttpOnly Secure SameSite=Lax. Added credentials: include to frontend fetch calls. Updated middleware to fall back to cookie when no Authorization header present.
Files: backend/internal/routes/auth.go, backend/internal/middleware/auth.go, panel/app/login/page.tsx, panel/app/signup/page.tsx.
API failures:
Issue: Next.js static assets returning 404 through nginx.
Root cause: output: standalone in next.config.js caused standalone build to not copy static assets into .next/standalone/.next/static/.
Resolution: Removed output: standalone from next.config.js, rebuilt panel, restarted with npm start.
Files: panel/next.config.js.
Provisioning failures:
Issue: Manual server provisioning required, no customer self-service.
Root cause: Architectural decision to avoid auto-provisioning pool costs.
Resolution: None. This is intentional design. Operator must manually insert server records and assign to customers.
Database issues:
Issue: None reported in production.
Note: PostgreSQL schema migrated automatically on backend startup via store.Migrate().
Frontend and backend integration issues:
Issue: CORS preflight requests returning 204 without proper headers.
Root cause: CORS middleware did not set Access-Control-Allow-Credentials or proper origin.
Resolution: Updated withCORS middleware to set Access-Control-Allow-Origin to panel.virtualtech.dev, Access-Control-Allow-Credentials to true, handle OPTIONS preflight with 204.
Files: backend/cmd/api/main.go.
Deployment problems:
Issue: Panel blank white screen in production.
Root cause: Standalone build missing static assets, nginx not proxying _next/static correctly.
Resolution: Removed standalone output mode, rebuilt, ensured nginx proxies /_next/static to panel upstream.
Files: panel/next.config.js, nginx/virtualtech.conf.
Service and process failures:
Issue: Panel process dying when SSH session closes.
Root cause: Running npm start directly in shell without tmux or systemd persistence.
Resolution: Running panel in tmux session named panel for persistence.
Bugs that could reappear:
1. Rate limiter is in-memory. Resets on backend restart, could allow burst attacks after restart.
2. Agent token must be manually matched during server onboarding. No automated token rotation.
3. SameSite=Lax cookies may not be sent in all cross-origin contexts though panel and API are different subdomains, Lax should work for top-level navigation.
4. No automatic subscription expiration checking. Servers remain assigned until next access attempt.
Recent authentication/login-loop investigation:
Confirmed from HAR file analysis:
Login POST returns HTTP 200 with tokens in JSON body.
No Set-Cookie header in login response.
Frontend stores tokens in localStorage.
Frontend attempts to navigate to /dashboard.
Next.js middleware returns 401 because no Authorization header and no cookie.
Browser redirects to /login, creating infinite loop.
Multiple repeated login POST attempts observed in HAR.
SECTION 8 DEVELOPMENT CONVENTIONS AND OPERATIONAL PRECAUTIONS
Coding conventions:
Go backend uses standard library patterns with ServeMux.
Go files organized by feature under internal/ packages.
Next.js App Router with TypeScript.
Tailwind CSS classes for styling.
Vintage color palette: cream, parchment, sand, bronze, sepia, ink, brand gold.
Playfair Display serif for headings, Inter for body.
Error handling via HTTP status codes and JSON responses.
Architectural patterns to preserve:
Backend does NOT modify evilginx2 source code.
Agent mediates all backend-to-evilginx2 communication.
One evilginx2 instance per customer VPS.
Tenant isolation enforced at middleware and database query level.
Payment before access subscription required before server assignment.
Agent-initiated outbound WebSocket no inbound ports on customer VPS.
How to run and test the application:
Backend:
cd /opt/vtechpanel/backend.
Ensure PostgreSQL is running.
Set environment variables in .env.
go run ./cmd/api or systemctl restart vt-backend.
Test: curl http://localhost:8080/api/auth/register with test data.
Panel:
cd /opt/vtechpanel/panel.
Set NEXT_PUBLIC_API_URL in .env.local.
npm install.
npm run build.
npm start or run in tmux.
Agent:
Build on customer VPS.
Set environment variables.
Run binary directly or via systemd.
How to inspect logs:
Backend: journalctl -u vt-backend.
Panel: tmux attach -t panel then check console output.
Nginx: /var/log/nginx/error.log and /var/log/nginx/access.log.
PostgreSQL: journalctl -u postgresql.
How to identify and restart relevant services:
systemctl status vt-backend.
systemctl restart vt-backend.
tmux ls to find panel session.
tmux kill-session -t panel; tmux new -d -s panel 'cd /opt/vtechpanel/panel && npm start'.
systemctl status nginx.
systemctl reload nginx.
systemctl status postgresql.
How database migrations are handled:
Backend calls store.Migrate() on startup.
Creates tables if not exist CREATE TABLE IF NOT EXISTS.
Creates indexes if not exist.
No migration versioning system implemented.
How deployment changes are applied:
Backend: Edit code, go build, systemctl restart vt-backend.
Panel: Edit code, npm run build, restart tmux session.
Nginx: Edit config, nginx -t, systemctl reload nginx.
How to avoid breaking the connected application:
Do NOT modify evilginx2 source code.
Do NOT change evilginx2 CLI command syntax expectations.
Do NOT change evilginx2 config.json format without updating agent.
Test agent commands against evilginx2 before deploying changes.
Maintain backward compatibility with evilginx2 phishlet and lure formats.
How to preserve compatibility between both applications:
Agent CLI command format must match evilginx2 CLI.
Agent file paths must match evilginx2 config.json locations.
WebSocket message format must remain consistent between agent and backend.
Server ID and agent token must match between database and agent configuration.
Operational precautions:
This is a production SaaS system with real customer data.
Do not disable authentication to make a feature work.
Do not destroy or reset production databases.
Do not replace existing business logic without understanding dependencies.
Do not modify the connected application evilginx2 without understanding integration.
Do not expose credentials or secrets in code, logs, or documentation.
Do not claim something works without testing it.
Always verify against actual EC2 environment before declaring fixes complete.
SECTION 9 OVERALL ARCHITECTURE VISUAL
System architecture described in text:
Customer Browser connects via HTTPS with JWT to virtualtech Panel Next.js.
Panel connects via HTTPS with JWT to VirtualTech Backend API Go.
Backend API connects via SQL to PostgreSQL Database.
Server Agent connects via WSS with JWT to Backend API.
Server Agent connects via CLI and file reads to evilginx2 Instance.
Component interaction described in text:
Customer submits login credentials to Panel.
Panel sends POST /api/auth/login to Backend API.
Backend verifies customer against Database.
Backend returns Set-Cookie and tokens to Panel.
Panel redirects customer to /dashboard.
Customer requests phishlet management from Panel.
Panel sends POST /api/servers/id/command to Backend API.
Backend sends WebSocket command to Server Agent.
Agent executes evilginx2 CLI on evilginx2 Instance.
evilginx2 returns command output to Agent.
Agent sends WebSocket result to Backend.
Backend returns command status to Panel.
Panel updates UI for Customer.
Customer provisioning workflow described in text:
Customer Signup leads to Crypto Payment via BTCPay.
Payment leads to BTCPay Webhook Confirms.
Confirmation leads to Subscription Active.
Active leads to Operator Assigns Server.
Assignment leads to Agent Connects via WebSocket.
Connection leads to Dashboard Accessible.
Dashboard leads to Customer Manages Phishlets and Lures.
Authentication workflow described in text:
User enters Email and Password on Frontend Panel.
Frontend sends POST /api/auth/login with credentials include to Backend API.
Backend verifies credentials.
Backend sets Set-Cookie vt_access_token and vt_refresh_token.
Backend returns 200 OK with JSON tokens to Frontend.
Frontend navigates to /dashboard.
Frontend requests /dashboard with cookie to Middleware.
Middleware validates JWT from cookie.
Middleware returns 200 OK to Frontend.
Frontend renders Dashboard for User.
Note: Middleware uses cookie fallback when no Authorization header.
Deployment/infrastructure described in text:
Internet connects to Cloudflare DNS.
Cloudflare DNS connects to nginx Reverse Proxy.
nginx Reverse Proxy connects to Next.js Panel port 3000.
nginx Reverse Proxy connects to Go Backend port 8080.
Go Backend connects to PostgreSQL port 5432.
Customer VPS evilginx2 plus Agent connects via outbound WSS to Go Backend.
SECTION 10 FINAL HANDOVER INSTRUCTIONS
INSTRUCTIONS FOR THE NEW OPENCODE AGENT
You are taking over an existing project, not starting a new one. The original author is handing over accumulated project knowledge through this document. The existing production code and configuration are the primary sources of truth for current implementation. This document provides historical and architectural context that may not be obvious from the code.
You must first inspect and understand the existing environment before making changes. You must understand both applications VirtualTech panel and evilginx2 and their integration. You must preserve existing functionality and customer data. You must verify your findings against the actual EC2 environment. You must ask before performing destructive or irreversible operations.
Clear initial procedure for understanding the project before accepting your first development task:
 1. SSH into the EC2 instance using the provided .pem key.
 2. Switch to root with sudo -i.
 3. Inspect the project structure: ls -R /opt/vtechpanel/.
 4. Check running services: systemctl status vt-backend vt-panel postgresql nginx.
 5. Check listening ports: ss -tlnp.
 6. Read the backend .env file do not expose secrets.
 7. Read the panel .env.local file.
 8. Read the nginx configuration: cat /etc/nginx/sites-available/virtualtech.
 9. Test the backend: curl http://localhost:8080/api/auth/register with test data.
10. Test the panel: curl -I https://panel.virtualtech.dev.
11. Test the API: curl -I https://api.virtualtech.dev.
12. Check tmux sessions: tmux ls.
13. Review audit logs in database: sudo -u vtechpanel psql -d vtechpanel -c "SELECT * FROM audit_logs ORDER BY created_at DESC LIMIT 20;".
14. Review customer records: sudo -u vtechpanel psql -d vtechpanel -c "SELECT * FROM customers;".
15. Review server records: sudo -u vtechpanel psql -d vtechpanel -c "SELECT * FROM servers;".
Constraints you must follow:
- Do not make assumptions about the architecture.
- Do not rewrite existing systems unnecessarily.
- Do not disable authentication to make a feature work.
- Do not destroy or reset production databases.
- Do not replace existing business logic without understanding its dependencies.
- Do not modify the connected application evilginx2 without understanding the integration.
- Do not expose credentials or secrets.
- Do not claim that something works without testing it.
Remember: This is a production SaaS system. The code in /opt/vtechpanel/ is the source of truth. Use this document for context, but always verify against the actual environment before making changes.
SECTION 11 ACCURACY AND RESEARCH REQUIREMENTS
This handover document is based on:
1. Previous conversations and development history during this project.
2. Existing source code in /opt/vtechpanel/.
3. Existing configuration files .env, .env.local, next.config.js, nginx config.
4. Git history where available.
5. Existing deployment and infrastructure information.
Distinguished verified implementation from intended functionality:
Verified: Backend running on port 8080, panel on port 3000, nginx with SSL, PostgreSQL database, cookie-based authentication working.
Verified: BTCPay integration code exists but requires actual BTCPay server deployment.
Verified: Agent code exists but requires deployment to customer VPSes.
Hypothesized: Automated server provisioning planned but not implemented.
Hypothesized: DNS automation planned but not implemented.
Hypothesized: Redis/RabbitMQ message queue planned but not implemented.
Items requiring verification:
BTCPay Server API key and webhook configuration status.
Actual customer count and server assignments in production database.
Agent deployment status on customer VPSes.
SSL certificate expiry dates for panel.virtualtech.dev and api.virtualtech.dev.
PostgreSQL backup status.
Rate limiter effectiveness under production load.

