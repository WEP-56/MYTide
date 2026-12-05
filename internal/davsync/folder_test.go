package davsync

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/net/webdav"
)

func TestDAVPublishConcurrentDevices(t *testing.T) {
	ctx := context.Background()
	fs := webdav.NewMemFS()
	dav := &webdav.Handler{Prefix: "/dav", FileSystem: fs, LockSystem: webdav.NewMemLS()}
	s := httptest.NewServer(dav)
	defer s.Close()
	c, _ := NewClient(s.URL+"/dav/我的 音乐", "u", "pw")
	set, err := c.ReadSnapshots(ctx, "pw")
	if err != nil || len(set.Files) != 0 {
		t.Fatalf("first sync: %v", err)
	}
	devices := []string{NewEvent(), NewEvent()}
	done := make(chan error, 2)
	for i, device := range devices {
		go func() {
			d := Document{Version: 1, Entries: []Entry{{ID: fmt.Sprintf("plugin-%d", i)}}}
			b, err := Seal(d, "pw")
			if err == nil {
				_, err = c.WriteSnapshot(ctx, device, b, set.Files)
			}
			done <- err
		}()
	}
	for range devices {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	set, err = c.ReadSnapshots(ctx, "pw")
	if err != nil || len(set.Files) != 2 || len(set.Document.Entries) != 2 {
		t.Fatalf("concurrent merge: %+v %v", set, err)
	}
	b, err := Seal(set.Document, "pw")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.WriteSnapshot(ctx, devices[0], b, set.Files); err != nil {
		t.Fatal(err)
	}
	next, err := c.ReadSnapshots(ctx, "pw")
	if err != nil || len(next.Files) != 2 || len(next.Document.Entries) != 2 {
		t.Fatalf("cleanup: %+v %v", next, err)
	}
}

func TestDAVDownloadsAndFailedPublication(t *testing.T) {
	for _, mode := range []string{"ok", "bad-readback", "move-denied", "listing-denied"} {
		t.Run(mode, func(t *testing.T) {
			var methods []string
			storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "" || r.Header.Get("Referer") != "" {
					t.Error("DAV credentials or referrer reached download server")
				}
				if mode != "bad-readback" {
					fmt.Fprint(w, "data")
				}
			}))
			defer storage.Close()
			dav := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				methods = append(methods, r.Method)
				if u, p, ok := r.BasicAuth(); !ok || u != "test" || p != "test" {
					t.Error("missing DAV credentials")
				}
				switch r.Method {
				case "PROPFIND":
					if mode == "listing-denied" {
						w.WriteHeader(403)
						return
					}
					w.WriteHeader(207)
					fmt.Fprint(w, `<multistatus xmlns="DAV:"><response><href>/dav/</href><propstat><prop><resourcetype><collection/></resourcetype></prop><status>HTTP/1.1 200 OK</status></propstat></response></multistatus>`)
				case "PUT":
					if !strings.HasSuffix(r.URL.Path, ".part") {
						t.Error("published before verification")
					}
					w.WriteHeader(201)
				case "GET":
					http.Redirect(w, r, storage.URL+"/download?token=fake", 302)
				case "MOVE":
					if mode == "move-denied" {
						w.WriteHeader(403)
						return
					}
					w.WriteHeader(201)
				case "DELETE":
					if !strings.HasSuffix(r.URL.Path, ".part") {
						t.Error("deleted a committed file")
					}
					w.WriteHeader(204)
				default:
					t.Errorf("unexpected method %s", r.Method)
					w.WriteHeader(405)
				}
			}))
			defer dav.Close()
			c, _ := NewClient(dav.URL+"/dav", "test", "test")
			ctx := context.Background()
			_, err := c.ReadSnapshots(ctx, "test")
			if err == nil {
				_, err = c.WriteSnapshot(ctx, NewEvent(), []byte("data"), nil)
			}
			want := map[string]string{"ok": "PROPFIND PUT GET MOVE", "bad-readback": "PROPFIND PUT GET DELETE", "move-denied": "PROPFIND PUT GET MOVE DELETE", "listing-denied": "PROPFIND"}[mode]
			if (err == nil) != (mode == "ok") || strings.Join(methods, " ") != want {
				t.Fatalf("%v, methods %v", err, methods)
			}
		})
	}
}

func TestDAVServerAddress(t *testing.T) {
	const endpoint = "http://192.0.2.10:35212/dav"
	for _, raw := range []string{endpoint, "<" + endpoint + ">", "[" + endpoint + "](" + endpoint + ")", "\ufeff" + endpoint + "\u200b", "\x16" + endpoint, endpoint + "\x03"} {
		u, err := parseAddress(raw)
		if err != nil || u.String() != endpoint {
			t.Errorf("did not accept %q", raw)
		}
	}
	for _, raw := range []string{"", "[" + endpoint + "](http://other.invalid/dav)", endpoint + "\ntest@example.invalid", "ftp://example.invalid", "http://user:pass@example.invalid/dav", "http://exa\x16mple.invalid/dav"} {
		if _, err := parseAddress(raw); err == nil {
			t.Error("accepted invalid or ambiguous address")
		}
	}
}
