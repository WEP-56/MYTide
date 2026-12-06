package music

import (
	"net/http"
	"net/url"
	"sync/atomic"
	"time"
)

// Adapted from issue #158. Retain Go's transport defaults and share proxy policy
// across clients, without mutating a transport while workers use it.
type proxyPolicy struct {
	choose func(*http.Request) (*url.URL, error)
}

var currentProxy atomic.Pointer[proxyPolicy]
var appTransport = func() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = func(r *http.Request) (*url.URL, error) {
		if p := currentProxy.Load(); p != nil {
			if p.choose == nil {
				return nil, nil
			}
			return p.choose(r)
		}
		return http.ProxyFromEnvironment(r)
	}
	return t
}()

func Client(timeout time.Duration) *http.Client {
	return &http.Client{Transport: appTransport, Timeout: timeout}
}
func SetProxy(choose func(*http.Request) (*url.URL, error)) {
	currentProxy.Store(&proxyPolicy{choose})
	appTransport.CloseIdleConnections()
}
