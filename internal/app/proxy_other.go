//go:build !windows

package app

// macOS sign-in still follows its system proxy; native mobile sign-in is unchanged.
func configurePageProxy(string, string) {}
