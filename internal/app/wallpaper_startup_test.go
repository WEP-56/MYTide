package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"mygo-music/internal/wallpaper"
)

func TestWallpaperStartupUsesOneRecoveryOwner(t *testing.T) {
	a := newTestApp()
	var recoverDone func(error)
	enabled, recovered, canceled := 0, 0, 0
	enable := func() { enabled++ }
	recover := func(complete func(error)) func() {
		recovered++
		recoverDone = complete
		return func() { canceled++ }
	}
	a.startWallpaperPreference(enable, recover)
	if enabled != 0 || recovered != 1 {
		t.Fatal("disabled cold start should only recover a prior crash")
	}
	a.settings.MusicWallpaper = true
	a.startWallpaperPreference(enable, recover)
	if enabled != 1 || recovered != 1 || canceled != 1 {
		t.Fatal("enabled startup did not defer recovery to its host")
	}
	recoverDone(errors.New("stale Explorer recovery"))
	if a.wallpaperNote != "" || !a.settings.MusicWallpaper {
		t.Fatal("late disabled recovery changed an enabled session")
	}
}

func TestWallpaperStartupTransientFailureKeepsOptIn(t *testing.T) {
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.rememberWallpaper(true)
	readSaved := func() settings {
		t.Helper()
		b, err := os.ReadFile(a.settings.path)
		if err != nil {
			t.Fatal(err)
		}
		var out settings
		if err = json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	a.wallpaperFailed(fmt.Errorf("pending shell: %w", errWallpaperTransient))
	if !readSaved().MusicWallpaper || !a.settings.MusicWallpaper || a.wallpaperNote == "" {
		t.Fatal("temporary Explorer loss persisted a false preference or hid its status")
	}
	a.wallpaperFailed(errors.New("outside wallpaper change"))
	if readSaved().MusicWallpaper || a.settings.MusicWallpaper {
		t.Fatal("external change could cause unsafe restart")
	}
}

func TestWallpaperExplicitDisableDoesNotReenableOnRestoreFailure(t *testing.T) {
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.rememberWallpaper(true)
	a.disableMusicWallpaper(func() error {
		if a.settings.MusicWallpaper {
			t.Error("expected saved opt-out before restoration")
		}
		return fmt.Errorf("still waiting to restore: %w", errWallpaperTransient)
	})
	data, err := os.ReadFile(a.settings.path)
	if err != nil {
		t.Fatal(err)
	}
	var s settings
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	if a.settings.MusicWallpaper || s.MusicWallpaper || a.wallpaperNote == "" || !a.wallpaperRecovery.pending {
		t.Fatal("explicit disable did not persist when Windows restore was pending")
	}
	a.startWallpaperPreference(func() { t.Fatal("restore retriggered ON") }, func(done func(error)) func() {
		done(nil)
		return func() {}
	})
	if a.wallpaperRecovery.pending || a.wallpaperNote != "" || a.settings.MusicWallpaper {
		t.Fatal("successful recovery did not clear its warning or kept wallpaper active")
	}
}

func TestWallpaperAuthoritativeOverrideDuringTransientShutdown(t *testing.T) {
	a := newTestApp()
	a.rememberWallpaper(true)
	a.finishWallpaperFailure(errWallpaperTransient, fmt.Errorf("old primary: %w", wallpaper.ErrPrimaryChanged))
	if !a.settings.MusicWallpaper || !a.wallpaperRecovery.pending {
		t.Fatal("monitor transition wrongly interpreted as opt-out")
	}
	a.finishWallpaperFailure(errWallpaperTransient, fmt.Errorf("external setting: %w", wallpaper.ErrChanged))
	if a.settings.MusicWallpaper || a.wallpaperRecovery.pending {
		t.Fatal("authoritative outside change did not override transient restart")
	}
}
