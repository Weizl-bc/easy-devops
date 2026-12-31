package runner

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRunLocalAndCRLFNormalization(t *testing.T) {
	var buf strings.Builder
	res := RunLocal(context.Background(), ExecRequest{
		Shell:  "sh",
		Script: "echo \"hello-$FOO\"\r\necho \"line2\"\r\n",
		Env:    map[string]string{"FOO": "world"},
	}, func(_, text string) {
		buf.WriteString(text)
	})
	if res.ExitCode != 0 || res.Error != "" {
		t.Fatalf("unexpected failure: %+v out=%q", res, buf.String())
	}
	out := buf.String()
	if !strings.Contains(out, "hello-world") || !strings.Contains(out, "line2") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestRunLocalTimeout(t *testing.T) {
	start := time.Now()
	res := RunLocal(context.Background(), ExecRequest{
		Shell:      "sh",
		Script:     "sleep 10",
		TimeoutSec: 1,
	}, nil)
	if !res.TimedOut {
		t.Fatalf("expected TimedOut=true, got %+v", res)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("timeout took too long: %s", time.Since(start))
	}
}

func TestRedactor(t *testing.T) {
	r := NewRedactor([]string{"secret123", "secret123456", "ab"})
	in := "token=secret123456 other=secret123 short=ab"
	out := r.Redact(in)
	if strings.Contains(out, "secret123") {
		t.Fatalf("secret leaked: %q", out)
	}
	if !strings.Contains(out, "short=ab") {
		t.Fatalf("short string should not be redacted: %q", out)
	}
	if out != "token=*** other=*** short=ab" {
		t.Fatalf("unexpected redacted output: %q", out)
	}
}

func TestRunLocalDetached(t *testing.T) {
	// 1. Long-running command returns immediately with PID and log path
	var buf strings.Builder
	start := time.Now()
	res := RunLocal(context.Background(), ExecRequest{
		Shell:    "sh",
		Script:   "echo detached-started; sleep 5",
		Detached: true,
	}, func(_, text string) {
		buf.WriteString(text)
	})
	elapsed := time.Since(start)
	if res.ExitCode != 0 || res.Error != "" {
		t.Fatalf("expected detached start success, got %+v out=%q", res, buf.String())
	}
	if elapsed > 1500*time.Millisecond {
		t.Fatalf("detached command blocked too long: %s", elapsed)
	}
	out := buf.String()
	if !strings.Contains(out, "PID:") || !strings.Contains(out, "detached-started") {
		t.Fatalf("unexpected detached output: %q", out)
	}
	// Clean up spawned sleep process group
	re := regexp.MustCompile(`PID:\s*(\d+)`)
	if m := re.FindStringSubmatch(out); len(m) == 2 {
		if pid, err := strconv.Atoi(m[1]); err == nil && pid > 0 {
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		}
	}

	// 2. Immediate failure within 350ms is captured with real exit code and output
	var failBuf strings.Builder
	failRes := RunLocal(context.Background(), ExecRequest{
		Shell:    "sh",
		Script:   "echo boom; exit 3",
		Detached: true,
	}, func(_, text string) {
		failBuf.WriteString(text)
	})
	if failRes.ExitCode != 3 {
		t.Fatalf("expected exit code 3, got %+v out=%q", failRes, failBuf.String())
	}
	if !strings.Contains(failBuf.String(), "boom") {
		t.Fatalf("expected failure log 'boom', got %q", failBuf.String())
	}
}
