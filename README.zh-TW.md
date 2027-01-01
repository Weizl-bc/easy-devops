# Easy-DevOps

<p align="center">
  <a href="./README.md">简体中文</a> |
  <a href="./README.en.md">English</a> |
  <b>繁體中文</b> |
  <a href="./README.ja.md">日本語</a>
</p>

極輕、穩定、跨平台的單檔維運部署中控平台。

專為 **「中控機連通外網 + 內網大量機器無外網」** 的混合部署場景設計，支援 Linux (`sh`/`bash`)、macOS (`sh`/`zsh`)、Windows (`cmd`/`powershell`)，單一執行檔內嵌前端控制台與 SQLite 資料庫，零外部相依。

## 核心架構

```text
  [瀏覽器 / GitHub Actions / 外部系統]
                │  HTTP(S) Web UI / REST API + Token
                ▼
┌──────────────────────────────────────────────────────────┐
│  中控機（通外網 + 通內網）: ./easy-devops server          │
│  ├─ 內嵌 Vue 3 + Naive UI 控制台 (go:embed)               │
│  ├─ SQLite 單檔資料庫 (WAL) + 自動輪替日誌儲存             │
│  ├─ WebSocket Hub (Agent 長連線 & 即時日誌串流推送)        │
│  ├─ 內建 SSH 客戶端 (免安裝 Agent 節點直連)                │
│  ├─ Cron 排程調度 + 通知回呼 (釘釘/飛書/企微/Webhook)      │
│  └─ 離線產物託管 (/dl/<token>/<file>)                     │
└─────────────┬──────────────────────────┬─────────────────┘
              │ 內網 WS 長連線 (主動上報) │ 內網 SSH (選填)
     ┌────────┴────────┐                 ▼
     ▼                 ▼        [Linux/macOS 無代理機]
[Windows 內網機]  [Linux/macOS 內網機]
 (cmd/powershell)  (sh/bash/zsh)
```

## 核心功能

- **極輕零相依部署**：純 Go 靜態編譯 (`CGO_ENABLED=0`)，產出全功能單檔 `easy-devops` 與極致精簡獨立代理 `easy-devops-agent`。
- **三模節點管理**：
  - `Agent` 模式（推薦）：目標機主動回連中控，無需開入站連接埠，原生支援 Windows / Linux / macOS、即時日誌、強殺程序樹。
  - `SSH` 免安裝模式：對不想放任何檔案的 Linux / macOS 節點支援密碼/私鑰直連與連通性測試。
  - `Local` 本機模式：直接在中控機執行建置與準備任務。
- **跨平台部署腳本**：支援為預設 / Linux / macOS / Windows 分別設定腳本；Windows 自動處理 CRLF 與 UTF-8 防亂碼；取消或逾時按程序群組 / `taskkill /F /T` 整樹終止。
- **批次策略與容錯**：支援並行 / 序列滾動、`Fail-Fast` 失敗即停、同任務互斥防重入、逾時控制、執行中終止與**僅重試失敗節點**。
- **外部 API / Webhook 觸發**：每個任務自帶獨立 `X-Deploy-Token`，支援非同步 (`202`) / 同步等待 (`wait: true`)、狀態與日誌輪詢介面、IP/CIDR 白名單與可選 HMAC-SHA256 簽章。
- **離線內網產物分發（V2）**：
  - 手動上傳安裝包到中控機，一鍵複製 Linux `curl` / Windows `PowerShell` 內網下載命令。
  - 任務「前置準備步驟」：先在中控機拉取外網包放入 `$EASY_ARTIFACT_DIR`，隨後自動託管並透過 `$EASY_ARTIFACT_BASE_URL/<filename>` 供無外網內網機下載。
- **排程任務與通知回呼（V2）**：內建 Cron 排程觸發（帶預覽驗證）與釘釘、飛書、企業微信、通用 Webhook 結果通知。
- **多語言控制台**：原生支援 简体中文 / English / 繁體中文 / 日本語 即時切換，自動偵測瀏覽器語言並記住偏好。
- **安全與穩定**：強制管理員登入（bcrypt + HS256 JWT）、敏感憑證 AES-256-GCM 加密儲存、機密環境變數日誌自動遮罩 (`***`)、日誌/產物自動清理防塞滿磁碟、重啟殘留任務自動標記 `interrupted`。

## 快速開始

### 1. 本機建置

**Linux / macOS：**

```bash
# 建置前端 (Vue 3 + TypeScript + Naive UI)
make web-build

# 編譯目前平台執行檔 (輸出至 bin/)
make build

# 交叉編譯全平台 (Linux/macOS/Windows)
make build-all
```

**Windows (PowerShell)：**

```powershell
# 建置前端 + 編譯 Windows 本機執行檔 (輸出至 bin\)
.\scripts\build.ps1

# 交叉編譯全平台
.\scripts\build.ps1 -All
```

### 2. 啟動中控服務

**Linux / macOS（腳本或直接執行）：**

```bash
# 使用啟動腳本（支援前景、-d 背景、status、stop、install-service、uninstall-service）
./scripts/start-server.sh --port 8080 --internal-url http://10.0.0.10:8080
./scripts/start-server.sh -d --port 8080 --internal-url http://10.0.0.10:8080
./scripts/start-server.sh status
./scripts/start-server.sh stop

# 或直接執行執行檔
./bin/easy-devops server --host 0.0.0.0 --port 8080 --data-dir ./data \
  --internal-url http://10.0.0.10:8080
```

**Windows（CMD 雙擊或 PowerShell）：**

```cmd
:: CMD 啟動（也可直接雙擊 scripts\start-server.bat）
scripts\start-server.bat
```

```powershell
# PowerShell 前景啟動
.\scripts\start-server.ps1 -Port 8080 -InternalUrl http://10.0.0.10:8080

# PowerShell 背景靜默執行 / 查看狀態 / 停止
.\scripts\start-server.ps1 -Background -Port 8080 -InternalUrl http://10.0.0.10:8080
.\scripts\start-server.ps1 -Status
.\scripts\start-server.ps1 -Stop

# PowerShell 註冊 / 移除開機自啟任務（需管理員權限）
.\scripts\start-server.ps1 -InstallService -Port 8080 -InternalUrl http://10.0.0.10:8080
.\scripts\start-server.ps1 -UninstallService
```

開啟瀏覽器存取 `http://10.0.0.10:8080`，首次進入會自動引導初始化管理員帳號。

### 3. 接入內網 Agent 節點

在控制台「節點管理」點擊「新增節點」→ 選擇 `Agent` → 點擊「接入命令」，可直接複製命令或**一鍵下載預填好中控位址與 Token 的 `.bat` / `.ps1` / `.sh` 啟動腳本**。

也可以使用倉庫內建的通用啟動腳本：

```bash
# Linux / macOS
./scripts/start-agent.sh --server http://10.0.0.10:8080 --token <TOKEN>        # 前景
./scripts/start-agent.sh -d --server http://10.0.0.10:8080 --token <TOKEN>     # 背景
./scripts/start-agent.sh install-service --server http://10.0.0.10:8080 --token <TOKEN>
```

```cmd
:: Windows CMD
scripts\start-agent.bat http://10.0.0.10:8080 <TOKEN>
```

```powershell
# Windows PowerShell（支援 -Background / -Status / -Stop / -InstallService / -UninstallService）
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN>
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN> -Background
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN> -InstallService
```

### 4. API 觸發範例

```bash
# 非同步觸發
curl -X POST "https://deploy.example.com/api/v1/trigger/<JOB_ID>" \
  -H "X-Deploy-Token: <WEBHOOK_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"params": {"VERSION": "v1.2.3"}}'

# 同步等待執行完成
curl -X POST "https://deploy.example.com/api/v1/trigger/<JOB_ID>" \
  -H "X-Deploy-Token: <WEBHOOK_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"params": {"VERSION": "v1.2.3"}, "wait": true, "wait_sec": 120}'
```

## 資料庫設定（SQLite / MySQL）

預設使用零相依 **SQLite**（保存在 `<data-dir>/data.db`）。也可在啟動時切換到 **MySQL**（若目標資料庫不存在且帳號有建庫權限，會自動建立 `utf8mb4` 資料庫並完成全部資料表遷移）：

```bash
# 方式 1：分項參數（Linux / macOS / Windows 通用）
./bin/easy-devops server --port 8080 \
  --db-driver mysql \
  --db-host 127.0.0.1 --db-port 3306 \
  --db-user root --db-password 'your-password' \
  --db-name easy_devops

# 方式 2：使用 mysql:// URL 或原生 Go DSN（會自動識別為 mysql 驅動）
./bin/easy-devops server --port 8080 \
  --db-dsn "mysql://root:your-password@127.0.0.1:3306/easy_devops"

# 方式 3：透過啟動腳本傳入
./scripts/start-server.sh -d --port 8080 --db-driver mysql --db-host 127.0.0.1 --db-user root --db-password 'your-password' --db-name easy_devops
```

```powershell
# Windows PowerShell 使用 MySQL
.\scripts\start-server.ps1 -Port 8080 -DbDriver mysql -DbHost 127.0.0.1 -DbUser root -DbPassword 'your-password' -DbName easy_devops
```

## 前端技術棧

採用 **Vue 3 (`<script setup lang="ts">`) + TypeScript + Naive UI + Vite**，全站元件化建置（**未使用 Ant Design**），按需 Tree-Shaking 後透過 Go `//go:embed` 直接嵌入後端單一執行檔。

## 安全建議

- 公網暴露中控控制台時，請在前面掛載 Nginx / Caddy 終止 HTTPS。
- 為外部 CI/CD 呼叫設定獨立 **IP 白名單** 與 **HMAC-SHA256 簽章金鑰**。
- 可透過環境變數 `EASY_DEVOPS_SECRET_KEY` 指定固定主加密金鑰（預設啟動自動產生並持久化於資料庫）。
