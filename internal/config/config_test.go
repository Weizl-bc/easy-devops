package config

import (
	"strings"
	"testing"
)

func TestEffectiveDBDriver(t *testing.T) {
	cases := []struct {
		name string
		cfg  ServerConfig
		want string
	}{
		{"default sqlite", ServerConfig{}, "sqlite"},
		{"explicit mysql", ServerConfig{DBDriver: "MySQL"}, "mysql"},
		{"mariadb alias", ServerConfig{DBDriver: "mariadb"}, "mysql"},
		{"infer from mysql url", ServerConfig{DBDSN: "mysql://root:pw@127.0.0.1:3306/app"}, "mysql"},
		{"infer from go dsn", ServerConfig{DBDSN: "root:pw@tcp(127.0.0.1:3306)/app"}, "mysql"},
		{"explicit sqlite overrides", ServerConfig{DBDriver: "sqlite3"}, "sqlite"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.EffectiveDBDriver(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBuildMySQLDSN(t *testing.T) {
	// 1. From mysql:// URL
	cfg := ServerConfig{DBDSN: "mysql://admin:s3cr3t!@db.internal:3307/easy_devops?tls=preferred"}
	dsn, dbName, summary, err := cfg.BuildMySQLDSN()
	if err != nil {
		t.Fatalf("url dsn failed: %v", err)
	}
	if dbName != "easy_devops" {
		t.Fatalf("unexpected dbName: %q", dbName)
	}
	if strings.Contains(summary, "s3cr3t") {
		t.Fatalf("password leaked into summary: %q", summary)
	}
	if !strings.Contains(dsn, "db.internal:3307") || !strings.Contains(dsn, "charset=utf8mb4") || !strings.Contains(dsn, "tls=preferred") {
		t.Fatalf("unexpected normalized dsn: %q", dsn)
	}

	// 2. From native Go DSN
	cfg2 := ServerConfig{DBDSN: "root:pass123@tcp(10.0.0.2:3306)/mydb"}
	dsn2, db2, sum2, err := cfg2.BuildMySQLDSN()
	if err != nil {
		t.Fatalf("go dsn failed: %v", err)
	}
	if db2 != "mydb" || !strings.Contains(dsn2, "charset=utf8mb4") || strings.Contains(sum2, "pass123") {
		t.Fatalf("unexpected result: dsn=%q db=%q sum=%q", dsn2, db2, sum2)
	}

	// 3. From individual fields
	cfg3 := ServerConfig{DBHost: "127.0.0.1", DBPort: 3306, DBUser: "ops", DBPassword: "pw!", DBName: "ops_db"}
	dsn3, db3, sum3, err := cfg3.BuildMySQLDSN()
	if err != nil {
		t.Fatalf("fields dsn failed: %v", err)
	}
	if db3 != "ops_db" || sum3 != "mysql://127.0.0.1:3306/ops_db" || !strings.Contains(dsn3, "ops:pw!@tcp(127.0.0.1:3306)/ops_db") {
		t.Fatalf("unexpected result: dsn=%q db=%q sum=%q", dsn3, db3, sum3)
	}
}
