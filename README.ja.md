# Easy-DevOps

<p align="center">
  <a href="./README.md">简体中文</a> |
  <a href="./README.en.md">English</a> |
  <a href="./README.zh-TW.md">繁體中文</a> |
  <b>日本語</b>
</p>

超軽量・安定・クロスプラットフォーム対応の単一バイナリ運用デプロイ管理ハブ。

**「ハブは外部ネットワーク接続あり・社内ノードはオフライン」** というハイブリッド環境向けに設計されています。Linux (`sh`/`bash`)、macOS (`sh`/`zsh`)、Windows (`cmd`/`powershell`) をサポートし、単一バイナリに Web コンソールと SQLite データベースを内蔵しているため、外部依存ゼロで動作します。

## コアアーキテクチャ

```text
  [ブラウザ / GitHub Actions / 外部システム]
                │  HTTP(S) Web UI / REST API + Token
                ▼
┌──────────────────────────────────────────────────────────┐
│  ハブ（外部ネット + 社内ネット）: ./easy-devops server     │
│  ├─ 内蔵 Vue 3 + Naive UI コンソール (go:embed)           │
│  ├─ SQLite 単一ファイル DB (WAL) + 自動ローテートログ      │
│  ├─ WebSocket Hub (Agent 常時接続・リアルタイムログ配信)  │
│  ├─ 内蔵 SSH クライアント (Agent レス接続)                │
│  ├─ Cron スケジューラ + 通知 (DingTalk/Feishu/WeCom 等)   │
│  └─ オフライン成果物ホスティング (/dl/<token>/<file>)      │
└─────────────┬──────────────────────────┬─────────────────┘
              │ 社内 WS 常時接続 (能動)   │ 社内 SSH (任意)
     ┌────────┴────────┐                 ▼
     ▼                 ▼        [Linux/macOS Agent レス機]
[Windows 社内機]   [Linux/macOS 社内機]
 (cmd/powershell)  (sh/bash/zsh)
```

## 主な機能

- **超軽量・依存ゼロデプロイ**：純 Go 静的ビルド (`CGO_ENABLED=0`) により、フル機能の単一バイナリ `easy-devops` と極小の独立エージェント `easy-devops-agent` を生成します。
- **3 種類のノード接続モード**：
  - `Agent` モード（推奨）：ターゲットからハブへアウトバウンド接続するためインバウンドポート開放不要。Windows / Linux / macOS、リアルタイムログ、プロセスツリー強制終了に対応。
  - `SSH` Agent レスモード：ファイルを配置したくない Linux / macOS ノードへパスワード / 秘密鍵で直接接続・疎通テストが可能。
  - `Local` ローカルモード：ハブマシン上で直接ビルドや前処理を実行。
- **クロスプラットフォーム スクリプト**：デフォルト / Linux / macOS / Windows 別にスクリプトを設定可能。Windows では CRLF と UTF-8 文字化け対策を自動処理し、キャンセル・タイムアウト時はプロセスグループ / `taskkill /F /T` でツリーごと終了します。
- **バッチ戦略と耐障害性**：並列 / 順次ローリング実行、`Fail-Fast`（失敗時即停止）、同一ジョブ排他制御、タイムアウト、実行中の中断、**失敗ノードのみ再試行**に対応。
- **外部 API / Webhook トリガー**：ジョブごとに専用の `X-Deploy-Token` を発行。非同期 (`202`) / 同期待機 (`wait: true`)、ステータス・ログ取得 API、IP/CIDR ホワイトリスト、HMAC-SHA256 署名検証に対応。
- **オフライン社内成果物配信（V2）**：
  - パッケージをハブに手動アップロードし、Linux `curl` / Windows `PowerShell` の社内ダウンロードコマンドをワンクリックでコピー可能。
  - ジョブ「前処理ステップ」：ハブ上で外部パッケージを `$EASY_ARTIFACT_DIR` に取得すると、自動で `$EASY_ARTIFACT_BASE_URL/<filename>` としてオフライン社内ノードへ配信。
- **Cron 定期実行と通知（V2）**：プレビュー検証付き Cron スケジューラと、DingTalk、Feishu、WeCom、汎用 Webhook 通知に対応。
- **多言語コンソール**：简体中文 / English / 繁體中文 / 日本語 のリアルタイム切り替えに対応。ブラウザ言語の自動検出と設定の保存を行います。
- **セキュリティと安定性**：管理者ログイン必須（bcrypt + HS256 JWT）、認証情報の AES-256-GCM 暗号化保存、機密環境変数のログ自動マスク (`***`)、ログ・成果物の自動クリーンアップ、再起動時の残留ジョブ `interrupted` マーク。

## クイックスタート

### 1. ローカルビルド

**Linux / macOS:**

```bash
# フロントエンドをビルド (Vue 3 + TypeScript + Naive UI)
make web-build

# 現在のプラットフォーム向けにビルド (bin/ に出力)
make build

# 全プラットフォーム向けクロスコンパイル (Linux/macOS/Windows)
make build-all
```

**Windows (PowerShell):**

```powershell
# フロントエンドビルド + Windows バイナリ生成 (bin\ に出力)
.\scripts\build.ps1

# 全プラットフォーム向けクロスコンパイル
.\scripts\build.ps1 -All
```

### 2. ハブサーバーを起動

**Linux / macOS（スクリプトまたは直接実行）:**

```bash
# 起動スクリプトを使用（フォアグラウンド / -d バックグラウンド / status / stop / install-service / uninstall-service）
./scripts/start-server.sh --port 8080 --internal-url http://10.0.0.10:8080
./scripts/start-server.sh -d --port 8080 --internal-url http://10.0.0.10:8080
./scripts/start-server.sh status
./scripts/start-server.sh stop

# またはバイナリを直接実行
./bin/easy-devops server --host 0.0.0.0 --port 8080 --data-dir ./data \
  --internal-url http://10.0.0.10:8080
```

**Windows（CMD ダブルクリックまたは PowerShell）:**

```cmd
:: CMD 起動（scripts\start-server.bat のダブルクリックでも可）
scripts\start-server.bat
```

```powershell
# PowerShell フォアグラウンド起動
.\scripts\start-server.ps1 -Port 8080 -InternalUrl http://10.0.0.10:8080

# PowerShell バックグラウンド / ステータス / 停止
.\scripts\start-server.ps1 -Background -Port 8080 -InternalUrl http://10.0.0.10:8080
.\scripts\start-server.ps1 -Status
.\scripts\start-server.ps1 -Stop

# PowerShell 自動起動タスクの登録 / 解除（管理者権限が必要）
.\scripts\start-server.ps1 -InstallService -Port 8080 -InternalUrl http://10.0.0.10:8080
.\scripts\start-server.ps1 -UninstallService
```

ブラウザで `http://10.0.0.10:8080` にアクセスすると、初回は管理者アカウントの作成画面が表示されます。

### 3. 社内 Agent ノードを接続

コンソールの「ノード管理」→「ノード追加」→ `Agent` →「接続コマンド」から、コマンドのコピーまたは**ハブ URL と Token が埋め込まれた `.bat` / `.ps1` / `.sh` 起動スクリプトのダウンロード**ができます。

リポジトリ同梱の汎用起動スクリプトも利用できます：

```bash
# Linux / macOS
./scripts/start-agent.sh --server http://10.0.0.10:8080 --token <TOKEN>        # フォアグラウンド
./scripts/start-agent.sh -d --server http://10.0.0.10:8080 --token <TOKEN>     # バックグラウンド
./scripts/start-agent.sh install-service --server http://10.0.0.10:8080 --token <TOKEN>
```

```cmd
:: Windows CMD
scripts\start-agent.bat http://10.0.0.10:8080 <TOKEN>
```

```powershell
# Windows PowerShell（-Background / -Status / -Stop / -InstallService / -UninstallService 対応）
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN>
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN> -Background
.\scripts\start-agent.ps1 -Server http://10.0.0.10:8080 -Token <TOKEN> -InstallService
```

### 4. API トリガー例

```bash
# 非同期トリガー
curl -X POST "https://deploy.example.com/api/v1/trigger/<JOB_ID>" \
  -H "X-Deploy-Token: <WEBHOOK_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"params": {"VERSION": "v1.2.3"}}'

# 完了まで同期待機
curl -X POST "https://deploy.example.com/api/v1/trigger/<JOB_ID>" \
  -H "X-Deploy-Token: <WEBHOOK_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"params": {"VERSION": "v1.2.3"}, "wait": true, "wait_sec": 120}'
```

## データベース設定（SQLite / MySQL）

デフォルトでは依存ゼロの **SQLite**（`<data-dir>/data.db`）を使用します。起動時に **MySQL** へ切り替えることも可能です（対象 DB が未作成かつ権限がある場合、`utf8mb4` で自動作成しマイグレーションを実行します）：

```bash
# 方法 1: 個別フラグ指定（Linux / macOS / Windows 共通）
./bin/easy-devops server --port 8080 \
  --db-driver mysql \
  --db-host 127.0.0.1 --db-port 3306 \
  --db-user root --db-password 'your-password' \
  --db-name easy_devops

# 方法 2: mysql:// URL または Go DSN（mysql ドライバとして自動判定）
./bin/easy-devops server --port 8080 \
  --db-dsn "mysql://root:your-password@127.0.0.1:3306/easy_devops"

# 方法 3: 起動スクリプト経由で指定
./scripts/start-server.sh -d --port 8080 --db-driver mysql --db-host 127.0.0.1 --db-user root --db-password 'your-password' --db-name easy_devops
```

```powershell
# Windows PowerShell で MySQL を使用
.\scripts\start-server.ps1 -Port 8080 -DbDriver mysql -DbHost 127.0.0.1 -DbUser root -DbPassword 'your-password' -DbName easy_devops
```

## フロントエンド技術スタック

**Vue 3 (`<script setup lang="ts">`) + TypeScript + Naive UI + Vite**（Ant Design 不使用）を採用し、Tree-Shaking 後に Go `//go:embed` で単一バイナリに直接組み込んでいます。

## セキュリティ推奨事項

- インターネット公開時は Nginx / Caddy を前段に配置して HTTPS 終端を行ってください。
- 外部 CI/CD 呼び出しには専用の **IP ホワイトリスト** と **HMAC-SHA256 署名シークレット** を設定してください。
- 環境変数 `EASY_DEVOPS_SECRET_KEY` で固定のマスター暗号化キーを指定できます（未設定時は初回起動時に自動生成して DB に保存されます）。
