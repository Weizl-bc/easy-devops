package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/config"
	"github.com/Weizl-bc/easy-devops/internal/crypto"
	"github.com/Weizl-bc/easy-devops/internal/model"
	"github.com/Weizl-bc/easy-devops/internal/runner"
	"github.com/Weizl-bc/easy-devops/internal/sshclient"
	"github.com/Weizl-bc/easy-devops/internal/store"
)

var (
	ErrJobBusy      = errors.New("该任务正在运行中且未开启允许并发执行")
	ErrNoTargetNode = errors.New("未匹配到任何可执行的节点")
	envKeyRegex     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

type TriggerOptions struct {
	TriggerType     string
	TriggerSource   string
	Params          map[string]string
	OverrideNodeIDs []string
	RetryOf         string
	FallbackBaseURL string
}

type runningExecution struct {
	jobID  string
	cancel context.CancelFunc
	doneCh chan struct{}
}

type Engine struct {
	cfg      config.ServerConfig
	store    *store.Store
	logStore *store.LogStore
	hub      *Hub
	notifier *Notifier

	mu      sync.Mutex
	running map[string]*runningExecution
	jobBusy map[string]int
}

func NewEngine(cfg config.ServerConfig, st *store.Store, ls *store.LogStore, hub *Hub, notifier *Notifier) *Engine {
	return &Engine{
		cfg:      cfg,
		store:    st,
		logStore: ls,
		hub:      hub,
		notifier: notifier,
		running:  make(map[string]*runningExecution),
		jobBusy:  make(map[string]int),
	}
}

func (e *Engine) Start(jobID string, opts TriggerOptions) (*model.Execution, error) {
	job, err := e.store.GetJob(jobID)
	if err != nil {
		return nil, err
	}

	e.mu.Lock()
	if !job.AllowConcurrent && e.jobBusy[job.ID] > 0 {
		e.mu.Unlock()
		return nil, ErrJobBusy
	}
	e.mu.Unlock()

	nodes, err := e.resolveNodes(job, opts.OverrideNodeIDs)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, ErrNoTargetNode
	}

	mergedParams := make(map[string]string)
	for _, p := range job.Params {
		if p.Key != "" {
			mergedParams[p.Key] = p.DefaultValue
		}
	}
	for k, v := range opts.Params {
		mergedParams[k] = v
	}

	execID := "run_" + time.Now().UTC().Format("20060102150405") + "_" + crypto.RandomHex(4)
	now := time.Now().UTC()

	preStatus := ""
	preLogPath := ""
	runToken := ""
	if job.PreScriptEnabled && strings.TrimSpace(job.PreScript) != "" {
		preStatus = model.StatusPending
		preLogPath = filepath.ToSlash(filepath.Join(execID, "pre.log"))
		runToken = "art_" + crypto.RandomToken(18)
	}

	execRec := &model.Execution{
		ID:               execID,
		JobID:            job.ID,
		JobName:          job.Name,
		TriggerType:      opts.TriggerType,
		TriggerSource:    opts.TriggerSource,
		Params:           mergedParams,
		Status:           model.StatusRunning,
		PreStatus:        preStatus,
		PreLogPath:       preLogPath,
		ArtifactRunToken: runToken,
		RetryOf:          opts.RetryOf,
		TotalNodes:       len(nodes),
		StartedAt:        now,
	}
	if err := e.store.CreateExecution(execRec); err != nil {
		return nil, err
	}

	nodeExecs := make([]model.NodeExecution, 0, len(nodes))
	for _, n := range nodes {
		neID := "ne_" + crypto.RandomHex(6)
		shell := chooseShell(job, n)
		ne := model.NodeExecution{
			ID:          neID,
			ExecutionID: execID,
			NodeID:      n.ID,
			NodeName:    n.Name,
			NodeMode:    n.Mode,
			OSType:      n.OSType,
			Shell:       shell,
			Status:      model.StatusPending,
			LogPath:     filepath.ToSlash(filepath.Join(execID, neID+".log")),
		}
		if err := e.store.CreateNodeExecution(&ne); err != nil {
			return nil, err
		}
		nodeExecs = append(nodeExecs, ne)
	}
	execRec.NodeExecutions = nodeExecs

	runCtx, cancel := context.WithCancel(context.Background())
	re := &runningExecution{
		jobID:  job.ID,
		cancel: cancel,
		doneCh: make(chan struct{}),
	}
	e.mu.Lock()
	e.running[execID] = re
	e.jobBusy[job.ID]++
	e.mu.Unlock()

	go e.runExecution(runCtx, re, job, execRec, nodes, nodeExecs, opts.FallbackBaseURL)
	return execRec, nil
}

func (e *Engine) RetryFailed(execID, source, fallbackBaseURL string) (*model.Execution, error) {
	orig, err := e.store.GetExecution(execID, true)
	if err != nil {
		return nil, err
	}
	failedIDs := make([]string, 0)
	for _, ne := range orig.NodeExecutions {
		switch ne.Status {
		case model.StatusFailed, model.StatusTimeout, model.StatusCancelled, model.StatusInterrupted, model.StatusSkipped:
			failedIDs = append(failedIDs, ne.NodeID)
		}
	}
	if len(failedIDs) == 0 {
		return nil, fmt.Errorf("该执行记录没有需要重试的失败节点")
	}
	return e.Start(orig.JobID, TriggerOptions{
		TriggerType:     model.TriggerRetry,
		TriggerSource:   source,
		Params:          orig.Params,
		OverrideNodeIDs: failedIDs,
		RetryOf:         orig.ID,
		FallbackBaseURL: fallbackBaseURL,
	})
}

func (e *Engine) Cancel(execID string) error {
	e.mu.Lock()
	re := e.running[execID]
	e.mu.Unlock()
	if re == nil {
		return fmt.Errorf("执行已完成或不存在")
	}
	re.cancel()
	return nil
}

func (e *Engine) WaitExecution(ctx context.Context, execID string) (*model.Execution, error) {
	e.mu.Lock()
	re := e.running[execID]
	e.mu.Unlock()
	if re != nil {
		select {
		case <-re.doneCh:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return e.store.GetExecution(execID, true)
}

func (e *Engine) resolveNodes(job *model.Job, overrideIDs []string) ([]model.Node, error) {
	all, err := e.store.ListNodes()
	if err != nil {
		return nil, err
	}
	if len(overrideIDs) > 0 {
		want := map[string]bool{}
		for _, id := range overrideIDs {
			want[id] = true
		}
		out := make([]model.Node, 0, len(overrideIDs))
		for _, n := range all {
			if want[n.ID] {
				out = append(out, n)
			}
		}
		return out, nil
	}

	wantID := map[string]bool{}
	for _, id := range job.TargetNodeIDs {
		wantID[id] = true
	}
	wantTag := map[string]bool{}
	for _, t := range job.TargetTags {
		wantTag[strings.TrimSpace(t)] = true
	}

	out := make([]model.Node, 0)
	for _, n := range all {
		matched := wantID[n.ID]
		if !matched && len(wantTag) > 0 {
			for _, t := range n.Tags {
				if wantTag[t] {
					matched = true
					break
				}
			}
		}
		if matched {
			out = append(out, n)
		}
	}
	return out, nil
}

func chooseShell(job *model.Job, n model.Node) string {
	if s := strings.TrimSpace(job.ShellOverride); s != "" {
		return s
	}
	if s := strings.TrimSpace(n.DefaultShell); s != "" {
		return s
	}
	return runner.DefaultShellForOS(n.OSType)
}

func chooseScript(job *model.Job, osType string) string {
	switch strings.ToLower(osType) {
	case "linux":
		if strings.TrimSpace(job.ScriptLinux) != "" {
			return job.ScriptLinux
		}
	case "darwin", "macos":
		if strings.TrimSpace(job.ScriptDarwin) != "" {
			return job.ScriptDarwin
		}
	case "windows":
		if strings.TrimSpace(job.ScriptWindows) != "" {
			return job.ScriptWindows
		}
	}
	return job.ScriptDefault
}

func renderParams(script string, params map[string]string) string {
	out := script
	for k, v := range params {
		out = strings.ReplaceAll(out, "{{."+k+"}}", v)
		out = strings.ReplaceAll(out, "{{ ."+k+" }}", v)
	}
	return out
}

func (e *Engine) resolveInternalServerURL(fallback string) string {
	settings, err := e.store.GetSystemSettings()
	if err == nil {
		if u := strings.TrimRight(strings.TrimSpace(settings.InternalURL), "/"); u != "" {
			return u
		}
		if u := strings.TrimRight(strings.TrimSpace(settings.ExternalURL), "/"); u != "" {
			return u
		}
	}
	if fb := strings.TrimRight(strings.TrimSpace(fallback), "/"); fb != "" {
		return fb
	}
	host := e.cfg.Host
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = detectLocalIP()
	}
	return fmt.Sprintf("http://%s:%d", host, e.cfg.Port)
}

func detectLocalIP() string {
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				var ip net.IP
				switch v := addr.(type) {
				case *net.IPNet:
					ip = v.IP
				case *net.IPAddr:
					ip = v.IP
				}
				if ip != nil && ip.To4() != nil && !ip.IsLoopback() {
					return ip.String()
				}
			}
		}
	}
	return "127.0.0.1"
}

func (e *Engine) buildEnvAndRedactor(job *model.Job, execRec *model.Execution, node *model.Node, serverURL string, extra map[string]string) (map[string]string, *runner.Redactor) {
	env := map[string]string{
		"EASY_RUN_ID":       execRec.ID,
		"EASY_JOB_ID":       job.ID,
		"EASY_JOB_NAME":     job.Name,
		"EASY_TRIGGER_TYPE": execRec.TriggerType,
		"EASY_SERVER_URL":   serverURL,
	}
	if node != nil {
		env["EASY_NODE_ID"] = node.ID
		env["EASY_NODE_NAME"] = node.Name
		env["EASY_NODE_OS"] = node.OSType
	}
	for k, v := range execRec.Params {
		env["EASY_PARAM_"+k] = v
		if envKeyRegex.MatchString(k) {
			env[k] = v
		}
	}
	secrets := make([]string, 0)
	for _, ev := range job.EnvVars {
		if strings.TrimSpace(ev.Key) == "" {
			continue
		}
		env[ev.Key] = ev.Value
		if ev.Secret && ev.Value != "" {
			secrets = append(secrets, ev.Value)
		}
	}
	for k, v := range extra {
		env[k] = v
	}
	return env, runner.NewRedactor(secrets)
}

func (e *Engine) emitLog(execID, target, logPath, stream, raw string, redactor *runner.Redactor) {
	if raw == "" {
		return
	}
	safe := redactor.Redact(raw)
	if logPath != "" {
		_ = e.logStore.Append(logPath, safe)
	}
	e.hub.BroadcastExecution(StreamEvent{
		Type:        "log",
		ExecutionID: execID,
		Target:      target,
		Stream:      stream,
		Data:        safe,
	})
}

func (e *Engine) runExecution(runCtx context.Context, re *runningExecution, job *model.Job, execRec *model.Execution, nodes []model.Node, nodeExecs []model.NodeExecution, fallbackBaseURL string) {
	defer func() {
		e.mu.Lock()
		delete(e.running, execRec.ID)
		e.jobBusy[job.ID]--
		if e.jobBusy[job.ID] <= 0 {
			delete(e.jobBusy, job.ID)
		}
		e.mu.Unlock()
		close(re.doneCh)
		re.cancel()
	}()

	serverURL := e.resolveInternalServerURL(fallbackBaseURL)
	artifactExtraEnv := map[string]string{}

	// V2: Pre-script executed on the control server to prepare/download artifacts for offline internal nodes.
	if job.PreScriptEnabled && strings.TrimSpace(job.PreScript) != "" {
		runArtDir := filepath.Join(e.cfg.ArtifactsDir(), "runs", execRec.ID)
		_ = os.MkdirAll(runArtDir, 0o755)

		_ = e.store.UpdateExecutionPre(execRec.ID, model.StatusRunning, 0, "")
		e.hub.BroadcastExecution(StreamEvent{
			Type:        "pre_status",
			ExecutionID: execRec.ID,
			Target:      "pre",
			Status:      model.StatusRunning,
		})

		env, redactor := e.buildEnvAndRedactor(job, execRec, nil, serverURL, map[string]string{
			"EASY_ARTIFACT_DIR": runArtDir,
		})
		preScript := renderParams(job.PreScript, execRec.Params)
		e.emitLog(execRec.ID, "pre", execRec.PreLogPath, "system",
			fmt.Sprintf("[easy-devops] 开始在中控机执行前置准备步骤 (EASY_ARTIFACT_DIR=%s)\n", runArtDir), redactor)

		res := runner.RunLocal(runCtx, runner.ExecRequest{
			Script:     preScript,
			WorkDir:    runArtDir,
			Env:        env,
			TimeoutSec: job.TimeoutSec,
		}, func(stream, text string) {
			e.emitLog(execRec.ID, "pre", execRec.PreLogPath, stream, text, redactor)
		})

		if res.Error != "" {
			e.emitLog(execRec.ID, "pre", execRec.PreLogPath, "stderr", "\n[error] "+res.Error+"\n", redactor)
		}

		preFinal := model.StatusSuccess
		if res.Cancelled {
			preFinal = model.StatusCancelled
		} else if res.TimedOut {
			preFinal = model.StatusTimeout
		} else if res.ExitCode != 0 || res.Error != "" {
			preFinal = model.StatusFailed
		}
		_ = e.store.UpdateExecutionPre(execRec.ID, preFinal, res.ExitCode, res.Error)
		e.hub.BroadcastExecution(StreamEvent{
			Type:        "pre_status",
			ExecutionID: execRec.ID,
			Target:      "pre",
			Status:      preFinal,
			ExitCode:    res.ExitCode,
			ErrorMsg:    res.Error,
		})

		if preFinal != model.StatusSuccess {
			now := time.Now().UTC()
			for i := range nodeExecs {
				_ = e.store.UpdateNodeExecution(nodeExecs[i].ID, nodeExecs[i].Shell, model.StatusSkipped, 0, "前置步骤失败，已跳过", nil, &now, 0)
				e.hub.BroadcastExecution(StreamEvent{
					Type:        "node_status",
					ExecutionID: execRec.ID,
					NodeExecID:  nodeExecs[i].ID,
					Target:      nodeExecs[i].ID,
					Status:      model.StatusSkipped,
					ErrorMsg:    "前置步骤失败，已跳过",
				})
			}
			dur := now.Sub(execRec.StartedAt).Milliseconds()
			_ = e.store.UpdateExecutionStatus(execRec.ID, preFinal, 0, len(nodeExecs), &now, dur)
			e.hub.BroadcastExecution(StreamEvent{
				Type:        "exec_status",
				ExecutionID: execRec.ID,
				Status:      preFinal,
				SuccessCnt:  0,
				FailedCnt:   len(nodeExecs),
				DurationMs:  dur,
			})
			e.sendNotifications(job, execRec.ID)
			return
		}

		// Register generated files in runArtDir as downloadable artifacts for offline internal nodes.
		names := e.registerRunArtifacts(execRec.ID, execRec.ArtifactRunToken, runArtDir)
		if len(names) > 0 {
			baseURL := fmt.Sprintf("%s/dl/%s", serverURL, execRec.ArtifactRunToken)
			artifactExtraEnv["EASY_ARTIFACT_BASE_URL"] = baseURL
			artifactExtraEnv["EASY_ARTIFACTS"] = strings.Join(names, ",")
			e.emitLog(execRec.ID, "pre", execRec.PreLogPath, "system",
				fmt.Sprintf("[easy-devops] 已发布 %d 个离线分发产物: %s (下载地址前缀: %s)\n", len(names), strings.Join(names, ", "), baseURL), redactor)
		}
	}

	// Execute on target nodes
	execCtx, execCancel := context.WithCancel(runCtx)
	defer execCancel()

	runOne := func(node model.Node, ne model.NodeExecution) (status string) {
		start := time.Now().UTC()
		_ = e.store.UpdateNodeExecution(ne.ID, ne.Shell, model.StatusRunning, 0, "", &start, nil, 0)
		e.hub.BroadcastExecution(StreamEvent{
			Type:        "node_status",
			ExecutionID: execRec.ID,
			NodeExecID:  ne.ID,
			Target:      ne.ID,
			Status:      model.StatusRunning,
			Shell:       ne.Shell,
		})

		env, redactor := e.buildEnvAndRedactor(job, execRec, &node, serverURL, artifactExtraEnv)
		rawScript := chooseScript(job, node.OSType)
		script := renderParams(rawScript, execRec.Params)

		modeHint := ""
		if job.Detached {
			modeHint = " | 模式: 后台脱离"
		}
		e.emitLog(execRec.ID, ne.ID, ne.LogPath, "system",
			fmt.Sprintf("[easy-devops] 节点: %s (%s/%s) | Shell: %s%s\n", node.Name, node.Mode, node.OSType, ne.Shell, modeHint), redactor)

		var res runner.ExecResult
		if strings.TrimSpace(script) == "" {
			res = runner.ExecResult{Shell: ne.Shell, ExitCode: -1, Error: "未配置适用于该平台的部署脚本"}
		} else {
			req := runner.ExecRequest{
				Shell:      ne.Shell,
				Script:     script,
				WorkDir:    job.WorkDir,
				Env:        env,
				TimeoutSec: job.TimeoutSec,
				Detached:   job.Detached,
			}
			onOut := func(stream, text string) {
				e.emitLog(execRec.ID, ne.ID, ne.LogPath, stream, text, redactor)
			}
			switch node.Mode {
			case model.NodeModeLocal:
				res = runner.RunLocal(execCtx, req, onOut)
			case model.NodeModeAgent:
				res = e.hub.DispatchToAgent(execCtx, node.ID, execRec.ID, ne.ID, req, onOut)
			case model.NodeModeSSH:
				res = sshclient.RunSSH(execCtx, sshclient.Config{
					Host:       node.SSHHost,
					Port:       node.SSHPort,
					User:       node.SSHUser,
					AuthType:   node.SSHAuthType,
					Password:   node.SSHPassword,
					PrivateKey: node.SSHPrivateKey,
					Passphrase: node.SSHPassphrase,
				}, req, onOut)
			default:
				res = runner.ExecResult{Shell: ne.Shell, ExitCode: -1, Error: "unsupported node mode: " + node.Mode}
			}
		}

		if res.Error != "" {
			e.emitLog(execRec.ID, ne.ID, ne.LogPath, "stderr", "\n[error] "+res.Error+"\n", redactor)
		}
		fin := time.Now().UTC()
		dur := fin.Sub(start).Milliseconds()

		finalShell := ne.Shell
		if res.Shell != "" {
			finalShell = res.Shell
		}
		switch {
		case res.Cancelled:
			status = model.StatusCancelled
		case res.TimedOut:
			status = model.StatusTimeout
		case res.ExitCode == 0 && res.Error == "":
			status = model.StatusSuccess
		default:
			status = model.StatusFailed
		}
		e.emitLog(execRec.ID, ne.ID, ne.LogPath, "system",
			fmt.Sprintf("\n[easy-devops] 执行结束 | 状态: %s | ExitCode: %d | 耗时: %dms\n", status, res.ExitCode, dur), redactor)

		_ = e.store.UpdateNodeExecution(ne.ID, finalShell, status, res.ExitCode, res.Error, &start, &fin, dur)
		e.hub.BroadcastExecution(StreamEvent{
			Type:        "node_status",
			ExecutionID: execRec.ID,
			NodeExecID:  ne.ID,
			Target:      ne.ID,
			Status:      status,
			Shell:       finalShell,
			ExitCode:    res.ExitCode,
			ErrorMsg:    res.Error,
			DurationMs:  dur,
		})
		return status
	}

	var resMu sync.Mutex
	statuses := make([]string, len(nodes))
	if job.Strategy == model.StrategySerial {
		failedStop := false
		for i := range nodes {
			if failedStop || runCtx.Err() != nil {
				now := time.Now().UTC()
				reason := "已取消"
				st := model.StatusCancelled
				if failedStop {
					reason = "Fail-Fast: 前置节点失败已跳过"
					st = model.StatusSkipped
				}
				statuses[i] = st
				_ = e.store.UpdateNodeExecution(nodeExecs[i].ID, nodeExecs[i].Shell, st, 0, reason, nil, &now, 0)
				e.hub.BroadcastExecution(StreamEvent{
					Type:        "node_status",
					ExecutionID: execRec.ID,
					NodeExecID:  nodeExecs[i].ID,
					Target:      nodeExecs[i].ID,
					Status:      st,
					ErrorMsg:    reason,
				})
				continue
			}
			st := runOne(nodes[i], nodeExecs[i])
			statuses[i] = st
			if job.FailFast && st != model.StatusSuccess {
				failedStop = true
			}
		}
	} else {
		var wg sync.WaitGroup
		for i := range nodes {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				st := runOne(nodes[idx], nodeExecs[idx])
				resMu.Lock()
				statuses[idx] = st
				resMu.Unlock()
				if job.FailFast && st != model.StatusSuccess {
					execCancel()
				}
			}(i)
		}
		wg.Wait()
	}

	successCnt, failedCnt, cancelledCnt, timeoutCnt := 0, 0, 0, 0
	for _, st := range statuses {
		switch st {
		case model.StatusSuccess:
			successCnt++
		case model.StatusCancelled:
			cancelledCnt++
			failedCnt++
		case model.StatusTimeout:
			timeoutCnt++
			failedCnt++
		default:
			failedCnt++
		}
	}

	overall := model.StatusSuccess
	switch {
	case successCnt == len(nodes):
		overall = model.StatusSuccess
	case runCtx.Err() != nil && successCnt == 0:
		overall = model.StatusCancelled
	case successCnt > 0 && failedCnt > 0:
		overall = model.StatusPartialFailed
	case timeoutCnt == len(nodes):
		overall = model.StatusTimeout
	case cancelledCnt == len(nodes):
		overall = model.StatusCancelled
	default:
		overall = model.StatusFailed
	}

	fin := time.Now().UTC()
	dur := fin.Sub(execRec.StartedAt).Milliseconds()
	_ = e.store.UpdateExecutionStatus(execRec.ID, overall, successCnt, failedCnt, &fin, dur)
	e.hub.BroadcastExecution(StreamEvent{
		Type:        "exec_status",
		ExecutionID: execRec.ID,
		Status:      overall,
		SuccessCnt:  successCnt,
		FailedCnt:   failedCnt,
		DurationMs:  dur,
	})
	e.hub.BroadcastExecution(StreamEvent{
		Type:        "done",
		ExecutionID: execRec.ID,
		Status:      overall,
	})
	e.sendNotifications(job, execRec.ID)
}

func (e *Engine) registerRunArtifacts(execID, runToken, dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	settings, err := e.store.GetSystemSettings()
	ttl := 168 * time.Hour
	if err == nil && settings.ArtifactTTLHours > 0 {
		ttl = time.Duration(settings.ArtifactTTLHours) * time.Hour
	}
	exp := time.Now().UTC().Add(ttl)

	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		fullPath := filepath.Join(dir, name)
		info, err := entry.Info()
		if err != nil {
			continue
		}
		sum, err := fileSHA256(fullPath)
		if err != nil {
			continue
		}
		art := &model.Artifact{
			ID:          "art_" + crypto.RandomHex(6),
			Token:       runToken,
			Filename:    name,
			StoragePath: fullPath,
			SizeBytes:   info.Size(),
			SHA256:      sum,
			Source:      "pre_script",
			ExecutionID: execID,
			Pinned:      false,
			ExpiresAt:   &exp,
			CreatedAt:   time.Now().UTC(),
		}
		if err := e.store.CreateArtifact(art); err == nil {
			names = append(names, name)
		}
	}
	return names
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (e *Engine) sendNotifications(job *model.Job, execID string) {
	if e.notifier == nil || len(job.NotifyChannelIDs) == 0 {
		return
	}
	execRec, err := e.store.GetExecution(execID, true)
	if err != nil {
		return
	}
	shouldNotify := false
	if len(job.NotifyOn) == 0 {
		shouldNotify = execRec.Status != model.StatusSuccess
	} else {
		for _, s := range job.NotifyOn {
			if s == execRec.Status {
				shouldNotify = true
				break
			}
		}
	}
	if !shouldNotify {
		return
	}
	go e.notifier.NotifyExecution(job.NotifyChannelIDs, execRec)
}
