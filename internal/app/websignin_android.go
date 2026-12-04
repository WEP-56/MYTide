package app

import (
	"context"
	"errors"
	"mygo-music/internal/androidsignin"
	"mygo-music/internal/plugin"
	"time"
)

const usesNativeSignIn = true

func nativeWebSignIn(o plugin.WebSignIn) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), signInPageFor+10*time.Second)
	defer cancel()
	cookie, err := androidsignin.Open(ctx, o.Plugin, o.Name, o.URL, o.CookiesOf, o.UserAgent, o.Until)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			androidsignin.Close(o.Plugin)
		}
		return "", errors.New(T("Couldn't open or finish the sign-in page. Please try again."))
	}
	return cookie, nil
}
func closeNativeSignIn(id string) { go androidsignin.Close(id) }
