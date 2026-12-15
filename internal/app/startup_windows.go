package app

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	startupTaskbarClass, _ = windows.UTF16PtrFromString("Shell_TrayWnd")
	startupFindWindow      = islandUser32.NewProc("FindWindowW")
	startupGetWindowPID    = islandUser32.NewProc("GetWindowThreadProcessId")
)

// Resolve the desktop shell and its taskbar together. A Shell_TrayWnd that
// belongs to a previous Explorer instance is not a sign the active one is ready.
func startupTaskbarReady() bool {
	shell, _, _ := islandGetShellWindow.Call()
	taskbar, _, _ := startupFindWindow.Call(uintptr(unsafe.Pointer(startupTaskbarClass)), 0)
	if shell == 0 || taskbar == 0 {
		return false
	}
	var shellPID, taskbarPID uint32
	startupGetWindowPID.Call(shell, uintptr(unsafe.Pointer(&shellPID)))
	startupGetWindowPID.Call(taskbar, uintptr(unsafe.Pointer(&taskbarPID)))
	return shellPID != 0 && shellPID == taskbarPID
}
