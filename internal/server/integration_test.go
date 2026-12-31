package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/agent"
	"github.com/Weizl-bc/easy-devops/internal/config"
	"github.com/Weizl-bc/easy-devops/internal/crypto"
	"github.com/Weizl-bc/easy-devops/internal/model"
)

func doJSONReq(t *testing.T, method, url, token string, body any) (int, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatalf("new req: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do %s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, data
}

func TestEndToEndAgentWebhookArtifactAndRedaction(t *testing.T) {
	cfg := config.DefaultServerConfig()
	cfg.DataDir = t.TempDir()
	srv, err := New(cfg)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	defer srv.Shutdown()

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Setup admin
	code, data := doJSONReq(t, http.MethodPost, ts.URL+"/api/v1/auth/setup", "", map[string]string{
		"username": "admin",
		"password": "password123",
	})
	if code != http.StatusCreated {
		t.Fatalf("setup failed: %d %s", code, string(data))
	}
	var setupResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(data, &setupResp)
	jwtToken := setupResp.Token

	// 2. Create Agent node
	code, data = doJSONReq(t, http.MethodPost, ts.URL+"/api/v1/nodes", jwtToken, map[string]any{
		"name":    "test-agent",
		"mode":    "agent",
		"os_type": "linux",
		"tags":    []string{"offline-group"},
	})
	if code != http.StatusCreated {
		t.Fatalf("create node failed: %d %s", code, string(data))
	}
	var node model.Node
	_ = json.Unmarshal(data, &node)
	if node.AgentToken == "" {
		t.Fatalf("expected agent token")
	}

	// 3. Connect real agent over WebSocket
	agentCtx, cancelAgent := context.WithCancel(context.Background())
	defer cancelAgent()
	go func() {
		_ = agent.Run(agentCtx, config.AgentConfig{
			ServerURL: ts.URL,
			Token:     node.AgentToken,
			NodeName:  "agent-box",
		})
	}()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if srv.hub.IsNodeOnline(node.ID) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !srv.hub.IsNodeOnline(node.ID) {
		t.Fatalf("agent did not come online")
	}

	// 4. Create Job with pre_script artifact + agent script + secret env var + HMAC webhook
	hmacSecret := "my-webhook-hmac-secret"
	secretVal := "TOP_SECRET_API_KEY_987654"
	code, data = doJSONReq(t, http.MethodPost, ts.URL+"/api/v1/jobs", jwtToken, map[string]any{
		"name":                "offline-deploy",
		"target_tags":         []string{"offline-group"},
		"strategy":            "parallel",
		"pre_script_enabled":  true,
		"pre_script":          `echo "pkg-content-{{.VERSION}}" > "$EASY_ARTIFACT_DIR/release.txt"`,
		"script_default":      `echo "VER={{.VERSION}}"; echo "SECRET=$MY_SECRET"; curl -fsSL "$EASY_ARTIFACT_BASE_URL/release.txt"`,
		"params":              []map[string]any{{"key": "VERSION", "default_value": "v0.0.1"}},
		"env_vars":            []map[string]any{{"key": "MY_SECRET", "value": secretVal, "secret": true}},
		"webhook_enabled":     true,
		"webhook_hmac_secret": hmacSecret,
	})
	if code != http.StatusCreated {
		t.Fatalf("create job failed: %d %s", code, string(data))
	}
	var job model.Job
	_ = json.Unmarshal(data, &job)

	// 5. Verify secret is sanitized in GET /api/v1/jobs/{id}
	if job.EnvVars[0].Value != "" || !job.EnvVars[0].HasValue {
		t.Fatalf("secret env var was not sanitized: %+v", job.EnvVars[0])
	}

	// 6. Trigger via public Webhook with HMAC signature + wait=true
	payloadBytes, _ := json.Marshal(map[string]any{
		"params":   map[string]string{"VERSION": "v1.2.3"},
		"wait":     true,
		"wait_sec": 30,
	})
	sig := "sha256=" + crypto.ComputeHMACSHA256Hex(hmacSecret, payloadBytes)

	// First reject bad signature
	badReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/trigger/"+job.ID, bytes.NewReader(payloadBytes))
	badReq.Header.Set("Content-Type", "application/json")
	badReq.Header.Set("X-Deploy-Token", job.WebhookToken)
	badReq.Header.Set("X-Signature-256", "sha256=deadbeef")
	badResp, err := http.DefaultClient.Do(badReq)
	if err != nil {
		t.Fatalf("bad hmac req: %v", err)
	}
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad HMAC, got %d", badResp.StatusCode)
	}

	// Valid HMAC trigger
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/trigger/"+job.ID, bytes.NewReader(payloadBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Deploy-Token", job.WebhookToken)
	req.Header.Set("X-Signature-256", sig)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("trigger webhook: %v", err)
	}
	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("webhook trigger failed: %d %s", resp.StatusCode, string(respBody))
	}
	var execRec model.Execution
	_ = json.Unmarshal(respBody, &execRec)
	if execRec.Status != model.StatusSuccess {
		t.Fatalf("expected success execution, got %+v", execRec)
	}

	// 7. Fetch execution logs via webhook status endpoint and verify artifact content + redaction
	sReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/trigger/"+job.ID+"/executions/"+execRec.ID+"?include_logs=true", nil)
	sReq.Header.Set("X-Deploy-Token", job.WebhookToken)
	sResp, err := http.DefaultClient.Do(sReq)
	if err != nil {
		t.Fatalf("status req: %v", err)
	}
	sBody, _ := io.ReadAll(sResp.Body)
	sResp.Body.Close()
	var statusPayload struct {
		Execution model.Execution `json:"execution"`
		Logs      map[string]string `json:"logs"`
	}
	_ = json.Unmarshal(sBody, &statusPayload)
	neID := execRec.NodeExecutions[0].ID
	nodeLog := statusPayload.Logs[neID]
	if !strings.Contains(nodeLog, "VER=v1.2.3") {
		t.Fatalf("param not rendered in log: %q", nodeLog)
	}
	if !strings.Contains(nodeLog, "pkg-content-v1.2.3") {
		t.Fatalf("offline artifact download failed in log: %q", nodeLog)
	}
	if strings.Contains(nodeLog, secretVal) {
		t.Fatalf("secret leaked in log: %q", nodeLog)
	}
	if !strings.Contains(nodeLog, "SECRET=***") {
		t.Fatalf("expected redacted secret in log: %q", nodeLog)
	}

	// 8. Test Retry-Failed flow on a failing job
	code, data = doJSONReq(t, http.MethodPost, ts.URL+"/api/v1/jobs", jwtToken, map[string]any{
		"name":            "fail-then-retry",
		"target_node_ids": []string{node.ID},
		"script_default":  "exit 2",
	})
	if code != http.StatusCreated {
		t.Fatalf("create failing job: %d %s", code, string(data))
	}
	var failJob model.Job
	_ = json.Unmarshal(data, &failJob)

	code, data = doJSONReq(t, http.MethodPost, ts.URL+"/api/v1/jobs/"+failJob.ID+"/trigger", jwtToken, map[string]any{})
	if code != http.StatusAccepted {
		t.Fatalf("trigger failing job: %d %s", code, string(data))
	}
	var failExec model.Execution
	_ = json.Unmarshal(data, &failExec)

	wCtx, wCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer wCancel()
	doneFail, err := srv.engine.WaitExecution(wCtx, failExec.ID)
	if err != nil || doneFail.Status != model.StatusFailed {
		t.Fatalf("expected failed exec, got %+v err=%v", doneFail, err)
	}

	code, data = doJSONReq(t, http.MethodPost, ts.URL+"/api/v1/executions/"+failExec.ID+"/retry-failed", jwtToken, nil)
	if code != http.StatusAccepted {
		t.Fatalf("retry-failed failed: %d %s", code, string(data))
	}
	var retryExec model.Execution
	_ = json.Unmarshal(data, &retryExec)
	if retryExec.RetryOf != failExec.ID || retryExec.TriggerType != model.TriggerRetry {
		t.Fatalf("unexpected retry execution metadata: %+v", retryExec)
	}
	_, _ = srv.engine.WaitExecution(wCtx, retryExec.ID)
}
