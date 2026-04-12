# DEPLOY.md — Production deployment runbook

This runbook deploys the bundled Rivalyze example end-to-end on a fresh
Ubuntu 24.04 VPS, including HTTPS, systemd, firewall, and a real treasury
wallet for live USDC settlement.

**Designed to be executed by Claude Code running on the VPS itself.** The
human invokes Claude Code in the cloned repo and asks it to "read DEPLOY.md
and execute it phase by phase". Claude Code follows the steps in order,
stopping at each `🛑 CHECKPOINT` for explicit human confirmation before
committing to security-sensitive or irreversible actions.

For local development without a VPS, see `TEMPLATE.md` instead.

---

## Prerequisites (manual, before invoking Claude Code)

1. **Provision a VPS**:
   - Ubuntu 24.04 LTS
   - 1+ vCPU, 1+ GB RAM, 25+ GB SSD
   - Public IPv4 address
   - DigitalOcean / Hetzner / Linode / Vultr / Contabo all work the same

2. **Point a DNS A record at your VPS** *before* running Caddy (Phase 8):
   ```
   A   <your-subdomain>.<your-domain>   <VPS_IP>   TTL 300
   ```
   Verify from anywhere with: `dig +short <subdomain>.<domain>`

3. **SSH into the VPS** as root (or an existing sudo user):
   ```bash
   ssh root@<VPS_IP>
   ```

4. **Install Claude Code on the VPS**. The exact install command may have
   changed since this runbook was written; check
   <https://claude.ai/code> for the current method. As of mid-2026:
   ```bash
   curl -fsSL https://claude.ai/install.sh | bash
   # or: npm install -g @anthropic-ai/claude-code
   ```

5. **Authenticate Claude Code** with your Anthropic account or API key:
   ```bash
   claude
   # follow the auth prompt
   ```

6. **Clone the repo to a working directory**:
   ```bash
   mkdir -p /srv && cd /srv
   git clone https://github.com/<your-user>/<this-repo>.git rivalyze
   cd rivalyze
   ```

7. **Invoke Claude Code in the repo directory**:
   ```bash
   claude
   ```

8. **Tell it**: _"Read DEPLOY.md and execute it phase by phase. Stop at every checkpoint and ask me to confirm."_

From this point on, Claude Code is the agent. The phases below are written
for it to read and execute.

---

## Phase 1 — System prep

**Goal**: bring the OS up to date and install the basic build tools.

```bash
apt update && apt upgrade -y
apt install -y \
    curl wget git make build-essential ca-certificates gnupg \
    ufw python3 jq lsb-release software-properties-common \
    debian-keyring debian-archive-keyring apt-transport-https
```

**Verify**:
```bash
git --version && make --version | head -1 && python3 --version
```

All three should print versions. If `apt update` failed, check that the
droplet has network access and that the apt sources file is intact.

---

## Phase 2 — 🛑 CHECKPOINT: Security hardening

**Goal**: lock down SSH and the firewall before exposing any service to
the internet. **STOP and ask the user to confirm each substep before
applying it** — these are irreversible if mis-applied.

### 2a. Configure ufw firewall (allow only 22, 80, 443)

```bash
ufw default deny incoming
ufw default allow outgoing
ufw allow 22/tcp comment 'SSH'
ufw allow 80/tcp comment 'HTTP (Caddy redirect)'
ufw allow 443/tcp comment 'HTTPS'
```

🛑 **Ask the user**: _"I'm about to enable the firewall with ports 22, 80,
443 open. Any other ports you need open right now? (Reply 'no' to proceed
or list extras like 5432 for direct DB access during debugging.)"_

After confirmation:
```bash
ufw --force enable
ufw status verbose
```

### 2b. Optional: SSH key auth + disable password auth

🛑 **Ask the user**: _"Do you want to set up SSH key auth and disable
password login now? Recommended for production but requires you to have
your public key handy. Reply 'now' to do it, 'later' to skip, or 'paste'
followed by the key."_

If user pastes a public key:
```bash
mkdir -p ~/.ssh && chmod 700 ~/.ssh
cat >> ~/.ssh/authorized_keys <<'EOF'
<paste their key here>
EOF
chmod 600 ~/.ssh/authorized_keys
```

Then verify the user can SSH in with the key from another terminal BEFORE
disabling password auth. Once verified:
```bash
sed -i 's/^#*PasswordAuthentication.*/PasswordAuthentication no/' /etc/ssh/sshd_config
sed -i 's/^#*PermitRootLogin.*/PermitRootLogin prohibit-password/' /etc/ssh/sshd_config
systemctl restart ssh
```

🛑 **Ask the user once more before restarting ssh**: _"I'm about to restart
SSH with password auth disabled. Confirm you can already SSH in with your
key from another terminal? (yes/no — if no, I'll skip this step)"_

---

## Phase 3 — PostgreSQL 17

**Goal**: install Postgres and create the application database + user.

```bash
apt install -y postgresql postgresql-contrib
systemctl enable --now postgresql
pg_isready
```

Generate a strong DB password and create the user + database:

```bash
DB_PASSWORD=$(openssl rand -hex 16)
sudo -u postgres psql <<SQL
CREATE USER rivalyze WITH PASSWORD '$DB_PASSWORD';
CREATE DATABASE rivalyze_x402 OWNER rivalyze;
GRANT ALL PRIVILEGES ON DATABASE rivalyze_x402 TO rivalyze;
SQL
echo "DB_PASSWORD=$DB_PASSWORD" > /tmp/.deploy-secrets
chmod 600 /tmp/.deploy-secrets
```

**Verify**:
```bash
PGPASSWORD=$DB_PASSWORD psql -h localhost -U rivalyze -d rivalyze_x402 -c '\dt' 2>&1
# Should print "Did not find any relations." (no tables yet)
```

The DB password is saved to `/tmp/.deploy-secrets` so we can paste it into
the .env in Phase 9. We delete this file at the end of the runbook.

---

## Phase 4 — Redis

```bash
apt install -y redis-server
systemctl enable --now redis-server
redis-cli ping
# Should print PONG
```

---

## Phase 5 — Go 1.24

```bash
GO_VERSION=1.24.0
ARCH=$(dpkg --print-architecture)
case "$ARCH" in
  amd64) GO_ARCH=amd64 ;;
  arm64) GO_ARCH=arm64 ;;
  *) echo "unsupported arch: $ARCH"; exit 1 ;;
esac
wget -q "https://go.dev/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz" -O /tmp/go.tar.gz
rm -rf /usr/local/go
tar -C /usr/local -xzf /tmp/go.tar.gz
rm /tmp/go.tar.gz
ln -sf /usr/local/go/bin/go /usr/local/bin/go
ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt
go version
```

**Verify**: `go version` should print `go version go1.24.0 linux/...`.

---

## Phase 6 — Node.js 20 LTS

```bash
curl -fsSL https://deb.nodesource.com/setup_20.x | bash -
apt install -y nodejs
node --version && npm --version
```

**Verify**: node should print `v20.x.x` and npm should print a version.

---

## Phase 7 — golang-migrate CLI

```bash
MIGRATE_VERSION=v4.18.1
ARCH=$(dpkg --print-architecture)
case "$ARCH" in
  amd64) MIGRATE_ARCH=amd64 ;;
  arm64) MIGRATE_ARCH=arm64 ;;
esac
curl -L "https://github.com/golang-migrate/migrate/releases/download/${MIGRATE_VERSION}/migrate.linux-${MIGRATE_ARCH}.tar.gz" \
  | tar xvz -C /tmp
mv /tmp/migrate /usr/local/bin/migrate
chmod +x /usr/local/bin/migrate
migrate -version
```

---

## Phase 8 — 🛑 CHECKPOINT: Operator wallet setup

**Goal**: generate a fresh Stellar wallet for the operator treasury and
have the user fund it from their personal wallet (XLM + USDC).

🛑 **Ask the user**: _"I'm about to generate a fresh Stellar wallet for
the production treasury. You'll need to fund it manually from your
personal wallet with at least 5 XLM (for sponsoring agent accounts) and
some USDC (the example demo wallet for testing). Ready?"_

After confirmation:

```bash
cd /srv/rivalyze/backend
go run ./cmd/gen-wallet
```

This prints a fresh G-address and S-key. **Save them in 1Password or
similar** — this is the only time the S-key will be shown.

🛑 **Pause for the user**:
1. Paste the **G-address** here: `GA...`
2. From their personal Stellar wallet (Freighter, etc.), send:
   - **At least 5 XLM** to the new G-address (covers ~2 sponsored agents
     + activation reserve + buffer)
   - **At least 1 USDC** if they want to seed test wallets or fund their
     own demo agent from this VPS later (Freighter will prompt to
     establish the USDC trustline first — accept it)
3. Wait until both transfers are confirmed on stellarchain.io.

---

## Phase 9 — Backend .env configuration

**Goal**: populate `backend/.env` from the example template with
production-grade secrets.

```bash
cd /srv/rivalyze/backend
cp .env.example .env

# Generate a fresh Paseto symmetric key (32 chars)
TOKEN_KEY=$(openssl rand -hex 16)

# Generate a fresh SEP-10 server keypair (NOT funded — only signs challenges)
go run ./cmd/gen-wallet > /tmp/sep10-keys.txt
SEP10_PUB=$(grep 'Public' /tmp/sep10-keys.txt | awk '{print $NF}')
SEP10_SEC=$(grep 'Secret' /tmp/sep10-keys.txt | awk '{print $NF}')
rm /tmp/sep10-keys.txt
```

🛑 **Ask the user for the values that need their input**:
- `<DOMAIN>`: the subdomain (e.g. `rivalyze.ffarinas.com`)
- `<TREASURY_ADDR>` and `<TREASURY_SECRET>`: from Phase 8
- `<OZ_API_KEY>`: from `curl https://channels.openzeppelin.com/gen` (returns JSON with apiKey field)

Once you have those, edit `.env` to set:

```bash
DB_PASSWORD=$(grep DB_PASSWORD /tmp/.deploy-secrets | cut -d= -f2)

cat > .env <<EOF
ENV=production
SERVER_ADDRESS=127.0.0.1:8086
ALLOWED_ORIGINS=https://<DOMAIN>

DB_SOURCE=postgres://rivalyze:${DB_PASSWORD}@localhost:5432/rivalyze_x402?sslmode=disable
POSTGRES_PASSWORD=${DB_PASSWORD}

REDIS_ADDR=localhost:6379

TOKEN_SYMMETRIC_KEY=${TOKEN_KEY}
ACCESS_TOKEN_DURATION=24h
REFRESH_TOKEN_DURATION=720h

SEP10_SERVER_SECRET_KEY=${SEP10_SEC}
SEP10_SERVER_ACCOUNT_ID=${SEP10_PUB}
SEP10_HOME_DOMAIN=<DOMAIN>
SEP10_WEB_AUTH_DOMAIN=<DOMAIN>
SEP10_JWT_DURATION=24h

X402_NETWORK=stellar:pubnet
X402_USDC_ISSUER=GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN
X402_USDC_CONTRACT=CCW67TSZV3SSS2HXMBQ5JFGCKJNXKZM7UQUWUZPUTHXSTZLEO7SJMI75
X402_USDC_CODE=USDC
X402_DRY_RUN=false

X402_TREASURY_ADDRESS=<TREASURY_ADDR>
X402_TREASURY_SECRET=<TREASURY_SECRET>
X402_FACILITATOR_API_KEY=<OZ_API_KEY>
X402_FACILITATOR_URL=https://channels.openzeppelin.com/x402

SENTRY_DSN=
EOF

chmod 600 .env
```

(The `<DOMAIN>`, `<TREASURY_ADDR>`, `<TREASURY_SECRET>`, `<OZ_API_KEY>`
placeholders need to be substituted with the real values before this
heredoc is run. Use `sed -i` after writing the file, OR construct the
file in a temp variable and substitute, OR just use python/jq.)

**Verify**:
```bash
chmod 600 .env  # double-check file mode
grep -c '^X402_' .env  # should print 9
grep -c '^SEP10_' .env  # should print 5
```

---

## Phase 10 — Apply migrations + seed example data

```bash
cd /srv/rivalyze/backend
# migrate-up uses DB_SOURCE from the env file
make migrate-up
make seed
```

**Verify**:
```bash
PGPASSWORD=$DB_PASSWORD psql -h localhost -U rivalyze -d rivalyze_x402 -c '\dt' | head -20
# Should list 14 tables: organizations, users, competitors, ..., agent_calls
```

---

## Phase 11 — Build all three packages

```bash
# Backend Go binary
cd /srv/rivalyze/backend
make build
ls -la bin/rivalyze

# Frontend SPA
cd /srv/rivalyze/frontend
cat > .env <<EOF
VITE_API_URL=https://<DOMAIN>
VITE_STELLAR_NETWORK=pubnet
VITE_HORIZON_URL=https://horizon.stellar.org
VITE_EXPLORER_URL=https://stellarchain.io/explorer/public
VITE_USDC_ISSUER=GA5ZSEJYB37JRC5AVCIA5MOP4RHTM335X2KGX3IHOJAPP5RE34K4KZVN
VITE_USDC_CODE=USDC
VITE_SENTRY_DSN=
EOF
npm install
npm run build
ls -la dist/

# MCP server
cd /srv/rivalyze/mcp-server
npm install
npm run build
ls -la dist/cli.js
```

**Verify**: each step prints binaries / dist directories. If any fails,
the error message points at the broken step.

---

## Phase 12 — systemd unit for the backend

Create the unit file:

```bash
cat > /etc/systemd/system/rivalyze-api.service <<'EOF'
[Unit]
Description=Rivalyze x402 API server
After=network.target postgresql.service redis-server.service
Requires=postgresql.service redis-server.service

[Service]
Type=simple
User=root
WorkingDirectory=/srv/rivalyze/backend
EnvironmentFile=/srv/rivalyze/backend/.env
ExecStart=/srv/rivalyze/backend/bin/rivalyze
Restart=on-failure
RestartSec=5
StandardOutput=append:/var/log/rivalyze-api.log
StandardError=append:/var/log/rivalyze-api.log

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now rivalyze-api
sleep 2
systemctl status rivalyze-api --no-pager
```

**Verify**:
```bash
curl -sS http://127.0.0.1:8086/api/catalog | head -20
# Should return JSON with the 5 endpoints
```

If `systemctl status` shows a fail, check the log:
```bash
tail -50 /var/log/rivalyze-api.log
```

Common failure: missing env var, treasury secret/address mismatch,
DB connection refused. The error message will be specific.

---

## Phase 13 — Caddy install + reverse proxy + HTTPS

Add Caddy's apt repo and install:

```bash
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' \
  | gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' \
  | tee /etc/apt/sources.list.d/caddy-stable.list
apt update && apt install -y caddy
```

Write the Caddyfile:

```bash
cat > /etc/caddy/Caddyfile <<'EOF'
<DOMAIN> {
    encode gzip

    # /api/* and /demo/* go to the Go backend on localhost:8086
    handle /api/* {
        reverse_proxy 127.0.0.1:8086
    }
    handle /demo/* {
        reverse_proxy 127.0.0.1:8086
    }

    # Everything else is the SPA — serve the Vite build dir, fall back
    # to index.html for client-side routing
    handle {
        root * /srv/rivalyze/frontend/dist
        try_files {path} /index.html
        file_server
    }
}
EOF

# Substitute the domain placeholder
sed -i "s|<DOMAIN>|<actual-domain-from-user>|g" /etc/caddy/Caddyfile

systemctl reload caddy
systemctl status caddy --no-pager
```

🛑 **Wait for Let's Encrypt cert**: Caddy automatically requests a cert
on first reload. This takes ~30 seconds and requires the DNS A record to
already be propagated. Tail the Caddy log to watch:

```bash
journalctl -u caddy -f --since "1 minute ago"
# Look for "certificate obtained successfully" — Ctrl-C when you see it
```

If Caddy fails to get a cert, the most common causes are:
- DNS A record not propagated yet → `dig +short <DOMAIN>` from the VPS
  should return its own IP. If not, wait or fix the DNS panel.
- Port 80 blocked → `ufw status` should show 80 ALLOW
- Domain typo in Caddyfile → re-check `cat /etc/caddy/Caddyfile`

---

## Phase 14 — Smoke test against the public URL

```bash
DOMAIN=<actual-domain>

echo "=== /api/catalog (public, no auth) ==="
curl -sS https://$DOMAIN/api/catalog | python3 -m json.tool | head -30

echo
echo "=== /api/auth/challenge?account=GAWWHN... ==="
curl -sS "https://$DOMAIN/api/auth/challenge?account=GBXOM54XRJJR553XWU62DPYHGJREBC6F4IVYFI3C77GC5FZV2PBEYCHA" | python3 -m json.tool | head -8

echo
echo "=== Frontend root (should serve index.html) ==="
curl -sS -o /dev/null -w "HTTP %{http_code}\n" https://$DOMAIN/

echo
echo "=== /api/agent/sponsor with treasury self-address (idempotent, $0 spent) ==="
TREASURY_ADDR=<from .env>
curl -sS -X POST -H 'Content-Type: application/json' \
  -d "{\"address\":\"$TREASURY_ADDR\"}" \
  https://$DOMAIN/api/agent/sponsor | python3 -m json.tool
```

All four should succeed:
- `/api/catalog` returns JSON with 5 endpoints
- `/api/auth/challenge` returns a SEP-10 XDR
- `/` returns HTTP 200 with the SPA
- `/api/agent/sponsor` returns `already_existed: true`

If all four pass, the deploy is **live**.

---

## Phase 15 — Cleanup

```bash
rm -f /tmp/.deploy-secrets
history -c  # optional — clears the bash history that might contain secrets
```

---

## Phase 16 — Tell the user what to do next

Print this to the user:

```
✓ Deploy complete. Backend is live at https://<DOMAIN>

Next steps for the user:

1. From your Mac, test the public catalog:
     curl https://<DOMAIN>/api/catalog | jq .

2. From your Mac, run the MCP init flow against the deployed backend:
     cd <repo>/mcp-server
     RIVALYZE_BASE_URL=https://<DOMAIN> \
     RIVALYZE_FRONTEND_URL=https://<DOMAIN> \
     node dist/cli.js init
   
   This will sponsor a fresh burner wallet using the deployed treasury,
   establish the USDC trustline, sign in via SEP-10, and print a one-time
   handoff URL to the deployed agent dashboard. Open it in your browser.

3. To make a real paid call (gas + USDC settle), fund the burner with
   a small USDC amount from your personal wallet, then point your MCP
   host (Claude Code, Cursor, etc.) at the deployed backend with
   RIVALYZE_DRY_RUN=false.

4. Post-deploy security TODO (optional but recommended):
   - Set up SSH key auth and disable password login (Phase 2b)
   - Rotate the root password
   - Schedule the droplet for destruction after the hackathon submission
     (or rotate X402_TREASURY_SECRET to a fresh wallet)
```

---

## Troubleshooting

### Caddy fails to get a Let's Encrypt cert
```
journalctl -u caddy -n 100 --no-pager
```
Look for HTTP-01 challenge errors. Almost always a DNS propagation issue
or a port-80 firewall block.

### `make migrate-up` fails with "sslmode required"
DigitalOcean managed databases enforce SSL. If you're using a managed DB,
change `?sslmode=disable` to `?sslmode=require` in `DB_SOURCE`.

### `systemctl status rivalyze-api` shows "fatal: cannot start server"
Read `/var/log/rivalyze-api.log` — the binary prints a clear reason
(missing env var, invalid S-key checksum, port already in use, etc.).

### `/api/agent/sponsor` returns 503 sponsor_disabled
`X402_TREASURY_SECRET` is empty in `.env`. Re-check Phase 9.

### `/api/agent/sponsor` returns "treasury low on XLM"
The treasury has less than 5 XLM. Send more XLM to the address from your
personal wallet. The threshold is configurable in
`backend/internal/api/handler_agent.go` (`sponsorMinTreasuryXLM`).

### MCP init fails with "RIVALYZE_RPC_URL is required"
Set `RIVALYZE_RPC_URL=https://mainnet.sorobanrpc.com` in your MCP host's
env, OR rely on the default (which is the same value as of v0.1.0).

### Frontend builds locally but white-screens after deploy
Most likely `VITE_API_URL` in `frontend/.env` doesn't match the actual
domain Caddy is serving. Re-check Phase 11.

---

## Inversion checklist (to undo this deploy)

```bash
systemctl disable --now rivalyze-api
systemctl disable --now caddy
ufw disable
rm -rf /srv/rivalyze
rm -f /etc/systemd/system/rivalyze-api.service
rm -f /etc/caddy/Caddyfile
apt remove --purge -y caddy postgresql redis-server nodejs
rm -rf /var/lib/postgresql /var/lib/redis /var/log/rivalyze-api.log
```

Or, simpler: destroy the droplet from the DigitalOcean panel.
