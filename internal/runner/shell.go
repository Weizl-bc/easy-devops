package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

type ExecRequest struct {
	Shell      string
	Script     string
	WorkDir    string
	Env        map[string]string
	TimeoutSec int
	Detached   bool
}

type ExecResult struct {
	Shell     string
	ExitCode  int
	TimedOut  bool
	Cancelled bool
	Error     string
}

func DetectAvailableShells() []string {
	var candidates []string
	if runtime.GOOS == "windows" {
		candidates = []string{"cmd", "powershell", "pwsh", "bash"}
	} else {
		candidates = []string{"sh", "bash", "zsh", "pwsh"}
	}
	out := make([]string, 0, len(candidates))
	for _, sh := range candidates {
		if _, err := exec.LookPath(resolveShellBin(sh)); err == nil {
			out = append(out, sh)
		}
	}
	if len(out) == 0 {
		if runtime.GOOS == "windows" {
			return []string{"cmd"}
		}
		return []string{"sh"}
	}
	return out
}

func DefaultShellForOS(goos string) string {
	if goos == "windows" {
		return "cmd"
	}
	return "sh"
}

func resolveShellBin(shell string) string {
	switch strings.ToLower(strings.TrimSpace(shell)) {
	case "", "default":
		if runtime.GOOS == "windows" {
			return "cmd.exe"
		}
		return "sh"
	case "cmd", "cmd.exe":
		return "cmd.exe"
	case "powershell", "powershell.exe":
		return "powershell.exe"
	case "pwsh", "pwsh.exe":
		return "pwsh"
	default:
		return strings.TrimSpace(shell)
	}
}

func NormalizeShellName(shell string) string {
	s := strings.ToLower(strings.TrimSpace(shell))
	switch s {
	case "", "default":
		return DefaultShellForOS(runtime.GOOS)
	case "cmd.exe":
		return "cmd"
	case "powershell.exe":
		return "powershell"
	default:
		return s
	}
}

func NormalizeScriptNewlines(script, shell string) string {
	s := strings.ReplaceAll(script, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	if shell == "cmd" || shell == "cmd.exe" {
		s = strings.ReplaceAll(s, "\n", "\r\n")
	}
	return s
}

func decodeOutput(chunk []byte) string {
	if len(chunk) == 0 {
		return ""
	}
	if utf8.Valid(chunk) {
		return string(chunk)
	}
	if runtime.GOOS == "windows" {
		if decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(chunk); err == nil {
			return string(decoded)
		}
	}
	return string(chunk)
}

func RunLocal(parentCtx context.Context, req ExecRequest, onOutput func(stream, text string)) ExecResult {
	shellName := NormalizeShellName(req.Shell)
	shellBin := resolveShellBin(shellName)

	timeout := time.Duration(req.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	// Write script to a temp file to avoid multi-line escaping pitfalls across shells.
	var ext, content string
	var args []string
	switch shellName {
	case "cmd":
		ext = ".cmd"
		content = "@echo off\r\nchcp 65001 >nul 2>&1\r\n" + NormalizeScriptNewlines(req.Script, "cmd")
		if !strings.HasSuffix(content, "\r\n") {
			content += "\r\n"
		}
	case "powershell", "pwsh":
		ext = ".ps1"
		prefix := "[Console]::OutputEncoding = [System.Text.Encoding]::UTF8\n$OutputEncoding = [System.Text.Encoding]::UTF8\n"
		content = prefix + NormalizeScriptNewlines(req.Script, "powershell")
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
	default:
		ext = ".sh"
		content = NormalizeScriptNewlines(req.Script, "sh")
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
	}

	if req.Detached {
		return runLocalDetached(req, shellName, shellBin, ext, content, onOutput)
	}

	tmpDir := os.TempDir()
	tmpFile, err := os.CreateTemp(tmpDir, "easy-devops-*"+ext)
	if err != nil {
		return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("create temp script: %v", err)}
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpFile.WriteString(content); err != nil {
		_ = tmpFile.Close()
		return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("write temp script: %v", err)}
	}
	_ = tmpFile.Close()
	if runtime.GOOS != "windows" {
		_ = os.Chmod(tmpPath, 0o700)
	}

	switch shellName {
	case "cmd":
		args = []string{"/D", "/C", tmpPath}
	case "powershell", "pwsh":
		args = []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", tmpPath}
	default:
		args = []string{tmpPath}
	}

	cmd := exec.Command(shellBin, args...)
	configureProcAttr(cmd)

	if wd := strings.TrimSpace(req.WorkDir); wd != "" {
		absWD, err := filepath.Abs(wd)
		if err == nil {
			wd = absWD
		}
		if info, err := os.Stat(wd); err != nil || !info.IsDir() {
			return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("work_dir does not exist or is not a directory: %s", req.WorkDir)}
		}
		cmd.Dir = wd
	}

	env := os.Environ()
	for k, v := range req.Env {
		if strings.TrimSpace(k) != "" {
			env = append(env, k+"="+v)
		}
	}
	cmd.Env = env

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("stdout pipe: %v", err)}
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("stderr pipe: %v", err)}
	}

	if err := cmd.Start(); err != nil {
		return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("start %s: %v", shellBin, err)}
	}

	doneCh := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			killProcessTree(cmd)
		case <-doneCh:
		}
	}()

	var wg sync.WaitGroup
	var outMu sync.Mutex
	readStream := func(streamName string, r io.Reader) {
		defer wg.Done()
		buf := make([]byte, 4096)
		var pending []byte
		for {
			n, rerr := r.Read(buf)
			if n > 0 {
				pending = append(pending, buf[:n]...)
				// Avoid splitting a multi-byte UTF-8 sequence across chunks.
				emitLen := len(pending)
				if !utf8.Valid(pending) && emitLen > 0 {
					// Back off up to 3 bytes if the tail is an incomplete UTF-8 rune.
					for back := 1; back <= 3 && back < emitLen; back++ {
						if utf8.Valid(pending[:emitLen-back]) {
							emitLen -= back
							break
						}
					}
				}
				if emitLen > 0 {
					text := decodeOutput(pending[:emitLen])
					pending = append(pending[:0], pending[emitLen:]...)
					if onOutput != nil && text != "" {
						outMu.Lock()
						onOutput(streamName, text)
						outMu.Unlock()
					}
				}
			}
			if rerr != nil {
				if len(pending) > 0 && onOutput != nil {
					text := decodeOutput(pending)
					if text != "" {
						outMu.Lock()
						onOutput(streamName, text)
						outMu.Unlock()
					}
				}
				return
			}
		}
	}

	wg.Add(2)
	go readStream("stdout", stdout)
	go readStream("stderr", stderr)
	wg.Wait()

	waitErr := cmd.Wait()
	close(doneCh)

	res := ExecResult{Shell: shellName}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		res.TimedOut = true
		res.ExitCode = -1
		res.Error = fmt.Sprintf("execution timed out after %ds", int(timeout.Seconds()))
		return res
	}
	if errors.Is(parentCtx.Err(), context.Canceled) {
		res.Cancelled = true
		res.ExitCode = -1
		res.Error = "execution cancelled"
		return res
	}
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
			return res
		}
		res.ExitCode = -1
		res.Error = waitErr.Error()
		return res
	}
	res.ExitCode = 0
	return res
}

func cleanupOldDetachedFiles(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-24 * time.Hour)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

func runLocalDetached(req ExecRequest, shellName, shellBin, ext, content string, onOutput func(stream, text string)) ExecResult {
	detachedDir := filepath.Join(os.TempDir(), "easy-devops-detached")
	if err := os.MkdirAll(detachedDir, 0o755); err != nil {
		return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("create detached dir: %v", err)}
	}
	cleanupOldDetachedFiles(detachedDir)

	stamp := fmt.Sprintf("%d-%d", time.Now().UnixNano(), os.Getpid())
	scriptPath := filepath.Join(detachedDir, "bg-"+stamp+ext)
	logPath := filepath.Join(detachedDir, "bg-"+stamp+".log")

	if err := os.WriteFile(scriptPath, []byte(content), 0o700); err != nil {
		return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("write detached script: %v", err)}
	}

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		_ = os.Remove(scriptPath)
		return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("create detached log: %v", err)}
	}

	var args []string
	switch shellName {
	case "cmd":
		args = []string{"/D", "/C", scriptPath}
	case "powershell", "pwsh":
		args = []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", scriptPath}
	default:
		args = []string{scriptPath}
	}

	cmd := exec.Command(shellBin, args...)
	configureDetachedProcAttr(cmd)

	if wd := strings.TrimSpace(req.WorkDir); wd != "" {
		absWD, err := filepath.Abs(wd)
		if err == nil {
			wd = absWD
		}
		if info, err := os.Stat(wd); err != nil || !info.IsDir() {
			_ = logFile.Close()
			_ = os.Remove(scriptPath)
			_ = os.Remove(logPath)
			return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("work_dir does not exist or is not a directory: %s", req.WorkDir)}
		}
		cmd.Dir = wd
	}

	env := os.Environ()
	for k, v := range req.Env {
		if strings.TrimSpace(k) != "" {
			env = append(env, k+"="+v)
		}
	}
	cmd.Env = env
	cmd.Stdin = nil
	cmd.Stdout = logFile
	cmd.Stderr = logFile

	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		_ = os.Remove(scriptPath)
		return ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("start detached %s: %v", shellBin, err)}
	}
	pid := cmd.Process.Pid
	_ = logFile.Close()

	// Reap child in background to avoid Unix zombie processes without blocking execution return.
	waitErrCh := make(chan error, 1)
	go func() {
		waitErrCh <- cmd.Wait()
	}()

	emitLog := func() {
		if onOutput == nil {
			return
		}
		if raw, err := os.ReadFile(logPath); err == nil && len(raw) > 0 {
			if len(raw) > 64*1024 {
				raw = raw[len(raw)-64*1024:]
			}
			onOutput("stdout", decodeOutput(raw))
		}
	}

	select {
	case waitErr := <-waitErrCh:
		emitLog()
		if waitErr != nil {
			var exitErr *exec.ExitError
			if errors.As(waitErr, &exitErr) {
				return ExecResult{Shell: shellName, ExitCode: exitErr.ExitCode()}
			}
			return ExecResult{Shell: shellName, ExitCode: -1, Error: waitErr.Error()}
		}
		if onOutput != nil {
			onOutput("system", fmt.Sprintf("[easy-devops] 后台脱离模式脚本已执行完成 | PID: %d | 日志: %s\n", pid, logPath))
		}
		return ExecResult{Shell: shellName, ExitCode: 0}
	case <-time.After(350 * time.Millisecond):
		emitLog()
		if onOutput != nil {
			onOutput("system", fmt.Sprintf("[easy-devops] 后台脱离模式已启动 | PID: %d | 本机后台日志: %s\n", pid, logPath))
		}
		return ExecResult{Shell: shellName, ExitCode: 0}
	}
}
