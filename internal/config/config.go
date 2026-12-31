package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type ServerConfig struct {
	Host            string
	Port            int
	DataDir         string
	ExternalURL     string
	InternalURL     string
	SecretKey       string
	MaxUploadMB     int64
	LogRetentionDay int
	LogMaxMB        int64
	ArtifactMaxMB   int64
}

func DefaultServerConfig() ServerConfig {
	cfg := ServerConfig{
		Host:            envOrDefault("EASY_DEVOPS_HOST", "0.0.0.0"),
		Port:            envIntOrDefault("EASY_DEVOPS_PORT", 8080),
		DataDir:         envOrDefault("EASY_DEVOPS_DATA_DIR", "./data"),
		ExternalURL:     strings.TrimRight(os.Getenv("EASY_DEVOPS_EXTERNAL_URL"), "/"),
		InternalURL:     strings.TrimRight(os.Getenv("EASY_DEVOPS_INTERNAL_URL"), "/"),
		SecretKey:       os.Getenv("EASY_DEVOPS_SECRET_KEY"),
		MaxUploadMB:     envInt64OrDefault("EASY_DEVOPS_MAX_UPLOAD_MB", 512),
		LogRetentionDay: envIntOrDefault("EASY_DEVOPS_LOG_RETENTION_DAYS", 30),
		LogMaxMB:        envInt64OrDefault("EASY_DEVOPS_LOG_MAX_MB", 200),
		ArtifactMaxMB:   envInt64OrDefault("EASY_DEVOPS_ARTIFACT_MAX_MB", 2048),
	}
	return cfg
}

func (c *ServerConfig) EnsureDirs() error {
	dirs := []string{
		c.DataDir,
		filepath.Join(c.DataDir, "logs"),
		filepath.Join(c.DataDir, "artifacts"),
		filepath.Join(c.DataDir, "artifacts", "uploads"),
		filepath.Join(c.DataDir, "artifacts", "runs"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func (c *ServerConfig) DBPath() string {
	return filepath.Join(c.DataDir, "data.db")
}

func (c *ServerConfig) LogsDir() string {
	return filepath.Join(c.DataDir, "logs")
}

func (c *ServerConfig) ArtifactsDir() string {
	return filepath.Join(c.DataDir, "artifacts")
}

type AgentConfig struct {
	ServerURL string
	Token     string
	NodeName  string
	WorkDir   string
}

func DefaultAgentConfig() AgentConfig {
	return AgentConfig{
		ServerURL: strings.TrimSpace(os.Getenv("EASY_DEVOPS_SERVER")),
		Token:     strings.TrimSpace(os.Getenv("EASY_DEVOPS_TOKEN")),
		NodeName:  strings.TrimSpace(os.Getenv("EASY_DEVOPS_NODE_NAME")),
		WorkDir:   strings.TrimSpace(os.Getenv("EASY_DEVOPS_WORK_DIR")),
	}
}

func envOrDefault(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envIntOrDefault(key string, def int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envInt64OrDefault(key string, def int64) int64 {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return def
}
