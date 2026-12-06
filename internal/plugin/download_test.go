package plugin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDownloadRetriesFromOriginalURL(t *testing.T) {
	archive := goodArchive(t, "")
	var starts, bodies atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/release" {
			n := starts.Add(1)
			http.Redirect(w, r, fmt.Sprintf("/asset?signature=%d", n), http.StatusFound)
			return
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(archive)))
		if bodies.Add(1) == 1 {
			w.Write(archive[:len(archive)/2])
			return
		}
		if r.URL.Query().Get("signature") != "2" {
			t.Error("reused stale redirect instead of original URL")
		}
		w.Write(archive)
	}))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "archive.zip")
	if err := download(srv.URL+"/release", path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(archive) || starts.Load() != 2 || bodies.Load() != 2 {
		t.Fatalf("partial archive retained: bytes=%d starts=%d bodies=%d err=%v", len(data), starts.Load(), bodies.Load(), err)
	}
	if err := unzip(path, filepath.Join(t.TempDir(), "unpacked")); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadFailureIsBoundedAndCleansPartialFile(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusForbidden} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set("Content-Length", "100")
				w.WriteHeader(status)
				io.WriteString(w, "partial")
			}))
			defer srv.Close()
			path := filepath.Join(t.TempDir(), "archive.zip")
			err := download(srv.URL, path)
			want := int32(1)
			if status == http.StatusOK {
				want = 3
				if !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf("lost underlying error: %v", err)
				}
			}
			if err == nil || calls.Load() != want {
				t.Fatalf("calls=%d want=%d error=%v", calls.Load(), want, err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("left a partial archive")
			}
		})
	}
}

func TestDownloadCancellationStopsRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Length", "100")
		io.WriteString(w, "partial")
		w.(http.Flusher).Flush()
		cancel()
	}))
	defer srv.Close()
	err := downloadContext(ctx, srv.URL, filepath.Join(t.TempDir(), "archive.zip"))
	if err == nil || calls.Load() != 1 {
		t.Fatalf("canceled download retried: calls=%d error=%v", calls.Load(), err)
	}
}

func TestGitHubConnectionErrorHidesSignedURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, _, _ := w.(http.Hijacker).Hijack()
		conn.Close()
	}))
	defer srv.Close()
	_, err := githubSend(srv.URL+"/asset?sig=secret-signature", "")
	if err == nil || strings.Contains(err.Error(), "secret-signature") || !strings.Contains(err.Error(), "127.0.0.1") || !errors.Is(err, io.EOF) {
		t.Fatalf("unexpected error: %v", err)
	}
}
