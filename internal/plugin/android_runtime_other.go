//go:build !android

package plugin

func platformAndroidRuntime() (string, int, error) { return "", 0, nil }
