package davsync

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mygo-music/internal/music"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
)

var ErrConflict = errors.New("sync changed on another device; retry")

// StatusError is a response the server refused. RetryAfter is set when the
// server said how long to wait, as Nutstore does with 503 BlockedTemporarily;
// its request quota is shared with every other app on the account.
type StatusError struct {
	Method     string
	Step       string
	Code       int
	RetryAfter time.Duration
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("WebDAV %s %s: HTTP %d", e.Method, e.Step, e.Code)
}

// Throttled reports whether the server asked the client to slow down: 429, or
// 503 with a Retry-After, as plain 503 is more often a server that is down.
func (e *StatusError) Throttled() bool {
	return e.Code == http.StatusTooManyRequests || (e.Code == http.StatusServiceUnavailable && e.RetryAfter > 0)
}

// statusError builds the error for a refused response, reading Retry-After
// in either of its forms: seconds, or an HTTP date.
func statusError(r *http.Response, method, step string) *StatusError {
	e := &StatusError{Method: method, Step: step, Code: r.StatusCode}
	if h := r.Header.Get("Retry-After"); h != "" {
		if secs, err := strconv.Atoi(strings.TrimSpace(h)); err == nil && secs >= 0 {
			e.RetryAfter = time.Duration(secs) * time.Second
		} else if t, err := http.ParseTime(h); err == nil {
			if d := time.Until(t); d > 0 {
				e.RetryAfter = d
			}
		}
	}
	if e.RetryAfter > maxRetryAfter {
		e.RetryAfter = maxRetryAfter
	}
	return e
}

// maxRetryAfter bounds a single wait, so a server asking for an hour does not
// hold the sync goroutine that long; the next poll picks it up instead.
const maxRetryAfter = 2 * time.Minute

type Client struct {
	base               *url.URL
	username, password string
	http               *http.Client
}

// CleanAddress is what parseAddress accepts as an address: the endpoint with
// its surrounding whitespace, format characters and control characters
// removed, and a Markdown link or angle brackets unwrapped when they wrap
// exactly what they show. It is what a form should keep, so what the listener
// sees in the field is what will be parsed.
func CleanAddress(address string) string {
	trim := func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || r == '\u200b' || r == '\ufeff' }
	raw := strings.TrimFunc(address, trim)
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, ")") {
		if label, target, ok := strings.Cut(raw[1:len(raw)-1], "]("); ok && label == target {
			raw = target
		}
	} else if strings.HasPrefix(raw, "<") && strings.HasSuffix(raw, ">") {
		raw = raw[1 : len(raw)-1]
	}
	return raw
}

// parseAddress accepts a service endpoint as typed or copied from a chat.
//
// Leading and trailing control characters are dropped, not just whitespace:
// on Windows a paste shortcut that the text field did not consume can arrive
// as its key code (Ctrl+V is 0x16) in front of the address, which is
// invisible in the field and would otherwise fail parsing with a message the
// listener cannot act on.
func parseAddress(address string) (*url.URL, error) {
	raw := CleanAddress(address)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(raw, "\r\n\t") {
		return nil, errors.New("invalid WebDAV server address")
	}
	return u, nil
}

func NewClient(address, user, password string) (*Client, error) {
	u, err := parseAddress(address)
	if err != nil {
		return nil, err
	}
	// Append a slash to the encoded path, preserving escapes in the endpoint.
	if !strings.HasSuffix(u.EscapedPath(), "/") {
		raw := u.EscapedPath() + "/"
		u.Path += "/"
		u.RawPath = raw
	}
	client := music.Client(30 * time.Second)
	client.CheckRedirect = downloadRedirect
	return &Client{u, user, password, client}, nil
}

// SameAccountEndpoint controls whether a saved password may be reused after editing the form.
func SameAccountEndpoint(previous, updated string) bool {
	if previous == updated {
		return true
	}
	old, err := parseAddress(previous)
	if err != nil {
		return false
	}
	next, err := parseAddress(updated)
	return err == nil && old.Scheme == next.Scheme && strings.EqualFold(old.Host, next.Host)
}

func downloadRedirect(next *http.Request, via []*http.Request) error {
	prev := via[len(via)-1]
	if via[0].Method != "GET" || len(via) >= 8 || next.URL.User != nil || (next.URL.Scheme != "http" && next.URL.Scheme != "https") || (prev.URL.Scheme == "https" && next.URL.Scheme != "https") {
		return http.ErrUseLastResponse
	}
	// Signed download URLs may point to a storage service. Never send the DAV
	// password there, even on a subdomain or after returning to the DAV origin.
	if prev.Header.Get("Authorization") == "" || prev.URL.Scheme != next.URL.Scheme || !strings.EqualFold(prev.URL.Host, next.URL.Host) {
		next.Header.Del("Authorization")
	}
	next.Header.Del("Referer")
	return nil
}

func (c *Client) resource(name string) *url.URL {
	if name == "" {
		return c.base
	}
	return c.base.ResolveReference(&url.URL{Path: name})
}

func (c *Client) request(ctx context.Context, method, name string, data []byte, destination string) (*http.Response, error) {
	r, err := http.NewRequestWithContext(ctx, method, c.resource(name).String(), bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	r.SetBasicAuth(c.username, c.password)
	switch method {
	case "PROPFIND":
		r.Header.Set("Depth", "1")
		r.Header.Set("Content-Type", "application/xml; charset=utf-8")
	case "PUT":
		r.Header.Set("Content-Type", "application/octet-stream")
	case "MOVE":
		r.Header.Set("Destination", c.resource(destination).String())
		r.Header.Set("Overwrite", "F")
	}
	res, err := c.http.Do(r)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var dns *net.DNSError
		var cert *tls.CertificateVerificationError
		var timeout net.Error
		reason := "connection failed"
		switch {
		case errors.As(err, &dns):
			reason = "DNS lookup failed"
		case errors.As(err, &cert):
			reason = "TLS certificate verification failed"
		case errors.Is(err, syscall.ECONNREFUSED):
			reason = "connection refused"
		case errors.As(err, &timeout) && timeout.Timeout():
			reason = "connection timed out"
		}
		return nil, fmt.Errorf("WebDAV %s: %s", method, reason)
	}
	return res, nil
}
