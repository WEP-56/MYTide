//go:build windows

package app

import (
	"mygo-music/internal/music"
	"os"
	"strings"
	"testing"
)

func TestWebViewProxyArguments(t *testing.T) {
	prior := `--user-agent="MYTide Test" --proxy-server="http://old:9" --disable-features=Something --proxy-bypass-list="foo bar"`
	custom := pageProxyArgs(prior, "custom", "socks5h://127.0.0.1:1080")
	if !strings.Contains(custom, `--user-agent="MYTide Test"`) || !strings.Contains(custom, "--disable-features=Something") || !strings.Contains(custom, "--proxy-server=socks5://127.0.0.1:1080") || strings.Contains(custom, "old:9") || strings.Contains(custom, "foo bar") {
		t.Fatalf("bad browser arguments: %s", custom)
	}
	direct := pageProxyArgs(custom, "none", "")
	if strings.Contains(direct, "--proxy-server") || !strings.Contains(direct, "--no-proxy-server") {
		t.Fatal("direct mode retained override")
	}
	system := pageProxyArgs(direct, "system", "")
	if strings.Contains(system, "--no-proxy-server") || strings.Contains(system, "--proxy-server") {
		t.Fatal("system mode retained override")
	}
}

func TestProxyStartupConfiguresWebViewAndChildEnvironment(t *testing.T) {
	for _, key := range append(append([]string{}, proxyEnvNames...), "NO_PROXY", "no_proxy", webviewProxyEnv) {
		t.Setenv(key, "")
	}
	defer music.SetProxy(nil)
	s := settings{ProxyMode: "custom", ProxyURL: "127.0.0.1:7890"}
	if err := s.applyProxy(); err != nil {
		t.Fatal(err)
	}
	for _, key := range proxyEnvNames {
		if os.Getenv(key) != "http://127.0.0.1:7890" {
			t.Fatal("child process proxy missing", key)
		}
	}
	if !strings.Contains(os.Getenv(webviewProxyEnv), "--proxy-server=http://127.0.0.1:7890") {
		t.Fatal("sign-in window proxy missing")
	}
	if err := (settings{ProxyMode: "none"}).applyProxy(); err != nil {
		t.Fatal(err)
	}
	for _, key := range proxyEnvNames {
		if os.Getenv(key) != "" {
			t.Fatal("direct mode retained child proxy", key)
		}
	}
	if os.Getenv(webviewProxyEnv) != "--no-proxy-server" {
		t.Fatal("direct browser mode not applied")
	}
}

func TestSystemProxyPreservesPerSchemeEnvironment(t *testing.T) {
	for _, key := range append(append([]string{}, proxyEnvNames...), "NO_PROXY", "no_proxy", webviewProxyEnv) {
		t.Setenv(key, "")
	}
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:7890")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:7891")
	t.Setenv("NO_PROXY", "media.example")
	configurePageProxy("system", "")
	args := os.Getenv(webviewProxyEnv)
	if !strings.Contains(args, "http=http://127.0.0.1:7890;https=http://127.0.0.1:7891") || !strings.Contains(args, "media.example;*.media.example") {
		t.Fatal("lost environment proxy rules", args)
	}
}
