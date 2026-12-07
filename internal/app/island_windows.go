package app

import (
	"github.com/egoist/mygo/ui"
	"log"
	"syscall"
	"unsafe"
)

var islandUser32 = syscall.NewLazyDLL("user32.dll")
var islandGetCapture = islandUser32.NewProc("GetCapture")
var islandIsChild = islandUser32.NewProc("IsChild")
var islandGetForegroundWindow = islandUser32.NewProc("GetForegroundWindow")
var islandGetWindowRect = islandUser32.NewProc("GetWindowRect")
var islandMonitorFromWindow = islandUser32.NewProc("MonitorFromWindow")
var islandGetMonitorInfo = islandUser32.NewProc("GetMonitorInfoW")
var islandGetDesktopWindow = islandUser32.NewProc("GetDesktopWindow")
var islandGetShellWindow = islandUser32.NewProc("GetShellWindow")
var islandEnumDisplayDevices = islandUser32.NewProc("EnumDisplayDevicesW")

// Monitor handles can change after unplugging or rebooting. Persist the
// monitor's device-interface path instead; retain the GDI name as a fallback.
func islandDisplayKey(label string) string {
	name, err := syscall.UTF16PtrFromString(label)
	if err != nil {
		return label
	}
	device := struct {
		Size        uint32
		Name        [32]uint16
		Description [128]uint16
		Flags       uint32
		ID, Key     [128]uint16
	}{}
	device.Size = uint32(unsafe.Sizeof(device))
	ok, _, _ := islandEnumDisplayDevices.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&device)), 1)
	if ok != 0 {
		if id := syscall.UTF16ToString(device.ID[:]); id != "" {
			return id
		}
	}
	return label
}

var islandSetHook = islandUser32.NewProc("SetWindowsHookExW")
var islandUnhook = islandUser32.NewProc("UnhookWindowsHookEx")
var islandCallNextHook = islandUser32.NewProc("CallNextHookEx")
var islandGetWindowLong = islandUser32.NewProc("GetWindowLongW")
var islandSetWindowLong = islandUser32.NewProc("SetWindowLongW")
var islandThreadID = syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId")
var islandDPI = islandUser32.NewProc("GetDpiForWindow")
var islandSetWindowRgn = islandUser32.NewProc("SetWindowRgn")
var islandGDI = syscall.NewLazyDLL("gdi32.dll")
var islandExtCreateRegion = islandGDI.NewProc("ExtCreateRegion")
var islandDeleteObject = islandGDI.NewProc("DeleteObject")
var islandComctl = syscall.NewLazyDLL("comctl32.dll")
var islandSetSubclass = islandComctl.NewProc("SetWindowSubclass")
var islandDefSubclass = islandComctl.NewProc("DefSubclassProc")
var islandRemoveSubclass = islandComctl.NewProc("RemoveWindowSubclass")
var islandMouseCallback uintptr

func init() {
	islandMouseCallback = syscall.NewCallback(func(hwnd uintptr, msg uint32, wp, lp, id, data uintptr) uintptr {
		if msg == 0x21 {
			return 3
		} // WM_MOUSEACTIVATE: deliver the click without activation.
		if msg == 0x82 {
			islandRemoveSubclass.Call(hwnd, islandMouseCallback, id)
		}
		r, _, _ := islandDefSubclass.Call(hwnd, uintptr(msg), wp, lp)
		return r
	})
}

func islandWindowScale(hwnd uintptr) float64 {
	dpi, _, _ := islandDPI.Call(hwnd)
	if dpi == 0 {
		return 1
	}
	return float64(dpi) / 96
}

func setIslandWindowShape(hwnd uintptr, r ui.Rect, attached bool, scale float64) {
	rows := islandRegions(r, attached, scale)
	if len(rows) == 0 {
		return
	}
	left, right := rows[0].X, rows[0].X+rows[0].Width
	for _, row := range rows {
		left = min(left, row.X)
		right = max(right, row.X+row.Width)
	}
	data := []int32{32, 1, int32(len(rows)), int32(len(rows) * 16), int32(left), int32(rows[0].Y), int32(right), int32(rows[len(rows)-1].Y + 1)}
	for _, row := range rows {
		data = append(data, int32(row.X), int32(row.Y), int32(row.X+row.Width), int32(row.Y+1))
	}
	region, _, err := islandExtCreateRegion.Call(0, uintptr(len(data)*4), uintptr(unsafe.Pointer(&data[0])))
	if region == 0 {
		log.Printf("music island region: %v", err)
		return
	}
	if ok, _, err := islandSetWindowRgn.Call(hwnd, region, 0); ok == 0 {
		log.Printf("music island window region: %v", err)
		islandDeleteObject.Call(region)
	}
}

// v0.9.0's native surface calls SetFocus on mouse-down even for panels.
// A UI-thread-only CBT hook vetoes activation/focus of this island and its
// child surface, while allowing its pointer capture and all other windows.
// No global mouse or keyboard hook is installed.
var islandFocusWindows = map[uintptr]bool{}
var islandFocusHook uintptr
var islandFocusCallback = syscall.NewCallback(func(code int32, wp, lp uintptr) uintptr {
	if code == 5 || code == 9 { // HCBT_ACTIVATE / HCBT_SETFOCUS
		for hwnd := range islandFocusWindows {
			child, _, _ := islandIsChild.Call(hwnd, wp)
			if wp == hwnd || child != 0 {
				return 1
			}
		}
	}
	v, _, _ := islandCallNextHook.Call(islandFocusHook, uintptr(code), wp, lp)
	return v
})

func configureIslandWindow(hwnd uintptr) func() {
	// Panel forces DWM to round/decorate the entire fixed animation canvas.
	// Use an undecorated popup and a real window region instead of toggling
	// layered input regions over that canvas.
	styleIndex := int32(-16)
	base, _, _ := islandGetWindowLong.Call(hwnd, uintptr(styleIndex))
	islandSetWindowLong.Call(hwnd, uintptr(styleIndex), (base&^0x00CF0000)|0x80000000)
	// The island paints its own opaque background; suppress system decoration
	// around the transparent canvas without requesting a window material.
	corner := int32(1) // DWMWCP_DONOTROUND
	procDwmSetWindowAttribute.Call(hwnd, 33, uintptr(unsafe.Pointer(&corner)), 4)
	border := uint32(0xFFFFFFFE) // DWMWA_COLOR_NONE
	procDwmSetWindowAttribute.Call(hwnd, 34, uintptr(unsafe.Pointer(&border)), 4)
	islandUser32.NewProc("SetWindowPos").Call(hwnd, 0, 0, 0, 0, 0, 0x37) // frame changed, no move/size/z-order/activation
	islandSetSubclass.Call(hwnd, islandMouseCallback, 1, 0)
	index := int32(-20) // GWL_EXSTYLE
	style, _, _ := islandGetWindowLong.Call(hwnd, uintptr(index))
	islandSetWindowLong.Call(hwnd, uintptr(index), style|0x08000000) // WS_EX_NOACTIVATE
	islandFocusWindows[hwnd] = true
	if islandFocusHook == 0 {
		thread, _, _ := islandThreadID.Call()
		hook, _, err := islandSetHook.Call(5, islandFocusCallback, 0, thread)
		islandFocusHook = hook
		if hook == 0 {
			log.Printf("music island focus guard: %v", err)
		}
	}
	return func() {
		delete(islandFocusWindows, hwnd)
		if len(islandFocusWindows) == 0 && islandFocusHook != 0 {
			islandUnhook.Call(islandFocusHook)
			islandFocusHook = 0
		}
	}
}

func islandDragging(hwnd uintptr) bool {
	capture, _, _ := islandGetCapture.Call()
	child, _, _ := islandIsChild.Call(hwnd, capture)
	return capture != 0 && (capture == hwnd || child != 0)
}

func islandFullscreen(hwnd uintptr) bool {
	fg, _, _ := islandGetForegroundWindow.Call()
	desktop, _, _ := islandGetDesktopWindow.Call()
	shell, _, _ := islandGetShellWindow.Call()
	if fg == 0 || fg == hwnd || fg == desktop || fg == shell {
		return false
	}
	monitor, _, _ := islandMonitorFromWindow.Call(hwnd, 2)
	other, _, _ := islandMonitorFromWindow.Call(fg, 2)
	if monitor != other {
		return false
	}
	type rect struct{ Left, Top, Right, Bottom int32 }
	var bounds rect
	info := struct {
		Size          uint32
		Monitor, Work rect
		Flags         uint32
	}{}
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, _ := islandGetMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return false
	}
	ok, _, _ = islandGetWindowRect.Call(fg, uintptr(unsafe.Pointer(&bounds)))
	return ok != 0 && bounds.Left <= info.Monitor.Left && bounds.Top <= info.Monitor.Top && bounds.Right >= info.Monitor.Right && bounds.Bottom >= info.Monitor.Bottom
}
