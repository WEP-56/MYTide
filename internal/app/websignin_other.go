//go:build !android

package app

import "mygo-music/internal/plugin"

const usesNativeSignIn = false

func nativeWebSignIn(plugin.WebSignIn) (string, error) { panic("unreachable") }
func closeNativeSignIn(string)                         {}
