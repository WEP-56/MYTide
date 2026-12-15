package wallpaper

import (
	"errors"
	"testing"
)

func TestMonitorRectError(t *testing.T) {
	for _, tc := range []struct {
		name string
		hr   uintptr
		want error
	}{
		{"active", 0, nil},
		{"detached", 1, ErrDetached},
		{"disabled-panel", 0x80004005, ErrDetached},
		{"active-or-unknown", 0x80004005, ErrNotReady},
		{"shell-restarting", 0x800706ba, ErrNotReady},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := monitorRectError(tc.hr, tc.name, func(id string) bool {
				if tc.hr != 0x80004005 {
					t.Fatal("unexpected display enumeration")
				}
				return id == "disabled-panel"
			})
			if !errors.Is(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
	if err := checkResult(0x80004005); err == nil || errors.Is(err, ErrDetached) || errors.Is(err, ErrNotReady) {
		t.Fatal("unrelated COM failures must remain errors")
	}
}
