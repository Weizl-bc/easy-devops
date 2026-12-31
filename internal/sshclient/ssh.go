package sshclient

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Weizl-bc/easy-devops/internal/runner"
	"golang.org/x/crypto/ssh"
)

type Config struct {
	Host       string
	Port       int
	User       string
	AuthType   string // password | key
	Password   string
	PrivateKey string
	Passphrase string
}

func buildClientConfig(cfg Config, timeout time.Duration) (*ssh.ClientConfig, error) {
	if strings.TrimSpace(cfg.Host) == "" {
		return nil, fmt.Errorf("ssh host is required")
	}
	user := strings.TrimSpace(cfg.User)
	if user == "" {
		user = "root"
	}
	var auths []ssh.AuthMethod
	if cfg.AuthType == "key" || (cfg.PrivateKey != "" && cfg.Password == "") {
		var signer ssh.Signer
		var err error
		if strings.TrimSpace(cfg.Passphrase) != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(cfg.PrivateKey), []byte(cfg.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey([]byte(cfg.PrivateKey))
		}
		if err != nil {
			return nil, fmt.Errorf("parse ssh private key: %w", err)
		}
		auths = append(auths, ssh.PublicKeys(signer))
	} else {
		auths = append(auths, ssh.Password(cfg.Password))
	}
	return &ssh.ClientConfig{
		User:            user,
		Auth:            auths,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         timeout,
	}, nil
}

func dial(ctx context.Context, cfg Config) (*ssh.Client, error) {
	port := cfg.Port
	if port <= 0 {
		port = 22
	}
	cc, err := buildClientConfig(cfg, 10*time.Second)
	if err != nil {
		return nil, err
	}
	addr := net.JoinHostPort(strings.TrimSpace(cfg.Host), fmt.Sprintf("%d", port))
	d := net.Dialer{Timeout: 10 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", addr, err)
	}
	c, chans, reqs, err := ssh.NewClientConn(conn, addr, cc)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ssh handshake %s: %w", addr, err)
	}
	return ssh.NewClient(c, chans, reqs), nil
}

func TestConnection(parentCtx context.Context, cfg Config) (string, error) {
	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
	defer cancel()
	client, err := dial(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer client.Close()

	sess, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("open session: %w", err)
	}
	defer sess.Close()
	out, err := sess.CombinedOutput("uname -srm 2>/dev/null || echo ok")
	if err != nil {
		return "", fmt.Errorf("remote test failed: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func shellEscape(v string) string {
	return "'" + strings.ReplaceAll(v, "'", "'\"'\"'") + "'"
}

func isSafeEnvKey(k string) bool {
	if k == "" {
		return false
	}
	for i, r := range k {
		if i == 0 {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_') {
				return false
			}
		} else {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
				return false
			}
		}
	}
	return true
}

func RunSSH(parentCtx context.Context, cfg Config, req runner.ExecRequest, onOutput func(stream, text string)) runner.ExecResult {
	shellName := strings.TrimSpace(req.Shell)
	if shellName == "" || shellName == "default" {
		shellName = "sh"
	}
	timeout := time.Duration(req.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	client, err := dial(ctx, cfg)
	if err != nil {
		return runner.ExecResult{Shell: shellName, ExitCode: -1, Error: err.Error()}
	}
	defer client.Close()

	sess, err := client.NewSession()
	if err != nil {
		return runner.ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("open ssh session: %v", err)}
	}
	defer sess.Close()

	stdout, err := sess.StdoutPipe()
	if err != nil {
		return runner.ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("stdout pipe: %v", err)}
	}
	stderr, err := sess.StderrPipe()
	if err != nil {
		return runner.ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("stderr pipe: %v", err)}
	}

	var scriptBuf bytes.Buffer
	if req.Detached {
		bgID := fmt.Sprintf("%d", time.Now().UnixNano())
		bgScript := "/tmp/easy-devops-bg-" + bgID + ".sh"
		bgLog := "/tmp/easy-devops-bg-" + bgID + ".log"
		var inner bytes.Buffer
		for k, v := range req.Env {
			if isSafeEnvKey(k) {
				fmt.Fprintf(&inner, "export %s=%s\n", k, shellEscape(v))
			}
		}
		if wd := strings.TrimSpace(req.WorkDir); wd != "" {
			fmt.Fprintf(&inner, "cd %s || exit $?\n", shellEscape(wd))
		}
		body := runner.NormalizeScriptNewlines(req.Script, "sh")
		inner.WriteString(body)
		if !strings.HasSuffix(body, "\n") {
			inner.WriteByte('\n')
		}
		delim := "EASY_DEVOPS_EOF_" + bgID
		fmt.Fprintf(&scriptBuf, "cat > %s <<'%s'\n%s%s\n", bgScript, delim, inner.String(), delim)
		fmt.Fprintf(&scriptBuf, "chmod 700 %s\n", bgScript)
		fmt.Fprintf(&scriptBuf, "nohup %s %s > %s 2>&1 </dev/null &\n", shellName, bgScript, bgLog)
		fmt.Fprintf(&scriptBuf, "BG_PID=$!\nsleep 0.35\n")
		fmt.Fprintf(&scriptBuf, "echo \"[easy-devops] 后台脱离模式已启动 | 远程 PID: $BG_PID | 远程日志: %s\"\n", bgLog)
		fmt.Fprintf(&scriptBuf, "if [ -s %s ]; then head -c 16384 %s; fi\n", bgLog, bgLog)
	} else {
		for k, v := range req.Env {
			if isSafeEnvKey(k) {
				fmt.Fprintf(&scriptBuf, "export %s=%s\n", k, shellEscape(v))
			}
		}
		if wd := strings.TrimSpace(req.WorkDir); wd != "" {
			fmt.Fprintf(&scriptBuf, "cd %s || exit $?\n", shellEscape(wd))
		}
		body := runner.NormalizeScriptNewlines(req.Script, "sh")
		scriptBuf.WriteString(body)
		if !strings.HasSuffix(body, "\n") {
			scriptBuf.WriteByte('\n')
		}
	}

	sess.Stdin = &scriptBuf

	cmdLine := shellName + " -s"
	if err := sess.Start(cmdLine); err != nil {
		return runner.ExecResult{Shell: shellName, ExitCode: -1, Error: fmt.Sprintf("start remote %s: %v", cmdLine, err)}
	}

	doneCh := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = sess.Signal(ssh.SIGKILL)
			_ = sess.Close()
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
				emitLen := len(pending)
				if !utf8.Valid(pending) && emitLen > 0 {
					for back := 1; back <= 3 && back < emitLen; back++ {
						if utf8.Valid(pending[:emitLen-back]) {
							emitLen -= back
							break
						}
					}
				}
				if emitLen > 0 && onOutput != nil {
					text := string(pending[:emitLen])
					pending = append(pending[:0], pending[emitLen:]...)
					outMu.Lock()
					onOutput(streamName, text)
					outMu.Unlock()
				}
			}
			if rerr != nil {
				if len(pending) > 0 && onOutput != nil {
					outMu.Lock()
					onOutput(streamName, string(pending))
					outMu.Unlock()
				}
				return
			}
		}
	}

	wg.Add(2)
	go readStream("stdout", stdout)
	go readStream("stderr", stderr)
	wg.Wait()

	waitErr := sess.Wait()
	close(doneCh)

	res := runner.ExecResult{Shell: shellName}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		res.TimedOut = true
		res.ExitCode = -1
		res.Error = fmt.Sprintf("ssh execution timed out after %ds", int(timeout.Seconds()))
		return res
	}
	if errors.Is(parentCtx.Err(), context.Canceled) {
		res.Cancelled = true
		res.ExitCode = -1
		res.Error = "execution cancelled"
		return res
	}
	if waitErr != nil {
		var exitErr *ssh.ExitError
		if errors.As(waitErr, &exitErr) {
			res.ExitCode = exitErr.ExitStatus()
			return res
		}
		res.ExitCode = -1
		res.Error = waitErr.Error()
		return res
	}
	res.ExitCode = 0
	return res
}
