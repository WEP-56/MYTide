package davsync

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func fixture() Document {
	return Document{Version: 1, Entries: []Entry{{ID: "example", Repo: "owner/example", Version: "v1", Auth: &Auth{Generation: 1, Event: strings.Repeat("a", 32), Revision: 1, Schema: "v1", Values: map[string]json.RawMessage{"cookie": json.RawMessage(`"private-session"`)}}}}}
}

func TestEncryption(t *testing.T) {
	d := fixture()
	password := "independent passphrase"
	a, err := Seal(d, password)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Seal(d, password)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(a, b) || bytes.Contains(a, []byte("private-session")) || bytes.Contains(a, []byte("owner/example")) {
		t.Fatal("plaintext leaked or nonrandom encryption")
	}
	got, err := Open(a, password)
	if err != nil || Digest(got) != Digest(d) {
		t.Fatalf("roundtrip: %v", err)
	}
	if _, err := Open(a, "wrong passphrase"); err == nil {
		t.Fatal("wrong password accepted")
	}
	var e envelope
	json.Unmarshal(a, &e)
	e.Data[0] ^= 1
	damaged, _ := json.Marshal(e)
	if _, err := Open(damaged, password); err == nil {
		t.Fatal("tampering accepted")
	}
	e.Rounds = 1 << 30
	damaged, _ = json.Marshal(e)
	if _, err := Open(damaged, password); err == nil {
		t.Fatal("unbounded KDF accepted")
	}
	if _, err := Open(make([]byte, MaxSize+1), password); err == nil {
		t.Fatal("unbounded file accepted")
	}
}

func TestStatusErrorRetryAfter(t *testing.T) {
	for _, tc := range []struct {
		header string
		want   time.Duration
	}{
		{"120", 120 * time.Second},
		{" 30 ", 30 * time.Second},
		{"0", 0},
		{"-5", 0},
		{"garbage", 0},
		{http.TimeFormat, 0}, // an HTTP date in the past means no wait
		{time.Now().UTC().Add(90 * time.Second).Format(http.TimeFormat), 90 * time.Second},
		{"99999", maxRetryAfter}, // a server asking for hours is capped
	} {
		h := http.Header{}
		if tc.header != "" {
			h.Set("Retry-After", tc.header)
		}
		e := statusError(&http.Response{StatusCode: http.StatusServiceUnavailable, Header: h}, "PROPFIND", "list folder")
		if e.RetryAfter < tc.want-time.Second || e.RetryAfter > tc.want+time.Second {
			t.Errorf("Retry-After %q: got %v, want about %v", tc.header, e.RetryAfter, tc.want)
		}
	}
	e := statusError(&http.Response{StatusCode: 503, Header: http.Header{}}, "GET", "read file")
	if e.Throttled() {
		t.Error("a plain 503 is not throttling")
	}
	e = statusError(&http.Response{StatusCode: 429, Header: http.Header{}}, "GET", "read file")
	if !e.Throttled() {
		t.Error("429 is throttling without Retry-After")
	}
	if e.Error() != "WebDAV GET read file: HTTP 429" {
		t.Errorf("message: %s", e.Error())
	}
}

func TestMergeLogoutAndEmptyDevice(t *testing.T) {
	cloud := fixture()
	empty := Document{Version: 1, Entries: []Entry{{ID: "example", Repo: "owner/example", Version: "v1"}, {ID: "second", Repo: "owner/second", Version: "v2"}}}
	m, err := Merge(cloud, empty)
	if err != nil || len(m.Entries) != 2 || m.Entries[0].Auth == nil {
		t.Fatalf("empty device overwrote cloud: %+v %v", m, err)
	}
	logout := fixture()
	logout.Entries[0].Auth = &Auth{Generation: 2, Event: strings.Repeat("b", 32), SignedOut: true, Schema: "v1"}
	cloud.Entries[0].Auth.Revision = 999
	m, err = Merge(logout, cloud)
	if err != nil || !m.Entries[0].Auth.SignedOut {
		t.Fatal("stale refresh resurrected signed-out account")
	}
	login := fixture()
	login.Entries[0].Auth.Generation = 3
	m, err = Merge(logout, login)
	if err != nil || m.Entries[0].Auth.SignedOut {
		t.Fatal("deliberate newer login rejected")
	}
	login.Entries[0].Repo = "different/repo"
	if _, err := Merge(cloud, login); err == nil {
		t.Fatal("repository collision accepted")
	}
}
