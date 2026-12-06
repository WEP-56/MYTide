package app

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"mygo-music/internal/androidnetwork"
)

func platformSystemProxy(r *http.Request) (*url.URL, error) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	return androidnetwork.Proxy(ctx, r.URL)
}
