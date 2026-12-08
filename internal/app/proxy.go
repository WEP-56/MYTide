package app

import (
	"errors"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/net/http/httpproxy"
	"mygo-music/internal/music"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type proxyDraft struct{ mode, address string }

var systemProxy = resolveSystemProxy

func resolveSystemProxy(r *http.Request) (*url.URL, error) {
	if localProxyTarget(r.URL.Hostname()) {
		return nil, nil
	}
	config := httpproxy.FromEnvironment()
	all := os.Getenv("ALL_PROXY")
	if all == "" {
		all = os.Getenv("all_proxy")
	}
	if config.HTTPProxy != "" || config.HTTPSProxy != "" || all != "" {
		if config.HTTPProxy == "" {
			config.HTTPProxy = all
		}
		if config.HTTPSProxy == "" {
			config.HTTPSProxy = all
		}
		return config.ProxyFunc()(r.URL)
	}
	return platformSystemProxy(r)
}

var proxyEnvNames = []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy"}

func proxyMode(s settings) string {
	if s.ProxyMode == "custom" || s.ProxyMode == "none" {
		return s.ProxyMode
	}
	return "system"
}

// Credentials in --proxy-server are not supported by WebView2. Accept only
// addresses usable by both the app and its sign-in window.
func parseProxy(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "\r\n\t \x00") {
		return nil, errors.New("invalid proxy address")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("invalid proxy address")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	switch u.Scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return nil, errors.New("unsupported proxy scheme")
	}
	if u.Hostname() == "" || u.User != nil || u.Opaque != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("proxy must be a host and port without credentials or a path")
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return nil, errors.New("invalid proxy port")
		}
	} else if strings.HasSuffix(u.Host, ":") {
		return nil, errors.New("missing proxy port")
	}
	if strings.Contains(u.Hostname(), ":") && net.ParseIP(u.Hostname()) == nil {
		return nil, errors.New("invalid proxy host")
	}
	u.Path = ""
	return u, nil
}

func localProxyTarget(host string) bool {
	host = strings.ToLower(host)
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s settings) proxyFunc() (func(*http.Request) (*url.URL, error), error) {
	switch proxyMode(s) {
	case "none":
		return nil, nil
	case "custom":
		u, err := parseProxy(s.ProxyURL)
		if err != nil {
			return nil, err
		}
		return func(r *http.Request) (*url.URL, error) {
			if localProxyTarget(r.URL.Hostname()) {
				return nil, nil
			}
			return u, nil
		}, nil
	default:
		return systemProxy, nil
	}
}

// Applied only before workers/windows start. Settings edits require restart,
// since WebView2 and child processes retain their initial configuration.
func (s settings) applyProxy() error {
	choose, err := s.proxyFunc()
	if err != nil {
		music.SetProxy(func(*http.Request) (*url.URL, error) { return nil, errors.New("invalid saved proxy configuration") })
		return err
	}
	if proxyMode(s) != "system" {
		for _, key := range proxyEnvNames {
			if proxyMode(s) == "none" {
				os.Unsetenv(key)
			} else {
				u, _ := parseProxy(s.ProxyURL)
				os.Setenv(key, u.String())
			}
		}
		if proxyMode(s) == "custom" {
			for _, key := range []string{"NO_PROXY", "no_proxy"} {
				os.Setenv(key, "localhost,127.0.0.1,::1")
			}
		}
	}
	configurePageProxy(proxyMode(s), s.ProxyURL)
	music.SetProxy(choose)
	return nil
}

func (a *app) proxySettings(row settingsRow) {
	if a.proxyEdit == nil {
		a.proxyEdit = &proxyDraft{proxyMode(a.settings), a.settings.ProxyURL}
	}
	d := a.proxyEdit
	mode := ui.NewSignal(d.mode)
	desc := T("Applies to app requests, downloads and Windows sign-in pages after restarting MYTide.")
	policy := T("System mode follows the environment and system settings. Local playback services stay direct. Child programs may have their own proxy rules.")
	if mobileShell {
		desc = T("Applies to app requests and downloads after restarting MYTide. Web sign-in follows Android network settings.")
		policy = T("System mode follows Android proxy settings and VPN routing. Custom proxies must be reachable from this device.")
	}
	row(T("Proxy"), desc, func() {
		ids := []string{"system", "none", "custom"}
		at := 0
		for i, id := range ids {
			if d.mode == id {
				at = i
			}
		}
		choice("proxy-mode", T("Proxy"), []string{T("System Proxy"), T("No Proxy"), T("Custom Proxy")}, at, func(i int) {
			d.mode = ids[i]
			mode.Set(d.mode)
		})

	})
	ui.Show(func() bool { return mode.Get() == "custom" }, func() {
		row(T("Proxy Address"), T("HTTP, HTTPS or SOCKS5; for example 127.0.0.1:7890. Use a proxy without a username or password."), func() {
			boundText(&d.address).Placeholder("http://127.0.0.1:7890").Key("proxy-url").Style(sty.Width(220), sty.MaxWidth(sty.Percent(100))).Label(T("Proxy Address"))
		})
	})
	row(T("Save proxy settings"), policy, func() {
		ui.Button(T("Save")).Key("save-proxy").OnClick(func() {
			a.saveProxy()
		})
	})
}

func (a *app) saveProxy() {
	d := a.proxyEdit
	if d == nil {
		return
	}
	addr := strings.TrimSpace(d.address)
	if d.mode == "custom" {
		u, err := parseProxy(addr)
		if err != nil {
			a.toast.Set(T("Enter a valid proxy address without credentials"))
			return
		}
		addr = u.String()
	}
	before := a.settings
	a.settings.ProxyMode, a.settings.ProxyURL = d.mode, addr
	if err := a.settings.save(); err != nil {
		a.settings = before
		a.toast.Set(T("Couldn't save proxy settings"))
		return
	}
	d.address = addr
	bump(a.settingsRev)
	a.toast.Set(T("Proxy settings saved. Restart MYTide to apply."))
}
