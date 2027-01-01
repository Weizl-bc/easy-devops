# Easy-DevOps

<p align="center">
  <b>简体中文</b> |
  <a href="./README.en.md">English</a> |
  <a href="./README.zh-TW.md">繁體中文</a> |
  <a href="./README.ja.md">日本語</a>
</p>

极轻、稳定、跨平台的单文件运维部署中控平台。

专为 **“中控机连通外网 + 内网大量机器无外网”** 的混合部署场景设计，支持 Linux (`sh`/`bash`)、macOS (`sh`/`zsh`)、Windows (`cmd`/`powershell`)，单二进制文件内嵌前端控制台与 SQLite 数据库，零外部依赖。

## 核心架构

```text
  [浏览器 / GitHub Actions / 外部系统]
                │  HTTP(S) Web UI / REST API + Token
                ▼
┌──────────────────────────────────────────────────────────┐
│  中控机（通外网 + 通内网）: ./easy-devops server          │
│  ├─ 内嵌 Vue 3 + Naive UI 控制台 (go:embed)               │
│  ├─ SQLite 单文件数据库 (WAL) + 自动轮转日志存储          │
│  ├─ WebSocket Hub (Agent 长连接 & 实时日志流推送)         │
│  ├─ 内置 SSH 客户端 (免装 Agent 节点直连)                 │
│  ├─ Cron 定时调度 + 通知回调 (钉钉/飞书/企微/Webhook)     │
│  └─ 离线产物托管 (/dl/<token>/<file>)                     │
└─────────────┬──────────────────────────┬─────────────────┘
              │ 内网 WS 长连接 (主动上报) │ 内网 SSH (可选)
     ┌────────┴────────┐                 ▼
     ▼                 ▼        [Linux/macOS 无代理机]
[Windows 内网机]  [Linux/macOS 内网机]
 (cmd/powershell)  (sh/bash/zsh)
```

## 核心功能

- **极轻零依赖部署**：纯 Go 静态编译 (`CGO_ENABLED=0`)，产出全功能单文件 `easy-devops` 与极致精简独立代理 `easy-devops-agent`。
- **三模节点管理**：
  - `Agent` 模式（推荐）：目标机主动回连中控，无需开入站端口，原生支持 Windows / Linux / macOS、实时日志、强杀进程树。
  - `SSH` 免装模式：对不想放任何文件的 Linux / macOS 节点支持密码/私钥直连与连通性测试。
  - `Local` 本机模式：直接在中控机执行构建与准备任务。
- **跨平台部署脚本**：支持为默认 / Linux / macOS / Windows 分别配置脚本；Windows 自动处理 CRLF 与 UTF-8 防乱码；取消或超时按进程组 / `taskkill /F /T` 整树终止。
- **批量策略与容错**：支持并行 / 串行滚动、`Fail-Fast` 失败即停、同任务互斥防重入、超时控制、执行中终止与**仅重试失败节点**。
- **外部 API / Webhook 触发**：每个任务自带独立 `X-Deploy-Token`，支持异步 (`202`) / 同步等待 (`wait: true`)、状态与日志轮询接口、IP/CIDR 白名单与可选 HMAC-SHA256 签名。
- **离线内网产物分发（V2）**：
  - 手动上传安装包到中控机，一键复制 Linux `curl` / Windows `PowerShell` 内网下载命令。
  - 任务「前置准备步骤」：先在中控机拉取外网包放入 `$EASY_ARTIFACT_DIR`，随后自动托管并通过 `$EASY_ARTIFACT_BASE_URL/<filename>` 供无外网内网机下载。
- **定时任务与通知回调（V2）**：内置 Cron 定时触发（带预览校验）与钉钉、飞书、企业微信、通用 Webhook 结果通知。
- **多语言控制台**：原生支持简体中文 / English / 繁體中文 / 日本語 实时切换，自动识别浏览器语言并记住偏好。
- **安全与稳定**：强制管理员登录（bcrypt + HS256 JWT）、敏感凭证 AES-256-GCM 加密落盘、机密环境变量日志自动脱敏 (`***`)、日志/产物自动清理防撑爆磁盘、重启残留任务自动标记 `interrupted`。

## 快速开始

### 1. 本地构建

**Linux / macOS：**

```bash
# 构建前端 (Vue 3 + TypeScript + Naive UI)
make web-build

# 编译当前平台二进制 (输出至 bin/)
make build

# 交叉编译全平台 (Linux/macOS/Windows)
make build-all
```

**Windows (PowerShell)：**

```powershell
# 构建前端 + 编译 Windows 本地二进制 (输出至 bin\)
.\scripts\build.ps1

# 交叉编译全平台
.\scripts\build.ps1 -All
```

### 2. 启动中控服务

**Linux / macOS（脚本或直接运行）：**

```bash
# 使用启动脚本（支持前台、-d 后台、status、stop、install-service、uninstall-service）
./scripts/start-server.sh --port 8080 --internal-url http://10.0.0.10:8080
./scripts/start-server.sh -d --port 8080 --internal-url http://10.0.0.10:8080
./scripts/start-server.sh status
./scripts/start-server.sh stop

# 或直接运行二进制
./bin/easy-devops server --host 0.0.0.0 --port 8080 --data-dir ./data \
  --internal-url http://10.0.0.10:8080
```

**Windows（CMD 双击或 PowerShell）：**

```cmd
:: CMD 启动（也可直接双击 scripts\start-server.bat）
scripts\start-server.bat
```

```powershell
# PowerShell 前台启动
.\scripts\start-server.ps1 -Port 8080 -InternalUrl http://10.0.0.10:8080

# PowerShell 后台静默运行 / 查看状态 / 停止
.\scripts\start-server.ps1 -Background -Port 8080 -InternalUrl http://10.0.0.10:8080
.\scripts\start-server.ps1 -Status
.\scripts\start-server.ps1 -Stop

# PowerShell 注册 / 卸载开机自启任务（需管理员权限）
.\scripts\start-server.ps1 -InstallService -Port 8080 -InternalUrl http://10.0.0.10:8080
.\scripts\start-server.ps1 -UninstallService
```

打开浏览器访问 `http://10.0.0.10:8080`，首次进入会自动引导初始化管理员账号。

### 3. 接入内网 Agent 节点

在控制台「节点管理」点击「新增节点」→ 选择 `Agent` → 点击「接入命令」，可直接复制命令或**一键下载预填好中控地址和 Token 的 `.bat` / `.ps1` / `.sh` 启动脚本**。

也可以使用仓库自带的通用启动脚本：

```bash
# Linux / macOS
./scripts/start-agent.sh --server http://10.0.0.10:8080 --token <TOKEN>        # 前台
./scripts/start-agent.sh -d --server http://10.0.0.10:8080 --token <TOKEN>     # 后台
./scripts/start-agent.sh install-service --server http://10.0.0.10:8080 --token <TOKEN>
```

```cmd
:: Windows CMD
scripts\start-agent.bat http://10.0.0.10:8080 <TOKEN>
```

```powershell
# Windows PowerShell（支持 -Background / -Status / -Stop / -InstallService / -UninstallService）
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN>
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN> -Background
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN> -InstallService
```

### 4. API 触发示例

```bash
# 异步触发
curl -X POST "https://deploy.example.com/api/v1/trigger/<JOB_ID>" \
  -H "X-Deploy-Token: <WEBHOOK_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"params": {"VERSION": "v1.2.3"}}'

# 同步等待执行完成
curl -X POST "https://deploy.example.com/api/v1/trigger/<JOB_ID>" \
  -H "X-Deploy-Token: <WEBHOOK_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"params": {"VERSION": "v1.2.3"}, "wait": true, "wait_sec": 120}'
```

## 数据库配置（SQLite / MySQL）

默认使用零依赖 **SQLite**（保存在 `<data-dir>/data.db`）。也可在启动时切换到 **MySQL**（若目标库不存在且账号有建库权限，会自动创建 `utf8mb4` 数据库并完成全部表结构迁移）：

```bash
# 方式 1：分项参数（Linux / macOS / Windows 通用）
./bin/easy-devops server --port 8080 \
  --db-driver mysql \
  --db-host 127.0.0.1 --db-port 3306 \
  --db-user root --db-password 'your-password' \
  --db-name easy_devops

# 方式 2：使用 mysql:// URL 或原生 Go DSN（会自动识别为 mysql 驱动）
./bin/easy-devops server --port 8080 \
  --db-dsn "mysql://root:your-password@127.0.0.1:3306/easy_devops"

# 方式 3：通过启动脚本传入
./scripts/start-server.sh -d --port 8080 --db-driver mysql --db-host 127.0.0.1 --db-user root --db-password 'your-password' --db-name easy_devops
```

```powershell
# Windows PowerShell 使用 MySQL
.\scripts\start-server.ps1 -Port 8080 -DbDriver mysql -DbHost 127.0.0.1 -DbUser root -DbPassword 'your-password' -DbName easy_devops
```

## 前端技术栈

采用 **Vue 3 (`<script setup lang="ts">`) + TypeScript + Naive UI + Vite**，全站组件化构建（**未使用 Ant Design**），按需 Tree-Shaking 后通过 Go `//go:embed` 直接嵌入后端单二进制。

## 安全建议

- 公网暴露中控控制台时，请在前面挂 Nginx / Caddy 终止 HTTPS。
- 为外部 CI/CD 调用配置独立 **IP 白名单** 与 **HMAC-SHA256 签名密钥**。
- 可通过环境变量 `EASY_DEVOPS_SECRET_KEY` 指定固定主加密密钥（默认启动自动生成并持久化在 SQLite）。
