package app

import (
	"errors"
	"image"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
	"mygo-music/internal/wallpaper"
)

// All host mutations run on MyGo's UI/STA thread. Each enable gets its
// own run: callbacks from old renders or timers can never take over again.
type desktopWallpaperHost struct {
	run     *wallpaperRun
	sources wallpaperTargets
	shapes  [2]wallpaperShape
	reduced bool
}

type wallpaperRun struct {
	panel            *mygo.Window
	hwnd             uintptr
	release, unwatch func()
	dir              string
	lease            *wallpaper.Lease
	renderer         *wallpaperRenderer
	onLost           func(error)
	timer            *time.Timer
	timerID          uint64
	retry            wallpaperRetry
	checkAt          time.Time
	screen           wallpaperScreen
	clip             [2]wallpaperRegion
}

func wallpaperDir() (string, error) {
	// A monitor path and the images are machine-local; never roam or sync this state.
	dir, err := os.UserCacheDir() // %LocalAppData% on Windows
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "MYTide", "DesktopWallpaper"), nil
}

type wallpaperNotice struct {
	cause   error
	message string
}

func (e wallpaperNotice) Error() string { return e.message }
func (e wallpaperNotice) Unwrap() error { return e.cause }

func wallpaperMessage(err error) error {
	if err == nil {
		return nil
	}
	log.Printf("MYTide wallpaper: %v", err)
	switch {
	case errors.Is(err, wallpaper.ErrChanged):
		return wallpaperNotice{err, T("Windows wallpaper changed. MYTide has yielded control.")}
	case wallpaperRetryable(err):
		return desktopUnavailable()
	case errors.Is(err, wallpaper.ErrUnsupported):
		return wallpaperNotice{err, T("Wallpaper needs a static Windows picture in Fill, Fit or Stretch mode.")}
	case errors.Is(err, wallpaper.ErrRestore):
		return wallpaperNotice{err, T("Could not restore the Windows wallpaper. MYTide will retry at next launch.")}
	default:
		return wallpaperNotice{err, T("Could not start the Windows wallpaper.")}
	}
}

func recoverDesktopWallpaper() error {
	dir, err := wallpaperDir()
	if err != nil {
		return wallpaperMessage(wallpaper.ErrRestore)
	}
	return wallpaperMessage(wallpaper.Recover(dir, wallpaper.Windows{}))
}

func recoverDesktopWallpaperOnReady(done func(error)) func() {
	var timer *time.Timer
	stopped := false
	retry := wallpaperRetry{}
	var run func()
	run = func() {
		if stopped {
			return
		}
		err := recoverDesktopWallpaper()
		if !errors.Is(err, errWallpaperTransient) {
			done(err)
			return
		}
		delay, ok := retry.next(time.Now())
		if !ok {
			done(err)
			return
		}
		timer = time.AfterFunc(delay, func() { mygo.RunOnMain(run) })
	}
	timer = time.AfterFunc(80*time.Millisecond, func() { mygo.RunOnMain(run) })
	return func() {
		stopped = true
		timer.Stop()
	}
}

func (h *desktopWallpaperHost) Start(panel *mygo.Window, onLost func(error)) error {
	if h.run != nil {
		return nil
	}
	if panel == nil || panel.NativeHandle() == 0 || onLost == nil {
		return desktopUnavailable()
	}
	dir, err := wallpaperDir()
	if err != nil {
		return wallpaperMessage(err)
	}
	r := &wallpaperRun{panel: panel, hwnd: panel.NativeHandle(), onLost: onLost, dir: dir}
	h.run = r
	// Use the same nonactivating native styles as the music island, but
	// never parent or write to Explorer and never set this panel topmost.
	r.release = configureIslandWindow(r.hwnd)
	panel.SetAlwaysOnTop(false)
	exIndex := int32(-20)
	ex, _, _ := islandGetWindowLong.Call(r.hwnd, uintptr(exIndex))
	islandSetWindowLong.Call(r.hwnd, uintptr(exIndex), (ex|0x80)&^0x40000)
	var animations int32
	ok, _, _ := wallpaperSystemParameters.Call(0x1042, 0, uintptr(unsafe.Pointer(&animations)), 0)
	h.reduced = ok != 0 && animations == 0
	r.unwatch = mygo.Screen.OnDisplaysChanged(func() {
		if h.run != r {
			return
		}
		r.checkAt = time.Time{}
		r.stopRenderer()
		r.panel.Hide()
		h.schedule(r, 150*time.Millisecond)
	})
	// Manual launches and login launches use the same asynchronous path.
	// App.WhenReady doesn't promise Explorer, DWM or monitors are ready.
	h.schedule(r, 80*time.Millisecond)
	return nil
}

func (h *desktopWallpaperHost) Stop() error {
	r := h.run
	if r == nil {
		return nil
	}
	h.run = nil
	h.sources = wallpaperTargets{}
	if r.timer != nil {
		r.timer.Stop()
	}
	r.stopRenderer()
	r.unwatch()
	r.panel.Hide()
	r.release()
	return recoverDesktopWallpaper()
}

func (h *desktopWallpaperHost) ReducedMotion() bool { return h.reduced }

func (h *desktopWallpaperHost) SetSources(s wallpaperTargets) {
	if h.sources == s {
		return
	}
	h.sources = s
	if h.run != nil {
		h.run.render(s)
	}
}

func (r *wallpaperRun) stopRenderer() {
	if r.renderer != nil {
		r.renderer.Close()
		r.renderer = nil
	}
}

func (r *wallpaperRun) render(s wallpaperTargets) {
	if r.renderer != nil {
		b := r.screen.monitor
		r.renderer.Update(s.current, s.next, int(b.Right-b.Left), int(b.Bottom-b.Top))
	}
}

func (h *desktopWallpaperHost) schedule(r *wallpaperRun, d time.Duration) {
	if r.timer != nil {
		r.timer.Stop()
	}
	r.timerID++
	id := r.timerID
	r.timer = time.AfterFunc(d, func() {
		mygo.RunOnMain(func() {
			if h.run == r && r.timerID == id {
				h.refresh(r)
			}
		})
	})
}

func (h *desktopWallpaperHost) deferReady(r *wallpaperRun, err error) {
	r.stopRenderer()
	r.panel.Hide()
	delay, ok := r.retry.next(time.Now())
	if !ok {
		log.Printf("MYTide desktop readiness: %v", err)
		r.onLost(desktopUnavailable())
	} else {
		h.schedule(r, delay)
	}
}

// Retire the active receipt before asking for another primary monitor. Begin
// can park a verified unplugged old display, but won't bypass failed restore
// for a connected one, or adopt an unsafe new picture.
func (h *desktopWallpaperHost) refresh(r *wallpaperRun) {
	if r.hwnd == 0 || r.panel.IsDestroyed() {
		r.onLost(desktopUnavailable())
		return
	}
	shell := desktopIconHost()
	screen, ok := primaryWallpaperScreen()
	if shell == 0 || !ok {
		h.deferReady(r, wallpaper.ErrNotReady)
		return
	}
	now := time.Now()
	screenChanged := screen != r.screen
	if r.lease != nil && (screenChanged || !now.Before(r.checkAt)) {
		if err := r.lease.Check(wallpaper.Windows{}); err != nil {
			if errors.Is(err, wallpaper.ErrPrimaryChanged) {
				r.stopRenderer()
				r.panel.Hide()
				r.lease = nil
			} else {
				h.handleHostError(r, err)
				return
			}
		}
	}
	if screenChanged {
		r.stopRenderer()
		r.panel.Hide()
	}
	if !h.anchor(r, screen) || !pinToDesktop(r.hwnd, shell) {
		h.deferReady(r, wallpaper.ErrNotReady)
		return
	}
	if r.lease == nil {
		lease, err := wallpaper.Begin(r.dir, wallpaper.Windows{})
		if err != nil {
			h.handleHostError(r, err)
			return
		}
		r.lease = lease
	}
	// Display topology can change while COM binds or finishes the recovery.
	// Keep the already validated lease, but don't show on an obsolete screen.
	if current, ok := primaryWallpaperScreen(); !ok || current != screen {
		h.deferReady(r, wallpaper.ErrNotReady)
		return
	}
	if !r.panel.IsVisible() {
		r.panel.ShowInactive()
		if !pinToDesktop(r.hwnd, shell) {
			h.deferReady(r, wallpaper.ErrNotReady)
			return
		}
	}
	if r.renderer == nil {
		h.startRenderer(r)
	}
	if screenChanged || !now.Before(r.checkAt) {
		// Reconnection even when the returning panel is not primary. Do not
		// touch the active monitor's receipt from the parked recovery path.
		_ = wallpaper.RecoverParked(r.dir, wallpaper.Windows{})
		r.checkAt = now.Add(5 * time.Second)
	}
	r.retry = wallpaperRetry{}
	h.schedule(r, time.Second) // Win+D also reorders the shell without display events.
}

func (h *desktopWallpaperHost) handleHostError(r *wallpaperRun, err error) {
	if errors.Is(err, wallpaper.ErrPrimaryChanged) {
		// The primary switched after staging but before the compare/commit.
		// A fresh pass resolves the intended device; never retarget the frame.
		r.lease = nil
	}
	if wallpaperRetryable(err) {
		h.deferReady(r, err)
		return
	}
	r.onLost(wallpaperMessage(err))
}

func (h *desktopWallpaperHost) startRenderer(r *wallpaperRun) {
	lease := r.lease
	renderer := newWallpaperRenderer(lease.StageContext,
		func(staged string, _ *image.RGBA, stageErr error, current func() bool) {
			mygo.RunOnMain(func() {
				if h.run != r || r.lease != lease || !current() {
					return
				}
				err := stageErr
				if err == nil {
					err = lease.Apply(wallpaper.Windows{}, staged)
				}
				if err != nil {
					// COM may have put the new image up before losing the
					// shell; reconcile the in-flight receipt before retry.
					if wallpaperRetryable(err) {
						r.lease = nil
					}
					h.handleHostError(r, err)
				}
			})
		})
	r.renderer = renderer
	r.render(h.sources)
}

type wallpaperScreen struct {
	handle        uintptr
	monitor, work windows.Rect
}

func primaryWallpaperScreen() (wallpaperScreen, bool) {
	handle, _, _ := wallpaperMonitorFromPoint.Call(0, 1) // POINT{0,0}, MONITOR_DEFAULTTOPRIMARY
	if handle == 0 {
		return wallpaperScreen{}, false
	}
	info := struct {
		Size          uint32
		Monitor, Work windows.Rect
		Flags         uint32
	}{}
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, _ := islandGetMonitorInfo.Call(handle, uintptr(unsafe.Pointer(&info)))
	return wallpaperScreen{handle, info.Monitor, info.Work}, ok != 0 && info.Flags&1 != 0 &&
		info.Work.Right > info.Work.Left && info.Work.Bottom > info.Work.Top
}

func (h *desktopWallpaperHost) anchor(r *wallpaperRun, screen wallpaperScreen) bool {
	// Stay in physical screen coordinates. MyGo transforms SetBounds from
	// dipSpace according to rectangle overlap, which can resolve to the
	// wrong monitor during a mixed-DPI topology change.
	getBounds := func() windows.Rect {
		var native windows.Rect
		islandGetWindowRect.Call(r.hwnd, uintptr(unsafe.Pointer(&native)))
		return native
	}
	original := getBounds()
	scale := islandWindowScale(r.hwnd)
	// The old HWND may have high DPI and the new screen a much smaller
	// physical work area. Start with the *target* DPI hint, not old DPI.
	if r.screen.handle != screen.handle {
		for _, d := range mygo.Screen.Displays() {
			if d.ID == int64(screen.handle) && d.ScaleFactor > 0 {
				scale = d.ScaleFactor
				break
			}
		}
	}
	for i := 0; i < 2; i++ {
		w, ht := int32(math.Round(wallpaperWidth*scale)), int32(math.Round(wallpaperHeight*scale))
		x, y, ok := wallpaperAnchor(screen.work.Left, screen.work.Top, screen.work.Right, screen.work.Bottom, w, ht)
		if !ok {
			return false
		}
		want := windows.Rect{Left: x, Top: y, Right: x + w, Bottom: y + ht}
		if r.screen != screen || original != want {
			if ok, _, _ := wallpaperPosition.Call(r.hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), 0x214); ok == 0 {
				return false
			} // NOACTIVATE | NOZORDER | NOOWNERZORDER
		}
		actualScale := islandWindowScale(r.hwnd)
		// WM_DPICHANGED can resize/move the first round; anchor using the
		// new HWND's measured scale once, then verify before showing.
		original = getBounds()
		if original == want && actualScale == scale {
			target, _, _ := islandMonitorFromWindow.Call(r.hwnd, 0)
			if target != screen.handle {
				return false
			}
			r.screen = screen
			if h.clip(r) {
				return true
			}
			return false
		}
		scale = actualScale
	}
	return false
}

var (
	wallpaperSystemParameters = islandUser32.NewProc("SystemParametersInfoW")
	wallpaperMonitorFromPoint = islandUser32.NewProc("MonitorFromPoint")
	wallpaperFind             = islandUser32.NewProc("FindWindowExW")
	wallpaperGetPID           = islandUser32.NewProc("GetWindowThreadProcessId")
	wallpaperNeighbor         = islandUser32.NewProc("GetWindow")
	wallpaperIsWindow         = islandUser32.NewProc("IsWindow")
	wallpaperVisible          = islandUser32.NewProc("IsWindowVisible")
	wallpaperPosition         = islandUser32.NewProc("SetWindowPos")
	wallpaperRound            = islandGDI.NewProc("CreateRoundRectRgn")
	wallpaperCombine          = islandGDI.NewProc("CombineRgn")
	desktopDefView, _         = windows.UTF16PtrFromString("SHELLDLL_DefView")
	desktopWorker, _          = windows.UTF16PtrFromString("WorkerW")
)

func desktopIconHost() uintptr {
	// On newer Win11 DefView lives under the shell window; on older
	// desktops it can be inside a sibling WorkerW owned by the same shell.
	shell, _, _ := islandGetShellWindow.Call()
	if shell == 0 {
		return 0
	}
	var pid uint32
	wallpaperGetPID.Call(shell, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return 0
	}
	for owner, i := shell, 0; owner != 0 && i < 64; i++ {
		var other uint32
		wallpaperGetPID.Call(owner, uintptr(unsafe.Pointer(&other)))
		if other == pid {
			view, _, _ := wallpaperFind.Call(owner, 0, uintptr(unsafe.Pointer(desktopDefView)), 0)
			visible, _, _ := wallpaperVisible.Call(owner)
			if view != 0 && visible != 0 {
				return owner
			}
		}
		if i == 0 {
			owner = 0
		}
		owner, _, _ = wallpaperFind.Call(0, owner, uintptr(unsafe.Pointer(desktopWorker)), 0)
	}
	return 0
}

func pinToDesktop(hwnd, shell uintptr) bool {
	if valid, _, _ := wallpaperIsWindow.Call(shell); valid == 0 {
		return false
	}
	// Immediately above the icon host means below ordinary applications.
	// Do not use a topmost predecessor: SetWindowPos could promote the panel.
	above, _, _ := wallpaperNeighbor.Call(shell, 3) // GW_HWNDPREV
	if above == hwnd {
		return true
	}
	if above != 0 {
		index := int32(-20)
		ex, _, _ := islandGetWindowLong.Call(above, uintptr(index))
		if ex&8 != 0 {
			above = 0
		} // HWND_TOP of the non-topmost band only
	}
	ok, _, _ := wallpaperPosition.Call(hwnd, above, 0, 0, 0, 0, 0x213) // NOMOVE | NOSIZE | NOACTIVATE | NOOWNERZORDER
	if ok == 0 {
		return false
	}
	// Explorer could have restarted during the call. Do not leave a stale
	// or unrelated HWND as the reason the player appears over other apps.
	next, _, _ := wallpaperNeighbor.Call(shell, 3)
	return next == hwnd
}

type wallpaperShape struct{ x, y, w, h, radius float32 }
type wallpaperRegion struct{ left, top, right, bottom, diameter int }

func (s wallpaperShape) pixels(scale float64) wallpaperRegion {
	if s.w <= 0 || s.h <= 0 {
		return wallpaperRegion{}
	}
	px := func(x float32) int { return int(math.Round(float64(x) * scale)) }
	return wallpaperRegion{px(s.x), px(s.y), px(s.x + s.w), px(s.y + s.h), px(min(2*s.radius, s.w, s.h))}
}

func (h *desktopWallpaperHost) SetQueueBounds(x, y, w, height, radius float32) {
	h.shapes[1] = wallpaperShape{x, y, w, height, radius}
}

func (h *desktopWallpaperHost) SetBounds(x, y, w, height, radius float32) {
	h.shapes[0] = wallpaperShape{x, y, w, height, radius}
	if r := h.run; r != nil && r.screen.handle != 0 && !h.clip(r) {
		r.panel.Hide()
		h.schedule(r, 150*time.Millisecond)
	}
}

func (h *desktopWallpaperHost) clip(r *wallpaperRun) bool {
	scale := islandWindowScale(r.hwnd)
	next := [2]wallpaperRegion{h.shapes[0].pixels(scale), h.shapes[1].pixels(scale)}
	if next[0].right <= next[0].left || next[0].bottom <= next[0].top {
		return false
	}
	if r.clip == next {
		return true
	}
	region := func(v wallpaperRegion) uintptr {
		hrgn, _, _ := wallpaperRound.Call(uintptr(v.left), uintptr(v.top), uintptr(v.right+1), uintptr(v.bottom+1), uintptr(v.diameter), uintptr(v.diameter))
		return hrgn
	}
	main := region(next[0])
	if main == 0 {
		return false
	}
	if q := next[1]; q.right > q.left && q.bottom > q.top {
		side := region(q)
		if side == 0 {
			islandDeleteObject.Call(main)
			return false
		}
		ok, _, _ := wallpaperCombine.Call(main, main, side, 2) // RGN_OR: the gap between cards is not hit-testable.
		islandDeleteObject.Call(side)
		if ok == 0 {
			islandDeleteObject.Call(main)
			return false
		}
	}
	if ok, _, _ := islandSetWindowRgn.Call(r.hwnd, main, 0); ok == 0 {
		islandDeleteObject.Call(main)
		return false
	}
	r.clip = next
	return true // the system now owns main
}
