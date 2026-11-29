//go:build windows

package application

import (
	"runtime"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

const defaultFontCharset = 1

var (
	gdi32DLL  = syscall.NewLazyDLL("gdi32.dll")
	user32DLL = syscall.NewLazyDLL("user32.dll")

	procEnumFontFamiliesExW = gdi32DLL.NewProc("EnumFontFamiliesExW")
	procGetDC               = user32DLL.NewProc("GetDC")
	procReleaseDC           = user32DLL.NewProc("ReleaseDC")
)

// logFontW mirrors the beginning of ENUMLOGFONTEXW. The callback receives a
// pointer to ENUMLOGFONTEXW, whose first field is LOGFONTW, so this struct is
// enough to read the real font family name.
type logFontW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

// GetSystemFonts returns installed font family names for the current user.
// It enumerates real GDI families instead of deriving names from registry
// values, because registry names often include style suffixes (for example
// "BebasNeuePro-Regular") while CSS needs the family name ("Bebas Neue Pro").
func (a *App) GetSystemFonts() ([]string, error) {
	names := make(map[string]struct{})

	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return fallbackFonts(), nil
	}
	defer procReleaseDC.Call(0, hdc)

	lf := logFontW{CharSet: defaultFontCharset}

	callback := syscall.NewCallback(func(elf uintptr, _ uintptr, _ uintptr, _ uintptr) uintptr {
		if elf == 0 {
			return 1
		}

		font := *(**logFontW)(unsafe.Pointer(&elf))
		family := strings.TrimSpace(syscall.UTF16ToString(font.FaceName[:]))
		family = strings.TrimPrefix(family, "@")
		if family != "" {
			names[family] = struct{}{}
		}

		return 1
	})

	procEnumFontFamiliesExW.Call(
		hdc,
		uintptr(unsafe.Pointer(&lf)),
		callback,
		0,
		0,
	)
	runtime.KeepAlive(callback)

	result := make([]string, 0, len(names))
	for name := range names {
		result = append(result, name)
	}
	sort.Strings(result)

	if len(result) == 0 {
		result = fallbackFonts()
	}

	return result, nil
}
