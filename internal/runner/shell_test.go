package runner

import (
	"context"
	"strings"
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
