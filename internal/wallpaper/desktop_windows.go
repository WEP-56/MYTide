package wallpaper

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Windows is called only on MyGo's UI thread, which owns an initialized
// single-threaded COM apartment. Rebind each time so an Explorer restart
// cannot leave us using an interface from the old shell.
type Windows struct{}

var createInstance = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")

// shobjidl_core.h, IDesktopWallpaper. Fields are in COM vtable order.
type wallpaperAPI struct {
	table *struct {
		queryInterface, addRef, release                             uintptr
		setWallpaper, getWallpaper                                  uintptr
		devicePathAt, deviceCount, monitorRect                      uintptr
		setColor, getColor, setPosition, getPosition                uintptr
		setSlideshow, getSlideshow, setOptions, getOptions, advance uintptr
		getStatus, enable                                           uintptr
	}
}

func checkResult(hr uintptr) error {
	// S_FALSE is not an attached monitor or an unambiguous picture.
	if uint32(hr) != 0 {
		switch uint32(hr) {
		case 1, 0x800401F0, 0x80040154, 0x800706BA, 0x80010108, 0x8001010A, 0x80080005, 0x80070490:
			return fmt.Errorf("%w: IDesktopWallpaper HRESULT 0x%08x", ErrNotReady, uint32(hr))
		}
		return fmt.Errorf("IDesktopWallpaper HRESULT 0x%08x", uint32(hr))
	}
	return nil
}

func openWallpaperAPI() (*wallpaperAPI, error) {
	clsid := windows.GUID{Data1: 0xC2CF3110, Data2: 0x460E, Data3: 0x4FC1, Data4: [8]byte{0xB9, 0xD0, 0x8A, 0x1C, 0x0C, 0x9C, 0xC4, 0xBD}}
	iid := windows.GUID{Data1: 0xB92B56A9, Data2: 0x8B55, Data3: 0x4E14, Data4: [8]byte{0x9A, 0x89, 0x01, 0x99, 0xBB, 0xB6, 0xF9, 0x3B}}
	var api *wallpaperAPI
	hr, _, _ := createInstance.Call(uintptr(unsafe.Pointer(&clsid)), 0, 5, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&api)))
	if err := checkResult(hr); err != nil {
		return nil, err
	}
	if api == nil {
		return nil, fmt.Errorf("empty IDesktopWallpaper interface")
	}
	return api, nil
}

func (api *wallpaperAPI) close() {
	syscall.SyscallN(api.table.release, uintptr(unsafe.Pointer(api)))
}

//go:uintptrescapes
func (api *wallpaperAPI) text(method, param uintptr) (string, error) {
	var value *uint16
	hr, _, _ := syscall.SyscallN(method, uintptr(unsafe.Pointer(api)), param, uintptr(unsafe.Pointer(&value)))
	if value != nil {
		defer windows.CoTaskMemFree(unsafe.Pointer(value))
	}
	if err := checkResult(hr); err != nil {
		return "", err
	}
	return windows.UTF16PtrToString(value), nil
}

func (api *wallpaperAPI) number(method uintptr) (uint32, error) {
	var value uint32
	hr, _, _ := syscall.SyscallN(method, uintptr(unsafe.Pointer(api)), uintptr(unsafe.Pointer(&value)))
	return value, checkResult(hr)
}

var enumDisplayDevices = windows.NewLazySystemDLL("user32.dll").NewProc("EnumDisplayDevicesW")

type displayDevice struct {
	size        uint32
	name        [32]uint16
	description [128]uint16
	flags       uint32
	id, key     [128]uint16
}

// A disabled laptop panel can still appear under several adapters. Require
// a matching interface path and let any active occurrence win.
func inactiveMonitor(id string) bool {
	const (
		interfaceName = 1 // EDD_GET_DEVICE_INTERFACE_NAME
		active        = 1 // DISPLAY_DEVICE_ACTIVE
	)
	found := false
	for i := uintptr(0); ; i++ {
		var adapter displayDevice
		adapter.size = uint32(unsafe.Sizeof(adapter))
		if ok, _, _ := enumDisplayDevices.Call(0, i, uintptr(unsafe.Pointer(&adapter)), 0); ok == 0 {
			return found
		}
		for j := uintptr(0); ; j++ {
			var monitor displayDevice
			monitor.size = adapter.size
			if ok, _, _ := enumDisplayDevices.Call(uintptr(unsafe.Pointer(&adapter.name[0])), j, uintptr(unsafe.Pointer(&monitor)), interfaceName); ok == 0 {
				break
			}
			if strings.EqualFold(windows.UTF16ToString(monitor.id[:]), id) {
				if monitor.flags&active != 0 {
					return false
				}
				found = true
			}
		}
	}
}

func monitorRectError(hr uintptr, id string, inactive func(string) bool) error {
	switch uint32(hr) {
	case 1: // S_FALSE
		return ErrDetached
	case 0x80004005: // E_FAIL is also returned for disabled outputs on some desktops.
		if inactive(id) {
			return ErrDetached
		}
		return fmt.Errorf("%w: GetMonitorRECT: %v", ErrNotReady, checkResult(hr))
	default:
		return checkResult(hr)
	}
}

func (api *wallpaperAPI) monitor(device string) (string, error) {
	count, err := api.number(api.table.deviceCount)
	if err != nil {
		return "", err
	}
	var primary string
	for i := uint32(0); i < count; i++ {
		id, err := api.text(api.table.devicePathAt, uintptr(i))
		if err != nil {
			return "", err
		}
		if id == "" {
			return "", ErrNotReady
		} // incomplete enumeration isn't proof of detachment
		if device != "" && id != device {
			continue
		}
		ptr, err := windows.UTF16PtrFromString(id)
		if err != nil {
			return "", err
		}
		var bounds windows.Rect
		hr, _, _ := syscall.SyscallN(api.table.monitorRect, uintptr(unsafe.Pointer(api)), uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(&bounds)))
		err = monitorRectError(hr, id, inactiveMonitor)
		if errors.Is(err, ErrDetached) {
			if device != "" {
				return "", ErrDetached
			}
			continue
		}
		if err != nil {
			return "", err
		}
		if bounds.Right <= bounds.Left || bounds.Bottom <= bounds.Top {
			return "", ErrNotReady
		}
		if device != "" {
			return id, nil
		}
		if bounds.Left == 0 && bounds.Top == 0 {
			// Mirrored outputs may have the same origin. Don't guess an ID.
			if primary != "" && primary != id {
				return "", ErrNotReady
			}
			primary = id
		}
	}
	if primary != "" {
		return primary, nil
	}
	if device != "" && count != 0 {
		return "", ErrDetached
	}
	return "", ErrNotReady
}

// IDesktopWallpaper.GetStatus reports slideshow state, not Spotlight.
// Read the user's picture mode as an extra guard. Never write the registry,
// and decline unknown modes rather than flattening a dynamic background.
func pictureMode() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\Wallpapers`, registry.QUERY_VALUE)
	if err != nil {
		return false, err
	}
	defer key.Close()
	mode, kind, err := key.GetIntegerValue("BackgroundType")
	return kind == registry.DWORD && mode == 0, err
}

func (Windows) Read(device string) (Picture, error) {
	api, err := openWallpaperAPI()
	if err != nil {
		return Picture{}, err
	}
	defer api.close()
	var p Picture
	if p.Device, err = api.monitor(device); err != nil {
		return Picture{}, err
	}
	ptr, err := windows.UTF16PtrFromString(p.Device)
	if err != nil {
		return Picture{}, err
	}
	p.Path, err = api.text(api.table.getWallpaper, uintptr(unsafe.Pointer(ptr)))
	if err != nil {
		return Picture{}, err
	}
	if p.Position, err = api.number(api.table.getPosition); err != nil {
		return Picture{}, err
	}
	state, err := api.number(api.table.getStatus)
	if err != nil {
		return Picture{}, err
	}
	picture, err := pictureMode()
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) || errors.Is(err, windows.ERROR_PATH_NOT_FOUND) {
			return Picture{}, fmt.Errorf("%w: picture mode not initialized", ErrNotReady)
		}
		return Picture{}, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	p.Dynamic = !picture || state&^1 != 0 // DSS_ENABLED alone does not mean a slideshow is configured.
	if !p.Dynamic && p.Path == "" {
		return Picture{}, ErrNotReady
	}
	return p, nil
}

func (Windows) Set(device, path string) error {
	if device == "" || path == "" {
		return ErrUnsupported
	}
	api, err := openWallpaperAPI()
	if err != nil {
		return err
	}
	defer api.close()
	if _, err := api.monitor(device); err != nil {
		return err
	}
	monitor, err := windows.UTF16PtrFromString(device)
	if err != nil {
		return err
	}
	picture, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Always use a specific attached monitor, never NULL (= all monitors).
	hr, _, _ := syscall.SyscallN(api.table.setWallpaper, uintptr(unsafe.Pointer(api)), uintptr(unsafe.Pointer(monitor)), uintptr(unsafe.Pointer(picture)))
	return checkResult(hr)
}
