//go:build windows

package app

import (
	"net"
	"os"
	"regexp"
	"strings"
)

const webviewProxyEnv = "WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS"

// Preserve unrelated flags and their quoted values from the launch environment.
var pageProxyFlags = regexp.MustCompile(`(?:^|\s)--(?:proxy-server|proxy-bypass-list|proxy-pac-url)=(?:"[^"]*"|'[^']*'|\S+)|(?:^|\s)--(?:no-proxy-server|proxy-auto-detect)\b`)

func pageProxyArgs(previous, mode, raw string) string {
	args := strings.TrimSpace(pageProxyFlags.ReplaceAllString(previous, ""))
	flag := ""
	switch mode {
	case "none":
		flag = "--no-proxy-server"
	case "custom":
		if u, err := parseProxy(raw); err == nil {
			if u.Scheme == "socks5h" {
				u.Scheme = "socks5"
			}
			flag = "--proxy-server=" + u.String()
		}
	}
	return strings.TrimSpace(args + " " + flag)
}
func configurePageProxy(mode, raw string) {
	previous := os.Getenv(webviewProxyEnv)
	if mode == "system" {
		// Preserve per-scheme environment choices rather than sending HTTP
		// through an unrelated HTTPS proxy. With no override, use Windows.
		lookup := func(keys ...string) string {
			for _, k := range keys {
				if v := os.Getenv(k); v != "" {
					return v
				}
			}
			return ""
		}
		var rules []string
		for _, scheme := range []string{"http", "https"} {
			v := lookup(strings.ToUpper(scheme)+"_PROXY", scheme+"_proxy", "ALL_PROXY", "all_proxy")
			if u, err := parseProxy(v); err == nil {
				if u.Scheme == "socks5h" {
					u.Scheme = "socks5"
				}
				rules = append(rules, scheme+"="+u.String())
			}
		}
		if len(rules) > 0 {
			args := pageProxyArgs(previous, "system", "") + " --proxy-server=" + strings.Join(rules, ";")
			if bypass := lookup("NO_PROXY", "no_proxy"); bypass != "" {
				var hosts []string
				for _, host := range strings.Split(bypass, ",") {
					if host = strings.TrimSpace(host); host != "" && !strings.ContainsAny(host, " \t\r\n\"'") {
						hosts = append(hosts, host)
						if !strings.ContainsAny(host, "*:[]/") && net.ParseIP(host) == nil {
							hosts = append(hosts, "*."+strings.TrimPrefix(host, "."))
						}
					}
				}
				if len(hosts) > 0 {
					args += " --proxy-bypass-list=" + strings.Join(hosts, ";")
				}
			}
			os.Setenv(webviewProxyEnv, strings.TrimSpace(args))
			return
		}
	}
	os.Setenv(webviewProxyEnv, pageProxyArgs(previous, mode, raw))
}
