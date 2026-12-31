package runner

import (
	"sort"
	"strings"
)

type Redactor struct {
	secrets []string
}

func NewRedactor(values []string) *Redactor {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		// Skip very short values to avoid corrupting normal output.
		if len(v) < 3 {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	// Replace longer secrets first so partial substrings don't leak tails.
	sort.Slice(out, func(i, j int) bool {
		return len(out[i]) > len(out[j])
	})
	return &Redactor{secrets: out}
}

func (r *Redactor) Redact(s string) string {
	if r == nil || len(r.secrets) == 0 || s == "" {
		return s
	}
	for _, sec := range r.secrets {
		if strings.Contains(s, sec) {
			s = strings.ReplaceAll(s, sec, "***")
		}
	}
	return s
}
