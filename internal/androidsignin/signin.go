//go:build android

// Package androidsignin bridges plugin web authentication to an isolated Android WebView.
package androidsignin

import (
	"context"
	"github.com/egoist/mygo"
	"time"
)

func Open(ctx context.Context, id, name, url, cookiesOf, userAgent string, until []string) (string, error) {
	var result struct {
		Cookie string `json:"cookie"`
	}
	err := mygo.Native("mytidesignin").Call(ctx, "open", map[string]any{"id": id, "name": name, "url": url, "cookiesOf": cookiesOf, "userAgent": userAgent, "until": until}, &result)
	return result.Cookie, err
}
func Close(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = mygo.Native("mytidesignin").Call(ctx, "close", map[string]string{"id": id}, nil)
}
