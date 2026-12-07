package app

import (
	"syscall"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/ui"
)

// Check the actual HWND region, not only the UI's transparent pixels. A
// CapturePage screenshot cannot reveal a DWM decoration outside that content.
func TestMusicIslandNativeWindowRegion(t *testing.T) {
	onMainThread(func() {
		class, _ := syscall.UTF16PtrFromString("STATIC")
		hwnd, _, err := islandUser32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), 0, 0x80000000, 0, 0, 560, 250, 0, 0, 0, 0)
		if hwnd == 0 {
			t.Errorf("create test window: %v", err)
			return
		}
		defer islandUser32.NewProc("DestroyWindow").Call(hwnd)
		release := configureIslandWindow(hwnd)
		defer release()
		for _, scale := range []float64{1, 1.25, 2} {
			setIslandWindowShape(hwnd, ui.Rect{X: 100, Y: 0, W: 240, H: 32}, true, scale)
			rgn, _, _ := islandGDI.NewProc("CreateRectRgn").Call(0, 0, 0, 0)
			kind, _, _ := islandUser32.NewProc("GetWindowRgn").Call(hwnd, rgn)
			var bounds [4]int32
			islandGDI.NewProc("GetRgnBox").Call(rgn, uintptr(unsafe.Pointer(&bounds[0])))
			outside, _, _ := islandGDI.NewProc("PtInRegion").Call(rgn, uintptr(200*scale), uintptr(100*scale))
			center, _, _ := islandGDI.NewProc("PtInRegion").Call(rgn, uintptr(200*scale), uintptr(16*scale))
			islandDeleteObject.Call(rgn)
			if kind == 0 || bounds[3] != int32(32*scale) || outside != 0 || center == 0 {
				t.Errorf("native region scale %v: kind %d bounds %v outside %d center %d", scale, kind, bounds, outside, center)
			}
		}
		ma, _, _ := islandUser32.NewProc("SendMessageW").Call(hwnd, 0x21, 0, 0)
		if ma != 3 {
			t.Errorf("mouse activation consumes clicks: %d", ma)
		}
	})
}
