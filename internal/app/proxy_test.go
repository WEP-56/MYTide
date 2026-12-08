package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/music"
)

func TestParseProxy(t *testing.T) {
	for _, raw := range []string{"127.0.0.1:7890", "http://127.0.0.1:7890", "https://proxy.example:443", "socks5://[::1]:1080", "socks5h://proxy.example:1080"} {
		if _, err := parseProxy(raw); err != nil {
			t.Errorf("refused %q: %v", raw, err)
		}
	}
	for _, raw := range []string{"", "not a url", "ftp://proxy:21", "http://:8080", "http://host:", "http://host:99999", "http://host:0", "http://host/a", "http://host?token=x", "http://name:secret@host:7890", "http://host#secret", "http://host\n--flag"} {
		if u, err := parseProxy(raw); err == nil {
			t.Errorf("accepted invalid proxy %q: %v", raw, u)
		}
	}
}

func TestProxyRequestsAndLoopbackBypass(t *testing.T) {
	seen := make(chan string, 4)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { seen <- r.Host; w.WriteHeader(204) }))
	defer proxy.Close()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201) }))
	defer local.Close()
	choose, err := (settings{ProxyMode: "custom", ProxyURL: proxy.URL}).proxyFunc()
	if err != nil {
		t.Fatal(err)
	}
	music.SetProxy(choose)
	defer music.SetProxy(nil)
	for _, target := range []string{"http://audio.example/song", "https://cover.example/image"} {
		req, _ := http.NewRequest("GET", target, nil)
		u, err := choose(req)
		if err != nil || u.String() != proxy.URL {
			t.Fatal("proxy policy missed remote target", err)
		}
	}
	res, err := music.Client(0).Get("http://audio.example/song")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 204 || <-seen != "audio.example" {
		t.Fatal("shared client bypassed proxy")
	}
	res, err = music.Client(0).Get(local.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 201 {
		t.Fatal("local playback service went through proxy")
	}
	for _, host := range []string{"localhost", "source.localhost", "127.3.4.5", "[::1]"} {
		req, _ := http.NewRequest("GET", "http://"+host+"/", nil)
		if u, err := choose(req); u != nil || err != nil {
			t.Fatalf("loopback %s not bypassed", host)
		}
	}
}

func TestSystemProxyUsesFrameworkResolver(t *testing.T) {
	before := systemProxy
	defer func() { systemProxy = before }()
	sentinel, _ := url.Parse("http://system-proxy:8080")
	systemProxy = func(*http.Request) (*url.URL, error) { return sentinel, nil }
	choose, err := (settings{}).proxyFunc()
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", "https://example.com", nil)
	if got, _ := choose(req); got != sentinel {
		t.Fatal("system proxy did not use OS-aware resolver")
	}
	if direct, err := (settings{ProxyMode: "none"}).proxyFunc(); direct != nil || err != nil {
		t.Fatal("direct mode is not direct")
	}
}

func TestSaveProxyValidatesAndPersists(t *testing.T) {
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.proxyEdit = &proxyDraft{"custom", "http://user:secret@proxy:7890"}
	a.saveProxy()
	if a.settings.ProxyMode == "custom" {
		t.Fatal("invalid draft overwrote active settings")
	}
	a.proxyEdit.address = "127.0.0.1:7890"
	tt := ui.NewTester(func() {
		c := ui.Current()
		a.pal = paletteFor(c.Theme())
		a.settingsGroup(a.pal, settingsSection{id: "network", build: func(row settingsRow, _ settingsBlock) { a.proxySettings(row) }}, T("Network"), "")
	}, float32(720), float32(600))
	tt.Frame()
	if err := tt.Click(T("Save")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(a.settings.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved settings
	if json.Unmarshal(b, &saved) != nil || saved.ProxyURL != "http://127.0.0.1:7890" || saved.ProxyMode != "custom" {
		t.Fatal("normalized proxy not persisted")
	}
	before := a.settings.ProxyURL
	a.settings.path = t.TempDir() // a directory is not a writable settings file
	a.proxyEdit.address = "127.0.0.1:9999"
	a.saveProxy()
	if a.settings.ProxyURL != before {
		t.Fatal("failed save did not restore settings")
	}
}

func TestSystemAllProxyAndBypass(t *testing.T) {
	for _, key := range append(append([]string{}, proxyEnvNames...), "NO_PROXY", "no_proxy") {
		t.Setenv(key, "")
	}
	t.Setenv("ALL_PROXY", "socks5://127.0.0.1:1080")
	t.Setenv("NO_PROXY", "media.example")
	for target, proxied := range map[string]bool{"https://audio.example/song": true, "http://media.example/song": false, "http://127.0.0.1:9000/song": false} {
		req, _ := http.NewRequest("GET", target, nil)
		u, err := resolveSystemProxy(req)
		if err != nil || (u != nil) != proxied {
			t.Fatalf("%s: proxy=%v err=%v", target, u, err)
		}
	}
}
