// Package diagnostics keeps opt-in logs without writing plugin data to disk.
package diagnostics

import (
	"net/url"
	"regexp"
	"strings"
	"sync"
)

const (
	maxBytes     = 256 << 10
	maxLines     = 500
	maxLineBytes = 8 << 10
)

// Buffer is an io.Writer shared by the standard logger and the settings view.
// Its zero value is disabled. Disabling it also forgets the current session.
type Buffer struct {
	mu      sync.Mutex
	enabled bool
	lines   []string
	size    int
}

func (b *Buffer) SetEnabled(on bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.enabled = on
	if !on {
		b.clear()
	}
}

func (b *Buffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.clear()
}

func (b *Buffer) clear() { b.lines, b.size = nil, 0 }

// Write bounds each record before redacting it, and retains only recent lines.
// It never fails a producer merely because logging is disabled or full.
func (b *Buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.enabled {
		return len(p), nil
	}
	input := p
	if len(input) > maxBytes {
		input = input[:maxBytes]
	}
	for line := range strings.SplitSeq(string(input), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		if len(line) > maxLineBytes {
			line = strings.ToValidUTF8(line[:maxLineBytes], "") + "…"
		}
		line = redact(line) + "\n"
		for len(b.lines) > 0 && (len(b.lines) >= maxLines || b.size+len(line) > maxBytes) {
			b.size -= len(b.lines[0])
			b.lines[0] = ""
			b.lines = b.lines[1:]
		}
		b.lines = append(b.lines, line)
		b.size += len(line)
	}
	return len(p), nil
}

func (b *Buffer) Snapshot() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Join(b.lines, "")
}

var secretField = regexp.MustCompile(`(?i)(\b(?:authorization|proxy-authorization|cookie|set-cookie|password|passwd|secret|access_token|refresh_token|api_key|token)\b["']?\s*[:=]\s*).*`)
var webURL = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)

// Redaction covers common credential forms, not arbitrary plugin output.
func redact(s string) string {
	s = secretField.ReplaceAllString(s, "${1}[redacted]")
	return webURL.ReplaceAllStringFunc(s, func(raw string) string {
		u, err := url.Parse(raw)
		if err != nil {
			return "[redacted URL]"
		}
		u.User = nil
		if u.RawQuery != "" {
			u.RawQuery = "redacted"
		}
		u.Fragment = ""
		return u.String()
	})
}
