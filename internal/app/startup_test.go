package app

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo"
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

func TestLoginTrayRetriesWithoutOpeningWindow(t *testing.T) {
	a := newTestApp()
	var pending []func()
	var delays []time.Duration
	cancels, attempts, foregroundFallbacks := 0, 0, 0
	scheduler := func(delay time.Duration, fn func()) func() {
		pending = append(pending, fn)
		delays = append(delays, delay)
		return func() { cancels++ }
	}
	a.waitForStartupTray(func() bool { attempts++; return attempts == 2 }, func() { foregroundFallbacks++ }, scheduler)
	if attempts != 0 || len(pending) != 1 || foregroundFallbacks != 0 {
		t.Fatal("login showed a window before Explorer had time to start")
	}
	pending[0]()
	pending[1]()
	if attempts != 2 || foregroundFallbacks != 0 || a.startup.cancelTray != nil || len(pending) != 2 {
		t.Fatalf("tray retry did not settle: %d attempts, %d fallbacks", attempts, foregroundFallbacks)
	}
	a.waitForStartupTray(func() bool { t.Error("used stale timer"); return false }, func() { t.Error("reopened after quit") }, scheduler)
	a.quitting = true
	a.cancelStartupTray()
	pending[len(pending)-1]() // delayed event already posted to MyGo at cancel
	if cancels != 1 {
		t.Fatalf("pending login timer was not canceled: %d", cancels)
	}
}

func TestMissingLoginTrayFallsBackOnceAfterBoundedWait(t *testing.T) {
	a := newTestApp()
	var pending []func()
	attempts, inactive := 0, 0
	a.waitForStartupTray(func() bool { attempts++; return false }, func() { inactive++ }, func(_ time.Duration, f func()) func() {
		pending = append(pending, f)
		return func() {}
	})
	for i := 0; i < len(pending); i++ {
		if i >= len(startupTrayDelays) {
			t.Fatal("unbounded login retry")
		}
		pending[i]()
	}
	if attempts != len(startupTrayDelays) || inactive != 1 || a.startup.cancelTray != nil {
		t.Fatalf("expected one inactive fallback: attempts=%d, fallback=%d", attempts, inactive)
	}
}

func TestStartupExternalToggleNotifiesVisibleSettings(t *testing.T) {
	a := newTestApp()
	isOn := false
	a.startup.read = func() bool { return isOn }
	oldRev := a.settingsRev.Peek()
	a.refreshStartup()
	if oldRev != a.settingsRev.Peek() {
		t.Fatal("unchanged settings caused refresh")
	}
	isOn = true
	a.refreshStartup()
	if !a.startup.enabled || oldRev == a.settingsRev.Peek() {
		t.Fatal("startup row did not receive changed Windows registration")
	}
}

func TestLoginTrayObjectWaitsForExplorerButAcceptsClosedOverflow(t *testing.T) {
	a := newTestApp()
	var queued []func()
	var taskbarReady bool
	nudges, fallbacks := 0, 0
	a.waitForStartupTray(func() bool {
		// The tray object already exists. Its Bounds is empty even when
		// Explorer is healthy, because the overflow flyout is closed.
		return confirmStartupTray(func() bool { return taskbarReady }, func() mygo.Rectangle {
			nudges++
			return mygo.Rectangle{}
		})
	}, func() { fallbacks++ }, func(_ time.Duration, f func()) func() {
		queued = append(queued, f)
		return func() {}
	})
	queued[0]()
	if len(queued) != 2 || nudges != 0 || fallbacks != 0 {
		t.Fatal("tray object was treated as ready before Explorer or polled too early")
	}
	taskbarReady = true
	queued[1]()
	if len(queued) != 2 || nudges != 1 || fallbacks != 0 {
		t.Fatal("closed overflow incorrectly reopened the main window")
	}
}
