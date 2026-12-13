//go:build windows

package ui

import (
	"fmt"
	"sync"
	"unsafe"
)

var (
	pBrandLoadImage       = user32.NewProc("LoadImageW")
	pBrandDestroyIcon     = user32.NewProc("DestroyIcon")
	pBrandUnregisterClass = user32.NewProc("UnregisterClassW")
	brandIconMu           sync.Mutex
	brandIconHandles      = make(map[brandIconKey]uintptr)
)

type brandIconKey struct{ instance, width, height uintptr }

const (
	brandIconGroupID = 1
	imageIcon        = 1
	wmSetIcon        = 0x0080
)

// brandIcons loads the application's embedded icon group at the native small
// and large sizes for the target monitor. LoadImage's LR_SHARED cache ignores
// requested dimensions for a matching resource name, so it must not be used
// for these varying sizes. Our explicitly owned cache includes both dimensions.
func brandIcons(instance uintptr, dpi uint32) (large, small uintptr, err error) {
	if dpi == 0 {
		dpi = 96
	}
	metric := func(index int, fallback int) uintptr {
		var value uintptr
		if pGetSystemMetricsForDpi.Find() == nil {
			value, _, _ = pGetSystemMetricsForDpi.Call(uintptr(index), uintptr(dpi))
		} else {
			value, _, _ = pGetSystemMetrics.Call(uintptr(index))
		}
		if value == 0 {
			value = uintptr((fallback*int(dpi) + 48) / 96)
		}
		return value
	}
	load := func(width, height uintptr) (uintptr, error) {
		key := brandIconKey{instance, width, height}
		brandIconMu.Lock()
		defer brandIconMu.Unlock()
		if handle := brandIconHandles[key]; handle != 0 {
			return handle, nil
		}
		// An integer resource identifier is passed directly as MAKEINTRESOURCEW;
		// no Go/native memory is manufactured or retained across this call.
		handle, _, callErr := pBrandLoadImage.Call(instance, brandIconGroupID, imageIcon, width, height, 0)
		if handle == 0 {
			return 0, fmt.Errorf("load embedded Exeggscape icon: %w", callErr)
		}
		brandIconHandles[key] = handle
		return handle, nil
	}
	large, err = load(metric(11, 32), metric(12, 32)) // SM_CXICON / SM_CYICON
	if err != nil {
		return 0, 0, err
	}
	small, err = load(metric(49, 16), metric(50, 16)) // SM_CXSMICON / SM_CYSMICON
	if err != nil {
		return 0, 0, err
	}
	return large, small, nil
}

// Call only after destroying this class's windows. Unregister first so no
// class/window can still refer to a cached icon when it is destroyed. If native
// unregistration fails, retain the handles until process exit rather than free
// an icon that Windows may still use.
func releaseBrandIconsForClass(className *uint16, instance uintptr) {
	if ok, _, _ := pBrandUnregisterClass.Call(uintptr(unsafe.Pointer(className)), instance); ok == 0 {
		return
	}
	brandIconMu.Lock()
	defer brandIconMu.Unlock()
	for key, handle := range brandIconHandles {
		if key.instance == instance {
			pBrandDestroyIcon.Call(handle)
			delete(brandIconHandles, key)
		}
	}
}

// Both messages are explicit because shells may consult either the class icon
// or the window icon for the title bar, Alt-Tab and taskbar representation.
func setBrandWindowIcons(window, instance uintptr, dpi uint32) error {
	large, small, err := brandIcons(instance, dpi)
	if err != nil {
		return err
	}
	send(window, wmSetIcon, 1, large) // ICON_BIG
	send(window, wmSetIcon, 0, small) // ICON_SMALL
	return nil
}
