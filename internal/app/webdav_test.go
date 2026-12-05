package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/davsync"
	"mygo-music/internal/i18n"
	"mygo-music/internal/music"
	"mygo-music/internal/plugin"
)

const syncTestCode = `let cached=host.storage.get("cookie");export function account(){return cached?{id:cached,name:cached}:null;}export function signOut(){host.storage.remove("cookie");}`

func syncTestPlugin(t *testing.T, id, cookie string) *plugin.Plugin {
	t.Helper()
	dir := t.TempDir()
	data := t.TempDir()
	manifest := fmt.Sprintf(`{"id":%q,"authSync":{"repo":"owner/sync-test","schema":"v1","keys":["cookie"]}}`, id)
	os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(manifest), 0600)
	os.WriteFile(filepath.Join(dir, "index.js"), []byte(syncTestCode), 0600)
	os.WriteFile(filepath.Join(dir, ".origin.json"), []byte(`{"repo":"owner/sync-test","version":"v1"}`), 0600)
	os.MkdirAll(filepath.Join(data, id), 0700)
	storage := map[string]string{"lastPlayed": "private listening history"}
	if cookie != "" {
		storage["cookie"] = cookie
	}
	b, _ := json.Marshal(storage)
	os.WriteFile(filepath.Join(data, id, "storage.json"), b, 0600)
	p, err := plugin.Load(dir, data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

func syncTestServer(t *testing.T) (webDAVConfig, *map[string][]byte, *int) {
	t.Helper()
	files := map[string][]byte{}
	versions := map[string]int{}
	writes := 0
	var mu sync.Mutex
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		path := r.URL.Path
		tag := fmt.Sprintf(`"%d"`, versions[path])
		_, exists := files[path]
		switch r.Method {
		case "PROPFIND":
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(207)
			fmt.Fprint(w, `<d:multistatus xmlns:d="DAV:">`)
			for path := range files {
				fmt.Fprintf(w, `<d:response><d:href>%s</d:href></d:response>`, path)
			}
			fmt.Fprint(w, `</d:multistatus>`)
		case "MKCOL":
			w.WriteHeader(403)
		case "GET":
			if !exists {
				w.WriteHeader(404)
				return
			}
			w.Header().Set("ETag", tag)
			w.Write(files[path])
		case "PUT":
			files[path], _ = io.ReadAll(r.Body)
			versions[path]++
			if strings.Contains(path, "mytide-sync-v1") {
				writes++
			}
			w.WriteHeader(201)
		case "MOVE":
			dest, err := url.Parse(r.Header.Get("Destination"))
			if err != nil || !exists || files[dest.Path] != nil || r.Header.Get("Overwrite") != "F" {
				w.WriteHeader(412)
				return
			}
			files[dest.Path] = files[path]
			delete(files, path)
			w.WriteHeader(201)
		case "DELETE":
			delete(files, path)
			w.WriteHeader(204)
		}
	}))
	t.Cleanup(s.Close)
	get := davSecretGet
	davSecretGet = func(string) ([]byte, error) {
		return json.Marshal(webDAVCredentials{Password: "test"})
	}
	t.Cleanup(func() { davSecretGet = get })
	return webDAVConfig{URL: s.URL + "/sync", Username: "test", Secret: "test-only", Device: davsync.NewEvent()}, &files, &writes
}

func runSyncTest(t *testing.T, a *app, c webDAVConfig) ([]string, error) {
	t.Helper()
	posts := posts(a)
	type result struct {
		issues []string
		err    error
	}
	done := make(chan result, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	go func() { issues, err := a.syncWebDAV(ctx, c, a.plugins); done <- result{issues, err} }()
	for {
		select {
		case fn := <-posts:
			fn()
		case r := <-done:
			return r.issues, r.err
		case <-ctx.Done():
			t.Fatal("sync timed out")
			return nil, ctx.Err()
		}
	}
}

// TestWebDAVStatusErrorSurfacesRetryAfter covers a server that answers 503
// with Retry-After, as Nutstore does when the account's request quota is
// spent. syncWebDAV must surface it as a StatusError with the wait attached,
// and must not retry on its own: runWebDAV decides whether to wait.
func TestWebDAVStatusErrorSurfacesRetryAfter(t *testing.T) {
	var listings atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PROPFIND" && listings.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(207)
		fmt.Fprint(w, `<multistatus xmlns="DAV:"><response><href>/dav/</href><propstat><prop><resourcetype><collection/></resourcetype></prop><status>HTTP/1.1 200 OK</status></propstat></response></multistatus>`)
	}))
	defer s.Close()
	get := davSecretGet
	davSecretGet = func(string) ([]byte, error) { return json.Marshal(webDAVCredentials{Password: "test"}) }
	t.Cleanup(func() { davSecretGet = get })
	a := newTestApp()
	c := webDAVConfig{URL: s.URL + "/dav", Username: "test", Secret: "test-only", Device: davsync.NewEvent()}
	posts := posts(a)
	start := time.Now()
	done := make(chan error, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	go func() { _, err := a.syncWebDAV(ctx, c, nil); done <- err }()
	var err error
	for err == nil {
		select {
		case fn := <-posts:
			fn()
		case err = <-done:
		case <-ctx.Done():
			t.Fatal("timed out")
		}
	}
	var refused *davsync.StatusError
	if !errors.As(err, &refused) || !refused.Throttled() || refused.RetryAfter != time.Second {
		t.Fatalf("throttling not surfaced: %v", err)
	}
	if listings.Load() != 1 {
		t.Fatal("syncWebDAV itself must not retry; runWebDAV does")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("test took too long")
	}
}

// TestWebDAVClipboardKeyCode covers a Windows paste whose Ctrl+V reached the
// field as its key code (0x16) in front of the address: invisible in the
// form, and the cause of "invalid WebDAV server address" on the first build.
func TestWebDAVClipboardKeyCode(t *testing.T) {
	c, files, _ := syncTestServer(t)
	tempPath := filepath.Join(t.TempDir(), "webdav.json")
	oldPath := davConfigPath
	defer func() { davConfigPath = oldPath }()
	davConfigPath = func() string { return tempPath }
	a := newTestApp()
	ch := posts(a)
	a.dav.loaded = true
	a.dav.draft = webDAVConfig{URL: "\x16" + c.URL + "\x03", Username: "test"}
	a.dav.password = "test"
	a.saveWebDAV()
	runPost(t, ch)
	runPost(t, ch)
	stored, err := os.ReadFile(tempPath)
	if err != nil || strings.Contains(string(stored), "\x16") || !strings.Contains(string(stored), `"url":"`+c.URL) {
		t.Fatalf("address kept the key code: %q %v", stored, err)
	}
	deadline := time.After(8 * time.Second)
	for a.dav.busy || a.dav.saving {
		select {
		case fn := <-ch:
			fn()
		case <-deadline:
			t.Fatal("sync timed out")
		}
	}
	if len(*files) != 1 || a.dav.last.IsZero() {
		t.Fatalf("pasted address did not sync: %s", a.dav.status)
	}
	// An address an older build already saved with the code is repaired on load.
	_ = os.Remove(tempPath)
	broken, _ := json.Marshal(webDAVConfig{URL: "\x16" + c.URL, Username: "test", Enabled: true, Secret: "test-only", Device: davsync.NewEvent()})
	os.WriteFile(tempPath, broken, 0600)
	b := newTestApp()
	b.dav.config = webDAVConfig{URL: "\x16" + c.URL}
	b.initWebDAV()
	for !b.dav.loaded {
		select {
		case fn := <-posts(b):
			fn()
		case <-time.After(5 * time.Second):
			t.Fatal("init timed out")
		}
	}
	repaired, err := os.ReadFile(tempPath)
	if err != nil || strings.Contains(string(repaired), "\x16") || !strings.Contains(string(repaired), `"url":"`+c.URL) {
		t.Fatalf("saved address not repaired: %q %v", repaired, err)
	}
}

func TestWebDAVTwoDevicesAndWrongPassword(t *testing.T) {
	c, files, writes := syncTestServer(t)
	p := syncTestPlugin(t, "sync-two", "signed-in")
	q := syncTestPlugin(t, "sync-two", "")
	a, b := newTestApp(), newTestApp()
	a.plugins = []*plugin.Plugin{p}
	b.plugins = []*plugin.Plugin{q}
	a.allLibs = append(a.allLibs, newLibrary(p))
	b.allLibs = append(b.allLibs, newLibrary(q))
	for _, app := range []*app{a, b} {
		if issues, err := runSyncTest(t, app, c); err != nil || len(issues) > 0 {
			t.Fatalf("sync: %v %v", issues, err)
		}
	}
	acc, err := q.Account()
	if err != nil || acc == nil || acc.ID != "signed-in" {
		t.Fatal("empty device did not restore sign-in", err)
	}
	for _, data := range *files {
		if strings.Contains(string(data), "signed-in") || strings.Contains(string(data), "listening history") {
			t.Fatal("plaintext or unrelated data uploaded")
		}
	}
	if err := q.SignOut(); err != nil {
		t.Fatal(err)
	}
	if issues, err := runSyncTest(t, b, c); err != nil || len(issues) > 0 {
		t.Fatalf("logout sync: %v %v", issues, err)
	}
	if issues, err := runSyncTest(t, a, c); err != nil || len(issues) > 0 {
		t.Fatalf("logout restore: %v %v", issues, err)
	}
	acc, err = p.Account()
	if err != nil || acc != nil {
		t.Fatal("old device resurrected account")
	}
	before := *writes
	davSecretGet = func(string) ([]byte, error) {
		return json.Marshal(webDAVCredentials{Password: "wrong password"})
	}
	if _, err := runSyncTest(t, a, c); err == nil {
		t.Fatal("wrong password accepted")
	}
	if *writes != before {
		t.Fatal("wrong password overwrote cloud")
	}
}

func TestWebDAVInstallsMissingWithoutNavigation(t *testing.T) {
	c, files, _ := syncTestServer(t)
	id := "sync-missing-plugin"
	defer os.RemoveAll(filepath.Join(pluginsDir(), id))
	defer os.RemoveAll(userDataDir("plugin-data/" + id))
	source := syncTestPlugin(t, id, "remote-login")
	auth, err := source.ExportAuth()
	if err != nil {
		t.Fatal(err)
	}
	d := davsync.Document{Version: 1, Entries: []davsync.Entry{{ID: id, Repo: "owner/sync-test", Version: "v1", Auth: auth}}}
	sealed, _ := davsync.Seal(d, "test")
	(*files)["/sync/mytide-sync-v1.json"] = sealed
	fetch := syncFetchVersion
	defer func() { syncFetchVersion = fetch }()
	syncFetchVersion = func(ctx context.Context, repo, version, dir string) (*plugin.Pending, error) {
		p, err := plugin.Open(source.Dir(), dir)
		if err == nil {
			p.Repo = repo
			p.Version = version
		}
		return p, err
	}
	a := newTestApp()
	a.allLibs = append([]*library(nil), a.libs...)
	a.route = route{page: pageCloudSync, src: a.library.id}
	a.pl.Cue([]music.Track{song("1", "Keep playing")})
	routeBefore := a.route
	libBefore := a.library
	if issues, err := runSyncTest(t, a, c); err != nil || len(issues) > 0 {
		t.Fatalf("install: %v %v", issues, err)
	}
	if a.route != routeBefore || a.library != libBefore || a.installer.marked != "" {
		t.Fatal("silent install changed navigation")
	}
	if len(a.plugins) != 1 {
		t.Fatal("missing plugin not registered")
	}
	defer a.plugins[0].Close()
	acc, err := a.plugins[0].Account()
	if err != nil || acc == nil || acc.ID != "remote-login" {
		t.Fatal("missing plugin did not receive auth", err)
	}
}

func TestWebDAVInstallFailureKeepsCloud(t *testing.T) {
	c, files, writes := syncTestServer(t)
	d := davsync.Document{Version: 1, Entries: []davsync.Entry{{ID: "missing", Repo: "owner/sync-test", Version: "v1"}}}
	sealed, _ := davsync.Seal(d, "test")
	(*files)["/sync/mytide-sync-v1.json"] = sealed
	fetch := syncFetchVersion
	defer func() { syncFetchVersion = fetch }()
	syncFetchVersion = func(context.Context, string, string, string) (*plugin.Pending, error) {
		return nil, errors.New("offline")
	}
	a := newTestApp()
	issues, err := runSyncTest(t, a, c)
	if err != nil || len(issues) != 1 || len(a.plugins) != 0 || *writes != 0 {
		t.Fatalf("failed install damaged state: %v %v", issues, err)
	}
}

func TestCloudSyncPage(t *testing.T) {
	i18n.SetLanguage(i18n.Chinese)
	defer i18n.SetLanguage(i18n.English)
	a := newTestApp()
	a.dav.loaded = true
	a.open(route{page: pageCloudSync})
	w, h := 1000, 760
	if mobileShell {
		w, h = 390, 844
	}
	tt := ui.NewTester(a.view, w, h)
	settled(tt)
	if !tt.HasText(T("WebDAV server address")) || !tt.HasText(T("WebDAV username")) || !tt.HasText(T("WebDAV password")) {
		t.Fatal("cloud sync fields missing")
	}
	if _, ok := tt.Find("dav-passphrase"); ok {
		t.Fatal("redundant passphrase field remains")
	}
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	name := "cloud-sync-desktop.png"
	if mobileShell {
		name = "cloud-sync-mobile.png"
	}
	saveFrame(t, dir, name, tt.Image())
}

func TestWebDAVSaveAndUploadWhileAutoSyncOff(t *testing.T) {
	c, files, _ := syncTestServer(t)
	a := newTestApp()
	ch := posts(a)
	path := filepath.Join(t.TempDir(), "webdav.json")
	originalPath, get, set, del := davConfigPath, davSecretGet, davSecretSet, davSecretDelete
	defer func() { davConfigPath, davSecretGet, davSecretSet, davSecretDelete = originalPath, get, set, del }()
	davConfigPath = func() string { return path }
	secrets := map[string][]byte{}
	davSecretSet = func(k string, v []byte) error { secrets[k] = v; return nil }
	davSecretGet = func(k string) ([]byte, error) { return secrets[k], nil }
	davSecretDelete = func(k string) error { delete(secrets, k); return nil }
	a.dav.loaded = true
	a.dav.draft = webDAVConfig{URL: c.URL, Username: c.Username}
	a.dav.password = "save-test-password"
	a.installer.busy = true
	a.saveWebDAV()
	runPost(t, ch)
	saved, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(saved), "save-test-password") || a.dav.config.Secret == "" || len(*files) != 0 {
		t.Fatalf("configuration save: %v", err)
	}
	a.installer.busy = false
	timeout := time.After(8 * time.Second)
	for a.dav.last.IsZero() {
		select {
		case fn := <-ch:
			fn()
		case <-timeout:
			t.Fatalf("manual upload lost after save: %s", a.dav.status)
		}
	}
	if len(*files) != 1 {
		t.Fatal("expected one committed snapshot")
	}
	for _, b := range *files {
		if _, err := davsync.Open(b, "save-test-password"); err != nil {
			t.Fatal(err)
		}
	}
	a.dav.draft.URL = "http://another.invalid/dav"
	a.saveWebDAV()
	if a.dav.saving || a.dav.config.URL != c.URL {
		t.Fatal("saved password reused across endpoints")
	}
}

func TestWebDAVFormClipboard(t *testing.T) {
	c, files, _ := syncTestServer(t)
	endpoint := c.URL[:strings.LastIndex(c.URL, "/")] + "/dav"
	tempPath := filepath.Join(t.TempDir(), "webdav.json")
	oldPath, oldSet, oldGet := davConfigPath, davSecretSet, davSecretGet
	defer func() { davConfigPath, davSecretSet, davSecretGet = oldPath, oldSet, oldGet }()
	davConfigPath = func() string { return tempPath }
	var savedSecret []byte
	davSecretSet = func(k string, v []byte) error { savedSecret = v; return nil }
	davSecretGet = func(k string) ([]byte, error) { return savedSecret, nil }
	a := newTestApp()
	ch := posts(a)
	a.dav.loaded = true
	a.open(route{page: pageCloudSync})
	w, h := 1000, 760
	if mobileShell {
		w, h = 390, 844
	}
	tt := ui.NewTester(a.view, w, h)
	settled(tt)
	for _, field := range []struct {
		label, value string
		bound        *string
	}{{"WebDAV server address", "[" + endpoint + "](" + endpoint + ")", &a.dav.draft.URL}, {"WebDAV username", "test@example.invalid", &a.dav.draft.Username}, {"WebDAV password", "dummy-credential", &a.dav.password}} {
		box, ok := tt.Find(T(field.label))
		if !ok {
			t.Fatal("no label", field.label)
		}
		tt.ClickAt(box.X+10, box.Y+box.H+24)
		tt.Frame()
		tt.SetClipboard(field.value)
		tt.Key(ui.Cmd, ui.KeyV)
		settled(tt)
		if *field.bound != field.value {
			t.Fatalf("%s did not receive pasted text; got %q (label box %+v)", field.label, *field.bound, box)
		}
	}

	if err := tt.Click(T("Save and sync")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.dav.saving {
		t.Fatalf("save did not start: %s", a.dav.status)
	}
	deadline := time.After(5 * time.Second)
	for a.dav.saving || a.dav.busy {
		select {
		case fn := <-ch:
			fn()
		case <-deadline:
			t.Fatal("save/sync timed out")
		}
	}
	if a.dav.config.URL != a.dav.draft.URL || len(*files) != 1 || a.dav.last.IsZero() {
		t.Fatalf("pasted fields did not sync: %s", a.dav.status)
	}
	// A nonempty address is persisted even when the transport cannot use it.
	a.dav.draft.URL = "%"
	a.dav.password = "dummy-credential"
	a.saveWebDAV()
	if !a.dav.saving {
		t.Fatal("address was rejected by the form")
	}
	runPost(t, ch)
	runPost(t, ch)
	var stored webDAVConfig
	data, err := os.ReadFile(tempPath)
	if err != nil || json.Unmarshal(data, &stored) != nil || stored.URL != "%" || a.dav.busy || !strings.Contains(a.dav.status, "WebDAV") || !strings.Contains(a.dav.status, "invalid WebDAV server address") {
		t.Fatalf("expected persisted settings followed by sync error, got %q", a.dav.status)
	}

}
