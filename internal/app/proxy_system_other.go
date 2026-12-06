//go:build !android

package app

import (
	"net/http"
	"net/url"

	"github.com/egoist/mygo/netproxy"
)

func platformSystemProxy(r *http.Request) (*url.URL, error) { return netproxy.Proxy(r) }
