package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/config"
	"github.com/Weizl-bc/easy-devops/internal/crypto"
	"github.com/Weizl-bc/easy-devops/internal/model"
	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	db        *sql.DB
	encKey    []byte
	jwtSecret []byte
	cfg       config.ServerConfig
}

func Open(cfg config.ServerConfig) (*Store, error) {
	if err := cfg.EnsureDirs(); err != nil {
		return nil, fmt.Errorf("ensure dirs: %w", err)
	}
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)", filepath.ToSlash(cfg.DBPath()))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Single connection eliminates SQLITE_BUSY write contention completely while staying fast.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	s := &Store{
		db:  db,
		cfg: cfg,
	}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	if err := s.bootstrap(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("bootstrap: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) JWTSecret() []byte {
	return s.jwtSecret
}

func (s *Store) EncKey() []byte {
	return s.encKey
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS nodes (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			mode TEXT NOT NULL,
			os_type TEXT NOT NULL DEFAULT 'linux',
			arch TEXT NOT NULL DEFAULT '',
			hostname TEXT NOT NULL DEFAULT '',
			default_shell TEXT NOT NULL DEFAULT '',
			tags_json TEXT NOT NULL DEFAULT '[]',
			agent_token TEXT NOT NULL DEFAULT '',
			ssh_host TEXT NOT NULL DEFAULT '',
			ssh_port INTEGER NOT NULL DEFAULT 22,
			ssh_user TEXT NOT NULL DEFAULT '',
			ssh_auth_type TEXT NOT NULL DEFAULT 'password',
			ssh_password_enc TEXT NOT NULL DEFAULT '',
			ssh_private_key_enc TEXT NOT NULL DEFAULT '',
			ssh_passphrase_enc TEXT NOT NULL DEFAULT '',
			last_heartbeat TEXT,
			agent_version TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_nodes_agent_token ON nodes(agent_token) WHERE agent_token != '';`,
		`CREATE TABLE IF NOT EXISTS jobs (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			target_node_ids_json TEXT NOT NULL DEFAULT '[]',
			target_tags_json TEXT NOT NULL DEFAULT '[]',
			strategy TEXT NOT NULL DEFAULT 'parallel',
			fail_fast INTEGER NOT NULL DEFAULT 0,
			allow_concurrent INTEGER NOT NULL DEFAULT 0,
			timeout_sec INTEGER NOT NULL DEFAULT 600,
			work_dir TEXT NOT NULL DEFAULT '',
			shell_override TEXT NOT NULL DEFAULT '',
			script_default TEXT NOT NULL DEFAULT '',
			script_linux TEXT NOT NULL DEFAULT '',
			script_darwin TEXT NOT NULL DEFAULT '',
			script_windows TEXT NOT NULL DEFAULT '',
			pre_script_enabled INTEGER NOT NULL DEFAULT 0,
			pre_script TEXT NOT NULL DEFAULT '',
			params_json TEXT NOT NULL DEFAULT '[]',
			env_vars_json TEXT NOT NULL DEFAULT '[]',
			webhook_enabled INTEGER NOT NULL DEFAULT 1,
			webhook_token TEXT NOT NULL DEFAULT '',
			webhook_hmac_secret_enc TEXT NOT NULL DEFAULT '',
			webhook_ip_whitelist TEXT NOT NULL DEFAULT '',
			cron_enabled INTEGER NOT NULL DEFAULT 0,
			cron_expr TEXT NOT NULL DEFAULT '',
			notify_channel_ids_json TEXT NOT NULL DEFAULT '[]',
			notify_on_json TEXT NOT NULL DEFAULT '[]',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_jobs_webhook_token ON jobs(webhook_token) WHERE webhook_token != '';`,
		`CREATE TABLE IF NOT EXISTS executions (
			id TEXT PRIMARY KEY,
			job_id TEXT NOT NULL,
			job_name TEXT NOT NULL,
			trigger_type TEXT NOT NULL,
			trigger_source TEXT NOT NULL DEFAULT '',
			params_json TEXT NOT NULL DEFAULT '{}',
			status TEXT NOT NULL,
			pre_status TEXT NOT NULL DEFAULT '',
			pre_exit_code INTEGER NOT NULL DEFAULT 0,
			pre_log_path TEXT NOT NULL DEFAULT '',
			pre_error TEXT NOT NULL DEFAULT '',
			artifact_run_token TEXT NOT NULL DEFAULT '',
			retry_of TEXT NOT NULL DEFAULT '',
			total_nodes INTEGER NOT NULL DEFAULT 0,
			success_nodes INTEGER NOT NULL DEFAULT 0,
			failed_nodes INTEGER NOT NULL DEFAULT 0,
			started_at TEXT NOT NULL,
			finished_at TEXT,
			duration_ms INTEGER NOT NULL DEFAULT 0
		);`,
		`CREATE INDEX IF NOT EXISTS idx_executions_job_id ON executions(job_id);`,
		`CREATE INDEX IF NOT EXISTS idx_executions_started_at ON executions(started_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_executions_status ON executions(status);`,
		`CREATE TABLE IF NOT EXISTS node_executions (
			id TEXT PRIMARY KEY,
			execution_id TEXT NOT NULL,
			node_id TEXT NOT NULL,
			node_name TEXT NOT NULL,
			node_mode TEXT NOT NULL,
			os_type TEXT NOT NULL DEFAULT '',
			shell TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			exit_code INTEGER NOT NULL DEFAULT 0,
			log_path TEXT NOT NULL DEFAULT '',
			error_msg TEXT NOT NULL DEFAULT '',
			started_at TEXT,
			finished_at TEXT,
			duration_ms INTEGER NOT NULL DEFAULT 0,
			FOREIGN KEY(execution_id) REFERENCES executions(id) ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_node_exec_exec_id ON node_executions(execution_id);`,
		`CREATE TABLE IF NOT EXISTS artifacts (
			id TEXT PRIMARY KEY,
			token TEXT NOT NULL,
			filename TEXT NOT NULL,
			storage_path TEXT NOT NULL,
			size_bytes INTEGER NOT NULL DEFAULT 0,
			sha256 TEXT NOT NULL DEFAULT '',
			source TEXT NOT NULL DEFAULT 'upload',
			execution_id TEXT NOT NULL DEFAULT '',
			pinned INTEGER NOT NULL DEFAULT 0,
			expires_at TEXT,
			created_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_artifacts_token ON artifacts(token);`,
		`CREATE INDEX IF NOT EXISTS idx_artifacts_execution_id ON artifacts(execution_id);`,
		`CREATE TABLE IF NOT EXISTS notification_channels (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			url TEXT NOT NULL,
			secret_enc TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) bootstrap() error {
	// JWT secret
	jwtHex, err := s.getSettingRaw("jwt_secret")
	if err != nil {
		return err
	}
	if jwtHex == "" {
		jwtHex = crypto.RandomHex(32)
		if err := s.setSettingRaw("jwt_secret", jwtHex); err != nil {
			return err
		}
	}
	s.jwtSecret = crypto.DeriveKey(jwtHex)

	// Encryption key (env var overrides generated DB secret)
	if s.cfg.SecretKey != "" {
		s.encKey = crypto.DeriveKey(s.cfg.SecretKey)
	} else {
		encHex, err := s.getSettingRaw("enc_key")
		if err != nil {
			return err
		}
		if encHex == "" {
			encHex = crypto.RandomHex(32)
			if err := s.setSettingRaw("enc_key", encHex); err != nil {
				return err
			}
		}
		s.encKey = crypto.DeriveKey(encHex)
	}

	// Default system settings
	defaults := map[string]string{
		"external_url":       s.cfg.ExternalURL,
		"internal_url":       s.cfg.InternalURL,
		"log_retention_days": strconv.Itoa(s.cfg.LogRetentionDay),
		"log_max_mb":         strconv.FormatInt(s.cfg.LogMaxMB, 10),
		"artifact_ttl_hours": "168",
		"artifact_max_mb":    strconv.FormatInt(s.cfg.ArtifactMaxMB, 10),
	}
	for k, v := range defaults {
		existing, err := s.getSettingRaw(k)
		if err != nil {
			return err
		}
		if existing == "" && v != "" {
			if err := s.setSettingRaw(k, v); err != nil {
				return err
			}
		}
	}

	// Ensure built-in local node exists
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM nodes WHERE id = 'local'`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		now := formatTime(time.Now())
		hostname, _ := os.Hostname()
		tagsJSON, _ := json.Marshal([]string{"local"})
		_, err := s.db.Exec(
			`INSERT INTO nodes (id, name, description, mode, os_type, arch, hostname, default_shell, tags_json, created_at, updated_at)
			 VALUES ('local', '中控本机 (Local)', '内置中控节点，可直接执行本机脚本或进行构建准备', 'local', ?, ?, ?, '', ?, ?, ?)`,
			currentOS(), currentArch(), hostname, string(tagsJSON), now, now,
		)
		if err != nil {
			return err
		}
	}

	// Mark any leftover running/pending executions from previous crash/restart as interrupted
	now := formatTime(time.Now())
	if _, err := s.db.Exec(
		`UPDATE executions SET status = ?, finished_at = ? WHERE status IN (?, ?)`,
		model.StatusInterrupted, now, model.StatusRunning, model.StatusPending,
	); err != nil {
		return err
	}
	if _, err := s.db.Exec(
		`UPDATE node_executions SET status = ?, error_msg = CASE WHEN error_msg = '' THEN '服务重启，执行中断' ELSE error_msg END, finished_at = ? WHERE status IN (?, ?)`,
		model.StatusInterrupted, now, model.StatusRunning, model.StatusPending,
	); err != nil {
		return err
	}
	return nil
}

func (s *Store) getSettingRaw(key string) (string, error) {
	var val string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return val, err
}

func (s *Store) setSettingRaw(key, value string) error {
	now := formatTime(time.Now())
	_, err := s.db.Exec(
		`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, now,
	)
	return err
}

func (s *Store) GetSystemSettings() (*model.SystemSettings, error) {
	getStr := func(k, def string) string {
		v, err := s.getSettingRaw(k)
		if err != nil || v == "" {
			return def
		}
		return v
	}
	getInt := func(k string, def int) int {
		v := getStr(k, "")
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
		return def
	}
	getInt64 := func(k string, def int64) int64 {
		v := getStr(k, "")
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			return n
		}
		return def
	}
	return &model.SystemSettings{
		ExternalURL:      getStr("external_url", s.cfg.ExternalURL),
		InternalURL:      getStr("internal_url", s.cfg.InternalURL),
		LogRetentionDays: getInt("log_retention_days", s.cfg.LogRetentionDay),
		LogMaxMB:         getInt64("log_max_mb", s.cfg.LogMaxMB),
		ArtifactTTLHours: getInt("artifact_ttl_hours", 168),
		ArtifactMaxMB:    getInt64("artifact_max_mb", s.cfg.ArtifactMaxMB),
	}, nil
}

func (s *Store) UpdateSystemSettings(in model.SystemSettings) error {
	if in.LogRetentionDays < 1 {
		in.LogRetentionDays = 1
	}
	if in.LogMaxMB < 10 {
		in.LogMaxMB = 10
	}
	if in.ArtifactTTLHours < 1 {
		in.ArtifactTTLHours = 1
	}
	if in.ArtifactMaxMB < 50 {
		in.ArtifactMaxMB = 50
	}
	pairs := map[string]string{
		"external_url":       in.ExternalURL,
		"internal_url":       in.InternalURL,
		"log_retention_days": strconv.Itoa(in.LogRetentionDays),
		"log_max_mb":         strconv.FormatInt(in.LogMaxMB, 10),
		"artifact_ttl_hours": strconv.Itoa(in.ArtifactTTLHours),
		"artifact_max_mb":    strconv.FormatInt(in.ArtifactMaxMB, 10),
	}
	for k, v := range pairs {
		if err := s.setSettingRaw(k, v); err != nil {
			return err
		}
	}
	return nil
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t
	}
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

func parseNullTime(ns sql.NullString) *time.Time {
	if !ns.Valid || ns.String == "" {
		return nil
	}
	t := parseTime(ns.String)
	if t.IsZero() {
		return nil
	}
	return &t
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
