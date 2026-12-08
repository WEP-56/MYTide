package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mygo-music/internal/i18n"
	"mygo-music/internal/music"
)

func queueStateView(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	a := newTestApp()
	a.settings.LowOverhead = true
	a.mobile.greeted = true
	a.pl.Cue([]music.Track{song("1", "First"), song("2", "Second"), song("3", "Third")})
	a.pl.SetOrigin("Original source")
	a.queueOpen.Set(true)
	width := float32(1200)
	if mobileShell {
		width = 393
		a.mobileOpen("queue")
	}
	tt := ui.NewTester(a.view, width, 800)
	t.Cleanup(tt.Close)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	settled(tt)
	return a, tt
}

func assertQueueRows(t *testing.T, tt *ui.Tester, first, second string) {
	t.Helper()
	a, okA := tt.AccessByRole(ui.RoleButton, first)
	b, okB := tt.AccessByRole(ui.RoleButton, second)
	if !okA || !okB || a.Offscreen || b.Offscreen || a.Bounds.Y >= b.Bounds.Y {
		t.Fatalf("queue did not show %q before %q: first=%+v second=%+v", first, second, a, b)
	}
}

func TestQueueUpdatesAfterPlayNext(t *testing.T) {
	a, tt := queueStateView(t)
	assertQueueRows(t, tt, "Second", "Third")
	if a.pl.PlayNext(a.pl.Queue()[2]) != 1 {
		t.Fatal("third track was not scheduled next")
	}
	settled(tt)
	assertQueueRows(t, tt, "Third", "Second")
	if a.pl.Current().ID != "1" {
		t.Fatal("moving an upcoming track changed the current track")
	}
}

func TestQueueUpdatesAfterInPlaceRestore(t *testing.T) {
	a, tt := queueStateView(t)
	assertQueueRows(t, tt, "Second", "Third")
	session, ok := a.pl.Session()
	if !ok {
		t.Fatal("queued tracks did not produce a session")
	}
	// Session exposes the existing slices. Restore accepts this same storage,
	// so only the order's contents change, not its length or backing address.
	session.Order[1], session.Order[2] = session.Order[2], session.Order[1]
	a.pl.Restore(session)
	settled(tt)
	assertQueueRows(t, tt, "Third", "Second")
	if a.pl.Current().ID != "1" {
		t.Fatal("restoring the reordered queue changed the current track")
	}
}

func TestQueueOriginUpdates(t *testing.T) {
	a, tt := queueStateView(t)
	label := func(origin string) string {
		if mobileShell {
			return origin
		}
		return Tf("%s · From “%s”", i18n.Songs(3), origin)
	}
	if !tt.HasText(label("Original source")) {
		t.Fatal("initial queue source is missing")
	}
	a.pl.SetOrigin("Updated source")
	settled(tt)
	if !tt.HasText(label("Updated source")) || tt.HasText(label("Original source")) {
		t.Fatal("queue did not refresh its source label")
	}
	a.pl.SetOrigin("")
	settled(tt)
	if tt.HasText(label("Updated source")) {
		t.Fatal("cleared source remained in the queue header")
	}
	if !mobileShell {
		// Desktop displays the radio name in place of the queue's origin.
		// Attaching a feed must refresh it even when no tracks were added.
		name := radioName("fake", &music.Station{ID: "radio", Name: "Radio source"})
		a.pl.AttachRadio(name, nil)
		settled(tt)
		if !tt.HasText(label("Radio source")) {
			t.Fatal("queue did not refresh its radio source label")
		}
	}
}

func TestQueueRevisionIgnoresUnrelatedPlaybackChanges(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "First"), song("2", "Second")})
	a.pl.SetOrigin("Source")
	rev := a.ps.queueRev.Peek()
	a.pl.Hold(time.Second)
	a.pl.Hold(2 * time.Second)
	a.pl.CycleRepeat()
	a.pl.SetOrigin("Source")
	if a.ps.queueRev.Peek() != rev {
		t.Fatal("position, repeat or unchanged source invalidated the queue")
	}
}
