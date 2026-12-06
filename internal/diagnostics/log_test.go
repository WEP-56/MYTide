package diagnostics

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

func TestLogOptInAndClear(t *testing.T) {
	var b Buffer
	b.Write([]byte("disabled record\n"))
	if b.Snapshot() != "" {
		t.Fatal("captured logs by default")
	}
	b.SetEnabled(true)
	b.Write([]byte("enabled record\n"))
	if b.Snapshot() != "enabled record\n" {
		t.Fatal("missing enabled record")
	}
	b.Clear()
	b.Write([]byte("after clear\n"))
	if b.Snapshot() != "after clear\n" {
		t.Fatal("clear disabled collection")
	}
	b.SetEnabled(false)
	b.Write([]byte("disabled again\n"))
	b.SetEnabled(true)
	if b.Snapshot() != "" {
		t.Fatal("disabled session survived")
	}
}

func TestLogRedactsCredentials(t *testing.T) {
	var b Buffer
	b.SetEnabled(true)
	for _, line := range []string{
		`plugin: Authorization: Bearer hidden-secret`,
		`plugin: {"password":"hidden-secret"}`,
		`request https://alice:hidden-secret@example.com/path?signature=hidden-secret#hidden-secret failed`,
		`Cookie: session=hidden-secret`,
		`access_token=hidden-secret`,
	} {
		b.Write([]byte(line + "\n"))
	}
	s := b.Snapshot()
	if strings.Contains(s, "hidden-secret") || strings.Contains(s, "alice") {
		t.Fatalf("credential leaked: %s", s)
	}
	if !strings.Contains(s, "example.com/path") {
		t.Fatal("lost useful host context")
	}
}

func TestLogBoundsConcurrentWriters(t *testing.T) {
	var b Buffer
	b.SetEnabled(true)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 200 {
				fmt.Fprintf(&b, "%d/%d %s\n", i, j, strings.Repeat("音", 4000))
				_ = b.Snapshot()
			}
		}()
	}
	wg.Wait()
	fmt.Fprintln(&b, "last record")
	s := b.Snapshot()
	if len(s) > maxBytes || strings.Count(s, "\n") > maxLines || !utf8.ValidString(s) {
		t.Fatal("unbounded or invalid log text")
	}
	if !strings.HasSuffix(s, "last record\n") {
		t.Fatal("lost newest record")
	}
}
