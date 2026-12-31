package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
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

	// Database configuration (sqlite by default, mysql optional)
	DBDriver   string
	DBDSN      string
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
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

		DBDriver:   strings.ToLower(strings.TrimSpace(os.Getenv("EASY_DEVOPS_DB_DRIVER"))),
		DBDSN:      strings.TrimSpace(os.Getenv("EASY_DEVOPS_DB_DSN")),
		DBHost:     envOrDefault("EASY_DEVOPS_DB_HOST", "127.0.0.1"),
		DBPort:     envIntOrDefault("EASY_DEVOPS_DB_PORT", 3306),
		DBUser:     envOrDefault("EASY_DEVOPS_DB_USER", "root"),
		DBPassword: os.Getenv("EASY_DEVOPS_DB_PASSWORD"),
		DBName:     envOrDefault("EASY_DEVOPS_DB_NAME", "easy_devops"),
	}
	return cfg
}

func (c *ServerConfig) EffectiveDBDriver() string {
	drv := strings.ToLower(strings.TrimSpace(c.DBDriver))
	if drv == "" {
		dsn := strings.TrimSpace(c.DBDSN)
		if strings.HasPrefix(strings.ToLower(dsn), "mysql://") || strings.Contains(dsn, "@tcp(") {
			return "mysql"
		}
		return "sqlite"
	}
	switch drv {
	case "mysql", "mariadb":
		return "mysql"
	case "sqlite", "sqlite3":
		return "sqlite"
	default:
		return drv
	}
}

// BuildMySQLDSN parses either DBDSN (Go DSN or mysql:// URL) or individual DB* fields into a normalized MySQL DSN.
// It returns (dsn, dbName, safeSummaryWithoutPassword, error).
func (c *ServerConfig) BuildMySQLDSN() (string, string, string, error) {
	var mc *mysql.Config
	rawDSN := strings.TrimSpace(c.DBDSN)

	if rawDSN != "" {
		if strings.HasPrefix(strings.ToLower(rawDSN), "mysql://") {
			u, err := url.Parse(rawDSN)
			if err != nil {
				return "", "", "", fmt.Errorf("invalid mysql url: %w", err)
			}
			user := ""
			pass := ""
			if u.User != nil {
				user = u.User.Username()
				pass, _ = u.User.Password()
			}
			host := u.Hostname()
			if host == "" {
				host = "127.0.0.1"
			}
			port := u.Port()
			if port == "" {
				port = "3306"
			}
			dbName := strings.TrimPrefix(u.Path, "/")
			params := map[string]string{}
			for k, vals := range u.Query() {
				if len(vals) > 0 {
					params[k] = vals[0]
				}
			}
			mc = mysql.NewConfig()
			mc.User = user
			mc.Passwd = pass
			mc.Net = "tcp"
			mc.Addr = net.JoinHostPort(host, port)
			mc.DBName = dbName
			mc.Params = params
		} else {
			parsed, err := mysql.ParseDSN(rawDSN)
			if err != nil {
				return "", "", "", fmt.Errorf("invalid mysql dsn: %w", err)
			}
			mc = parsed
		}
	} else {
		host := strings.TrimSpace(c.DBHost)
		if host == "" {
			host = "127.0.0.1"
		}
		port := c.DBPort
		if port <= 0 {
			port = 3306
		}
		user := strings.TrimSpace(c.DBUser)
		if user == "" {
			user = "root"
		}
		dbName := strings.TrimSpace(c.DBName)
		if dbName == "" {
			dbName = "easy_devops"
		}
		mc = mysql.NewConfig()
		mc.User = user
		mc.Passwd = c.DBPassword
		mc.Net = "tcp"
		mc.Addr = net.JoinHostPort(host, strconv.Itoa(port))
		mc.DBName = dbName
	}

	if mc.Params == nil {
		mc.Params = map[string]string{}
	}
	if _, ok := mc.Params["charset"]; !ok {
		mc.Params["charset"] = "utf8mb4"
	}
	if mc.Timeout == 0 {
		mc.Timeout = 10 * time.Second
	}
	if mc.Loc == nil {
		mc.Loc = time.UTC
	}
	mc.ParseTime = false

	addr := mc.Addr
	if addr == "" {
		addr = "127.0.0.1:3306"
	}
	safeSummary := fmt.Sprintf("mysql://%s/%s", addr, mc.DBName)
	return mc.FormatDSN(), mc.DBName, safeSummary, nil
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
