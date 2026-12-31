package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/config"
	"github.com/Weizl-bc/easy-devops/internal/protocol"
	"github.com/Weizl-bc/easy-devops/internal/runner"
	"github.com/Weizl-bc/easy-devops/internal/version"
	"github.com/gorilla/websocket"
)

func buildWSURL(serverURL string) (string, error) {
	raw := strings.TrimSpace(serverURL)
	if raw == "" {
		return "", fmt.Errorf("server url is required")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	case "ws", "wss":
	default:
		return "", fmt.Errorf("unsupported scheme: %s", u.Scheme)
	}
	path := strings.TrimRight(u.Path, "/")
	if !strings.HasSuffix(path, "/ws/agent") {
		path += "/ws/agent"
	}
	u.Path = path
	return u.String(), nil
}

func Run(ctx context.Context, cfg config.AgentConfig) error {
	if strings.TrimSpace(cfg.Token) == "" {
		return fmt.Errorf("agent token is required (--token)")
	}
	wsURL, err := buildWSURL(cfg.ServerURL)
	if err != nil {
		return fmt.Errorf("invalid server url: %w", err)
	}

	backoffs := []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second, 30 * time.Second}
	attempt := 0

	for {
		if ctx.Err() != nil {
			return nil
		}
		started := time.Now()
		connected, err := connectAndServe(ctx, wsURL, cfg)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			log.Printf("[agent] disconnected: %v", err)
		}
		if connected && time.Since(started) >= 5*time.Second {
			attempt = 0
		}
		wait := backoffs[attempt]
		if attempt < len(backoffs)-1 {
			attempt++
		}
		log.Printf("[agent] reconnecting to %s in %s...", wsURL, wait)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
	}
}

func connectAndServe(parentCtx context.Context, wsURL string, cfg config.AgentConfig) (bool, error) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+cfg.Token)

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}
	conn, resp, err := dialer.DialContext(parentCtx, wsURL, headers)
	if err != nil {
		if resp != nil {
			return false, fmt.Errorf("dial failed (HTTP %d): %w", resp.StatusCode, err)
		}
		return false, err
	}
	defer conn.Close()

	var writeMu sync.Mutex
	send := func(msgType string, payload any) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		return conn.WriteJSON(protocol.Message{Type: msgType, Payload: payload})
	}

	hostname, _ := os.Hostname()
	if cfg.NodeName != "" {
		hostname = cfg.NodeName
	}
	if err := send(protocol.MsgRegister, protocol.RegisterPayload{
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
		Hostname: hostname,
		Version:  version.Version,
		Shells:   runner.DetectAvailableShells(),
	}); err != nil {
		return false, fmt.Errorf("send register: %w", err)
	}
	log.Printf("[agent] connected to %s (os=%s arch=%s host=%s)", wsURL, runtime.GOOS, runtime.GOARCH, hostname)

	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	sessCtx, cancelSess := context.WithCancel(parentCtx)
	defer cancelSess()

	var tasksMu sync.Mutex
	tasks := map[string]context.CancelFunc{}

	// Close connection when parent context cancels
	go func() {
		<-sessCtx.Done()
		_ = conn.Close()
	}()

	// Heartbeat loop
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-sessCtx.Done():
				return
			case <-ticker.C:
				if err := send(protocol.MsgHeartbeat, protocol.HeartbeatPayload{Timestamp: time.Now().Unix()}); err != nil {
					cancelSess()
					return
				}
			}
		}
	}()

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			cancelSess()
			tasksMu.Lock()
			for _, cancel := range tasks {
				cancel()
			}
			tasksMu.Unlock()
			return true, err
		}
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		var env struct {
			Type    string          `json:"type"`
			Payload json.RawMessage `json:"payload"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			continue
		}

		switch env.Type {
		case protocol.MsgExecStart:
			var p protocol.ExecStartPayload
			if err := json.Unmarshal(env.Payload, &p); err != nil {
				continue
			}
			taskCtx, taskCancel := context.WithCancel(sessCtx)
			tasksMu.Lock()
			tasks[p.NodeExecID] = taskCancel
			tasksMu.Unlock()

			go func(p protocol.ExecStartPayload, tCtx context.Context) {
				defer func() {
					taskCancel()
					tasksMu.Lock()
					delete(tasks, p.NodeExecID)
					tasksMu.Unlock()
				}()

				wd := p.WorkDir
				if wd == "" {
					wd = cfg.WorkDir
				}
				res := runner.RunLocal(tCtx, runner.ExecRequest{
					Shell:      p.Shell,
					Script:     p.Script,
					WorkDir:    wd,
					Env:        p.Env,
					TimeoutSec: p.TimeoutSec,
					Detached:   p.Detached,
				}, func(stream, text string) {
					_ = send(protocol.MsgExecOutput, protocol.ExecOutputPayload{
						NodeExecID:  p.NodeExecID,
						ExecutionID: p.ExecutionID,
						Stream:      stream,
						Data:        text,
					})
				})

				_ = send(protocol.MsgExecDone, protocol.ExecDonePayload{
					NodeExecID:  p.NodeExecID,
					ExecutionID: p.ExecutionID,
					Shell:       res.Shell,
					ExitCode:    res.ExitCode,
					TimedOut:    res.TimedOut,
					Cancelled:   res.Cancelled,
					Error:       res.Error,
				})
			}(p, taskCtx)

		case protocol.MsgExecCancel:
			var p protocol.ExecCancelPayload
			if err := json.Unmarshal(env.Payload, &p); err != nil {
				continue
			}
			tasksMu.Lock()
			if cancel, ok := tasks[p.NodeExecID]; ok {
				cancel()
			}
			tasksMu.Unlock()

		case protocol.MsgHeartbeat:
			// Server ack ignored
		}
	}
}
