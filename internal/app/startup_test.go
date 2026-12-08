package app

import (
	"errors"
	"testing"
)

func TestStartupFollowsSystemState(t *testing.T) {
	a := newTestApp()
	systemEnabled := false
	a.startup = startupControl{
		read:  func() bool { return systemEnabled },
		write: func(on bool) error { systemEnabled = on; return nil },
	}
	a.setStartup(true)
	if !systemEnabled || !a.startup.enabled {
		t.Fatal("startup did not enable")
	}
	// Disabling through Task Manager must not be overwritten by app settings.
	systemEnabled = false
	a.refreshStartup()
	if a.startup.enabled {
		t.Fatal("cached state ignored system disable")
	}
	a.setStartup(true)
	a.setStartup(false)
	if systemEnabled || a.startup.enabled {
		t.Fatal("startup did not disable")
	}
}

func TestStartupFailureRestoresActualState(t *testing.T) {
	for _, initial := range []bool{false, true} {
		a := newTestApp()
		a.startup = startupControl{
			enabled: initial,
			read:    func() bool { return initial },
			write:   func(bool) error { return errors.New("access denied") },
		}
		a.setStartup(!initial)
		if a.startup.enabled != initial || a.toast.Get() == "" {
			t.Fatal("failed write was shown as successful")
		}
	}
}
