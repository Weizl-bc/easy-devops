# Easy-DevOps

<p align="center">
  <a href="./README.md">简体中文</a> |
  <b>English</b> |
  <a href="./README.zh-TW.md">繁體中文</a> |
  <a href="./README.ja.md">日本語</a>
</p>

An ultra-lightweight, reliable, cross-platform single-binary operations & deployment control hub.

Purpose-built for hybrid environments where **the hub has internet access while intranet hosts are air-gapped**. Supports Linux (`sh`/`bash`), macOS (`sh`/`zsh`), and Windows (`cmd`/`powershell`). A single binary embeds the web console and SQLite database with zero external dependencies.

## Core Architecture

```text
  [Browser / GitHub Actions / External Systems]
                │  HTTP(S) Web UI / REST API + Token
                ▼
┌──────────────────────────────────────────────────────────┐
│  Hub (Internet + Intranet): ./easy-devops server         │
│  ├─ Embedded Vue 3 + Naive UI Console (go:embed)         │
│  ├─ SQLite Single-File DB (WAL) + Rotating Log Storage   │
│  ├─ WebSocket Hub (Agent Links & Live Log Streaming)     │
│  ├─ Built-in SSH Client (Agentless Host Connection)      │
│  ├─ Cron Scheduler + Notifications (DingTalk/Feishu/etc) │
│  └─ Offline Artifact Hosting (/dl/<token>/<file>)        │
└─────────────┬──────────────────────────┬─────────────────┘
              │ Intranet WS (Outbound)   │ Intranet SSH (Optional)
     ┌────────┴────────┐                 ▼
     ▼                 ▼       [Linux/macOS Agentless Hosts]
[Windows Intranet]  [Linux/macOS Intranet]
 (cmd/powershell)     (sh/bash/zsh)
```

## Key Features

- **Ultra-lightweight zero-dependency deployment**: Pure Go static build (`CGO_ENABLED=0`) producing the full-featured single binary `easy-devops` and the minimal standalone agent `easy-devops-agent`.
- **Three node modes**:
  - `Agent` mode (recommended): Target hosts initiate outbound connections to the hub with no inbound ports required. Natively supports Windows / Linux / macOS, real-time logs, and full process-tree termination.
  - `SSH` agentless mode: Direct password / private-key connection and connectivity test for Linux / macOS hosts where you prefer not to install any files.
  - `Local` hub mode: Run build and preparation tasks directly on the hub machine.
- **Cross-platform deployment scripts**: Configure Default / Linux / macOS / Windows scripts separately; automatically handles CRLF and UTF-8 encoding on Windows; terminates entire process groups / `taskkill /F /T` trees on cancel or timeout.
- **Batch strategies & fault tolerance**: Parallel / serial rolling dispatch, `Fail-Fast`, same-job concurrency lock, timeouts, live cancellation, and **retry failed nodes only**.
- **External API / Webhook triggers**: Each job has its own `X-Deploy-Token`, supporting async (`202`) / sync wait (`wait: true`), status & log polling APIs, IP/CIDR whitelist, and optional HMAC-SHA256 signing.
- **Offline intranet artifact distribution (V2)**:
  - Upload packages manually to the hub and copy one-click Linux `curl` / Windows `PowerShell` intranet download commands.
  - Job pre-script step: fetch external packages on the hub into `$EASY_ARTIFACT_DIR`, automatically hosted at `$EASY_ARTIFACT_BASE_URL/<filename>` for air-gapped intranet nodes.
- **Cron scheduling & notifications (V2)**: Built-in Cron scheduler (with preview validation) and notifications for DingTalk, Feishu, WeCom, and generic Webhooks.
- **Multi-language console**: Built-in instant switching between 简体中文 / English / 繁體中文 / 日本語 with automatic browser language detection and persistence.
- **Security & reliability**: Mandatory admin login (bcrypt + HS256 JWT), AES-256-GCM encrypted credentials at rest, automatic secret redaction (`***`) in logs, automatic log/artifact cleanup, and orphaned tasks marked `interrupted` on restart.

## Quick Start

### 1. Build Locally

**Linux / macOS:**

```bash
# Build frontend (Vue 3 + TypeScript + Naive UI)
make web-build

# Build binaries for current platform (output to bin/)
make build

# Cross-compile for all platforms (Linux/macOS/Windows)
make build-all
```

**Windows (PowerShell):**

```powershell
# Build frontend + local Windows binaries (output to bin\)
.\scripts\build.ps1

# Cross-compile for all platforms
.\scripts\build.ps1 -All
```

### 2. Start the Hub Server

**Linux / macOS (script or direct binary):**

```bash
# Using startup script (foreground, -d background, status, stop, install-service, uninstall-service)
./scripts/start-server.sh --port 8080 --internal-url http://10.0.0.10:8080
./scripts/start-server.sh -d --port 8080 --internal-url http://10.0.0.10:8080
./scripts/start-server.sh status
./scripts/start-server.sh stop

# Or run the binary directly
./bin/easy-devops server --host 0.0.0.0 --port 8080 --data-dir ./data \
  --internal-url http://10.0.0.10:8080
```

**Windows (CMD double-click or PowerShell):**

```cmd
:: CMD startup (or double-click scripts\start-server.bat)
scripts\start-server.bat
```

```powershell
# PowerShell foreground
.\scripts\start-server.ps1 -Port 8080 -InternalUrl http://10.0.0.10:8080

# PowerShell background / status / stop
.\scripts\start-server.ps1 -Background -Port 8080 -InternalUrl http://10.0.0.10:8080
.\scripts\start-server.ps1 -Status
.\scripts\start-server.ps1 -Stop

# PowerShell register / unregister autostart task (requires Administrator)
.\scripts\start-server.ps1 -InstallService -Port 8080 -InternalUrl http://10.0.0.10:8080
.\scripts\start-server.ps1 -UninstallService
```

Open `http://10.0.0.10:8080` in your browser. On first launch, you will be guided to initialize the admin account.

### 3. Connect Intranet Agent Nodes

In the console, go to **Nodes → Add Node → Agent → Connect Cmd** to copy the startup command or **download a pre-filled `.bat` / `.ps1` / `.sh` startup script** with the hub URL and token embedded.

You can also use the repository's generic startup scripts:

```bash
# Linux / macOS
./scripts/start-agent.sh --server http://10.0.0.10:8080 --token <TOKEN>        # foreground
./scripts/start-agent.sh -d --server http://10.0.0.10:8080 --token <TOKEN>     # background
./scripts/start-agent.sh install-service --server http://10.0.0.10:8080 --token <TOKEN>
```

```cmd
:: Windows CMD
scripts\start-agent.bat http://10.0.0.10:8080 <TOKEN>
```

```powershell
# Windows PowerShell (supports -Background / -Status / -Stop / -InstallService / -UninstallService)
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN>
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN> -Background
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN> -InstallService
```

### 4. API Trigger Examples

```bash
# Async trigger
curl -X POST "https://deploy.example.com/api/v1/trigger/<JOB_ID>" \
  -H "X-Deploy-Token: <WEBHOOK_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"params": {"VERSION": "v1.2.3"}}'

# Sync wait until completion
curl -X POST "https://deploy.example.com/api/v1/trigger/<JOB_ID>" \
  -H "X-Deploy-Token: <WEBHOOK_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"params": {"VERSION": "v1.2.3"}, "wait": true, "wait_sec": 120}'
```

## Database Configuration (SQLite / MySQL)

Uses zero-dependency **SQLite** by default (stored at `<data-dir>/data.db`). You can also switch to **MySQL** at startup (automatically creates the `utf8mb4` database if missing and runs all schema migrations):

```bash
# Option 1: Individual flags (Linux / macOS / Windows)
./bin/easy-devops server --port 8080 \
  --db-driver mysql \
  --db-host 127.0.0.1 --db-port 3306 \
  --db-user root --db-password 'your-password' \
  --db-name easy_devops

# Option 2: mysql:// URL or native Go DSN (auto-detected as mysql driver)
./bin/easy-devops server --port 8080 \
  --db-dsn "mysql://root:your-password@127.0.0.1:3306/easy_devops"

# Option 3: Via startup script
./scripts/start-server.sh -d --port 8080 --db-driver mysql --db-host 127.0.0.1 --db-user root --db-password 'your-password' --db-name easy_devops
```

```powershell
# Windows PowerShell with MySQL
.\scripts\start-server.ps1 -Port 8080 -DbDriver mysql -DbHost 127.0.0.1 -DbUser root -DbPassword 'your-password' -DbName easy_devops
```

## Frontend Tech Stack

Built with **Vue 3 (`<script setup lang="ts">`) + TypeScript + Naive UI + Vite** (no Ant Design), tree-shaken and embedded directly into the Go binary via `//go:embed`.

## Security Recommendations

- Place Nginx / Caddy in front of the hub to terminate HTTPS when exposing it publicly.
- Configure dedicated **IP whitelists** and **HMAC-SHA256 signing secrets** for external CI/CD callers.
- Set a fixed master encryption key via `EASY_DEVOPS_SECRET_KEY` (otherwise auto-generated and persisted in the database on startup).
