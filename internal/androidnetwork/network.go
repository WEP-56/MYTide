//go:build android

// Package androidnetwork reads Android's per-URL proxy selection for Go clients.
package androidnetwork

import (
	"context"
	"net"
	"net/url"
	"strconv"

	"github.com/egoist/mygo"
)

func Proxy(ctx context.Context, target *url.URL) (*url.URL, error) {
	var result struct {
		Scheme string `json:"scheme"`
		Host   string `json:"host"`
		Port   int    `json:"port"`
	}
	// Proxy selection only needs the origin, without signed queries or credentials.
	origin := (&url.URL{Scheme: target.Scheme, Host: target.Host, Path: "/"}).String()
	if err := mygo.Native("mytidenetwork").Call(ctx, "proxy", map[string]string{"url": origin}, &result); err != nil {
		return nil, err
	}
	if result.Host == "" {
		return nil, nil
	}
	return &url.URL{Scheme: result.Scheme, Host: net.JoinHostPort(result.Host, strconv.Itoa(result.Port))}, nil
}
