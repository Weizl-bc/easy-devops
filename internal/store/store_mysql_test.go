package store

import (
	"os"
	"testing"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/config"
	"github.com/Weizl-bc/easy-devops/internal/model"
)

func runFullStoreCRUDTest(t *testing.T, s *Store) {
	t.Helper()

	// Settings upsert
	if err := s.UpdateSystemSettings(model.SystemSettings{
		ExternalURL:      "https://deploy.example.com",
		InternalURL:      "http://10.0.0.10:8080",
		LogRetentionDays: 14,
		LogMaxMB:         100,
		ArtifactTTLHours: 48,
		ArtifactMaxMB:    500,
	}); err != nil {
		t.Fatalf("UpdateSystemSettings: %v", err)
	}
	st, err := s.GetSystemSettings()
	if err != nil || st.ExternalURL != "https://deploy.example.com" || st.LogRetentionDays != 14 {
		t.Fatalf("GetSystemSettings mismatch: %+v err=%v", st, err)
	}

	// User CRUD
	u, err := s.CreateUser("tester-"+time.Now().Format("150405.000000"), "hashed")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if got, err := s.GetUserByUsername(u.Username); err != nil || got.ID != u.ID {
		t.Fatalf("GetUserByUsername: %+v err=%v", got, err)
	}
	if err := s.UpdateUserPassword(u.ID, "hashed2"); err != nil {
		t.Fatalf("UpdateUserPassword: %v", err)
	}

	// Built-in local node exists
	if localNode, err := s.GetNode("local"); err != nil || localNode.Mode != model.NodeModeLocal {
		t.Fatalf("expected built-in local node: %+v err=%v", localNode, err)
	}

	// Agent node & SSH node with encrypted fields
	agentNode, err := s.CreateNode(model.NodeUpsertRequest{
		Name:   "win-pc",
		Mode:   model.NodeModeAgent,
		OSType: "windows",
		Tags:   []string{"dev", "local-pc"},
	})
	if err != nil {
		t.Fatalf("CreateNode agent: %v", err)
	}
	if byTok, err := s.GetNodeByToken(agentNode.AgentToken); err != nil || byTok.ID != agentNode.ID {
		t.Fatalf("GetNodeByToken: %+v err=%v", byTok, err)
	}
	sshNode, err := s.CreateNode(model.NodeUpsertRequest{
		Name:        "linux-ssh",
		Mode:        model.NodeModeSSH,
		OSType:      "linux",
		SSHHost:     "10.0.0.20",
		SSHPort:     22,
		SSHUser:     "root",
		SSHAuthType: "password",
		SSHPassword: "ssh-secret-password",
	})
	if err != nil {
		t.Fatalf("CreateNode ssh: %v", err)
	}
	if gotSSH, err := s.GetNode(sshNode.ID); err != nil || gotSSH.SSHPassword != "ssh-secret-password" {
		t.Fatalf("SSH password roundtrip failed: %+v err=%v", gotSSH, err)
	}

	// Job CRUD including detached & secret env var
	job, err := s.CreateJob(model.JobUpsertRequest{
		Name:              "local-dev-server",
		TargetNodeIDs:     []string{agentNode.ID},
		Strategy:          model.StrategyParallel,
		Detached:          true,
		ScriptDefault:     "npm run dev",
		EnvVars:           []model.EnvVar{{Key: "API_KEY", Value: "secret-val", Secret: true}},
		WebhookEnabled:    true,
		WebhookHMACSecret: "hmac-secret",
	})
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}
	if !job.Detached || job.EnvVars[0].Value != "secret-val" || job.WebhookHMACSecret != "hmac-secret" {
		t.Fatalf("CreateJob fields mismatch: %+v", job)
	}

	// Execution + NodeExecutions ordering + cascade delete
	now := time.Now().UTC()
	later := now.Add(2 * time.Second)
	execRec := &model.Execution{
		ID:          "run_test_" + time.Now().Format("150405000000"),
		JobID:       job.ID,
		JobName:     job.Name,
		TriggerType: model.TriggerAPI,
		Params:      map[string]string{"VERSION": "1.0"},
		Status:      model.StatusSuccess,
		TotalNodes:  2,
		StartedAt:   now,
	}
	if err := s.CreateExecution(execRec); err != nil {
		t.Fatalf("CreateExecution: %v", err)
	}
	ne1 := &model.NodeExecution{ID: "ne_a", ExecutionID: execRec.ID, NodeID: agentNode.ID, NodeName: agentNode.Name, NodeMode: "agent", OSType: "windows", Status: model.StatusSuccess, StartedAt: &later}
	ne2 := &model.NodeExecution{ID: "ne_b", ExecutionID: execRec.ID, NodeID: sshNode.ID, NodeName: sshNode.Name, NodeMode: "ssh", OSType: "linux", Status: model.StatusSuccess, StartedAt: &now}
	if err := s.CreateNodeExecution(ne1); err != nil {
		t.Fatalf("CreateNodeExecution 1: %v", err)
	}
	if err := s.CreateNodeExecution(ne2); err != nil {
		t.Fatalf("CreateNodeExecution 2: %v", err)
	}
	gotExec, err := s.GetExecution(execRec.ID, true)
	if err != nil || len(gotExec.NodeExecutions) != 2 {
		t.Fatalf("GetExecution: %+v err=%v", gotExec, err)
	}
	if gotExec.NodeExecutions[0].ID != "ne_b" {
		t.Fatalf("expected ne_b (earlier started_at) first, got %s", gotExec.NodeExecutions[0].ID)
	}

	// Artifact
	art := &model.Artifact{
		ID:          "art_test_" + time.Now().Format("150405000000"),
		Token:       "dl_tok_" + time.Now().Format("150405000000"),
		Filename:    "app.tar.gz",
		StoragePath: "/tmp/app.tar.gz",
		SizeBytes:   1234,
		SHA256:      "abc",
		Source:      "upload",
		CreatedAt:   now,
	}
	if err := s.CreateArtifact(art); err != nil {
		t.Fatalf("CreateArtifact: %v", err)
	}
	if _, err := s.GetArtifactByTokenAndName(art.Token, art.Filename); err != nil {
		t.Fatalf("GetArtifactByTokenAndName: %v", err)
	}

	// Notification channel
	ch, err := s.CreateNotificationChannel(model.NotificationUpsertRequest{
		Name:    "ops-bot",
		Type:    model.NotifyDingTalk,
		URL:     "https://oapi.dingtalk.com/robot/send?access_token=demo",
		Secret:  "SECdemo",
		Enabled: true,
	})
	if err != nil {
		t.Fatalf("CreateNotificationChannel: %v", err)
	}
	if gotCh, err := s.GetNotificationChannel(ch.ID); err != nil || gotCh.Secret != "SECdemo" {
		t.Fatalf("GetNotificationChannel secret mismatch: %+v err=%v", gotCh, err)
	}

	// Dashboard stats
	if stats, err := s.GetDashboardStats(map[string]bool{agentNode.ID: true}); err != nil || stats.TotalNodes < 3 {
		t.Fatalf("GetDashboardStats: %+v err=%v", stats, err)
	}

	// Cascade delete execution removes node_executions
	if err := s.DeleteExecution(execRec.ID); err != nil {
		t.Fatalf("DeleteExecution: %v", err)
	}
	if nes, err := s.ListNodeExecutions(execRec.ID); err != nil || len(nes) != 0 {
		t.Fatalf("expected cascade delete of node_executions, got %d err=%v", len(nes), err)
	}
}

func TestStoreSQLite(t *testing.T) {
	cfg := config.DefaultServerConfig()
	cfg.DataDir = t.TempDir()
	s, err := Open(cfg)
	if err != nil {
		t.Fatalf("open sqlite store: %v", err)
	}
	defer s.Close()
	if s.Driver() != "sqlite" {
		t.Fatalf("expected sqlite driver, got %q", s.Driver())
	}
	runFullStoreCRUDTest(t, s)
}

func TestStoreMySQLIntegration(t *testing.T) {
	dsn := os.Getenv("EASY_DEVOPS_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("EASY_DEVOPS_TEST_MYSQL_DSN not set")
	}
	cfg := config.DefaultServerConfig()
	cfg.DataDir = t.TempDir()
	cfg.DBDriver = "mysql"
	cfg.DBDSN = dsn
	s, err := Open(cfg)
	if err != nil {
		t.Fatalf("open mysql store: %v", err)
	}
	defer s.Close()
	if s.Driver() != "mysql" {
		t.Fatalf("expected mysql driver, got %q", s.Driver())
	}
	runFullStoreCRUDTest(t, s)
}
