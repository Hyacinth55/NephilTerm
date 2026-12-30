package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/wailsapp/wails/v2/pkg/options/windows"
	winapi "golang.org/x/sys/windows"
)

func TestSingleInstanceMutex(t *testing.T) {
	name, err := instanceMutexName()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(name, instanceMutexPrefix+"S-") {
		t.Fatalf("unexpected account-scoped mutex name: %q", name)
	}
	// Isolate the test from any NephilTerm instance actually running.
	name += "-test-" + newID()
	first, err := acquireInstanceMutex(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if first != 0 {
			_ = winapi.CloseHandle(first)
		}
	}()

	for i := 0; i < 2; i++ {
		second, err := acquireInstanceMutex(name)
		if second != 0 {
			_ = winapi.CloseHandle(second)
		}
		if second != 0 || !errors.Is(err, winapi.ERROR_ALREADY_EXISTS) {
			t.Fatalf("second launch not blocked: %v, %v", second, err)
		}
	}

	if err := winapi.CloseHandle(first); err != nil {
		t.Fatal(err)
	}
	first = 0

	restarted, err := acquireInstanceMutex(name)
	if err != nil {
		t.Fatalf("lock did not release: %v", err)
	}
	_ = winapi.CloseHandle(restarted)
}

func TestInitialWindowTheme(t *testing.T) {
	dir := t.TempDir()
	if got := initialWindowTheme(dir); got != windows.Dark {
		t.Fatalf("default window theme = %v", got)
	}
	storeDir := filepath.Join(dir, appDirName)
	if err := os.Mkdir(storeDir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(storeDir, "connections.json")
	for _, tc := range []struct {
		name string
		data string
		want windows.Theme
	}{
		{"light", `{"settings":{"theme":"light"}}`, windows.Light},
		{"dark", `{"settings":{"theme":"dark"}}`, windows.Dark},
		{"invalid", `{"settings":{"theme":"light"}`, windows.Dark},
		{"unknown", `{"settings":{"theme":"system"}}`, windows.Dark},
		{"missing", `{"settings":{}}`, windows.Dark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
				t.Fatal(err)
			}
			if got := initialWindowTheme(dir); got != tc.want {
				t.Fatalf("initialWindowTheme = %v; want %v", got, tc.want)
			}
			unchanged, err := os.ReadFile(path)
			if err != nil || string(unchanged) != tc.data {
				t.Fatalf("configuration was modified: %s (%v)", unchanged, err)
			}
		})
	}
}

func TestNativeWindowThemePalette(t *testing.T) {
	for _, theme := range []windows.Theme{windows.Light, windows.Dark} {
		got := nativeWindowOptions(theme)
		if got.Theme != theme || got.WebviewIsTransparent || got.CustomTheme == nil {
			t.Fatalf("unexpected native window options: %+v", got)
		}
		if got.CustomTheme.DarkModeTitleBar != windows.RGB(0x29, 0x2f, 0x39) ||
			got.CustomTheme.LightModeTitleBar != windows.RGB(0xe9, 0xee, 0xf5) {
			t.Fatal("caption colours do not match application chrome")
		}
	}
}

func TestClipboardUnicodeDecode(t *testing.T) {
	for _, tc := range []struct {
		name  string
		units []uint16
		want  string
		bad   bool
	}{
		{"empty", []uint16{0}, "", false},
		{"unicode", []uint16{'П', 'р', 'и', 'в', 'е', 'т', ' ', '中', 0xd83d, 0xde00, 0}, "Привет 中😀", false},
		{"trailing padding", []uint16{'a', '\r', '\n', 'b', 0, 'x', 'y'}, "a\r\nb", false},
		{"unterminated", []uint16{'a', 'b'}, "", true},
		{"empty allocation", nil, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeClipboardUnicode(tc.units)
			if got != tc.want || (err != nil) != tc.bad {
				t.Fatalf("decodeClipboardUnicode = %q, %v; want %q, error=%v", got, err, tc.want, tc.bad)
			}
		})
	}
}

// Exercise the actual Windows GlobalSize/GlobalLock/GlobalUnlock sequence on
// private test memory, without opening or changing the user's clipboard.
func TestClipboardGlobalMemoryRead(t *testing.T) {
	input := "Привет\r\nWindows 😀"
	units, err := winapi.UTF16FromString(input)
	if err != nil {
		t.Fatal(err)
	}
	alloc := clipboardKernel32.NewProc("GlobalAlloc")
	free := clipboardKernel32.NewProc("GlobalFree")
	handle, _, allocErr := alloc.Call(0x0002, uintptr(len(units)*2)) // GMEM_MOVEABLE
	if handle == 0 {
		t.Fatalf("GlobalAlloc: %v", allocErr)
	}
	defer free.Call(handle)
	address, _, lockErr := clipboardGlobalLock.Call(handle)
	if address == 0 {
		t.Fatalf("GlobalLock: %v", lockErr)
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(address)), len(units)), units)
	if err := unlockClipboardMemory(handle); err != nil {
		t.Fatalf("unlocking private allocation: %v", err)
	}

	for i := 0; i < 2; i++ {
		got, err := readGlobalClipboardText(handle)
		if err != nil || got != input {
			t.Fatalf("readGlobalClipboardText = %q, %v; want %q", got, err, input)
		}
	}
	// The reader must balance the lock count. An extra unlock really is an
	// error, unlike the zero return on a successful final unlock.
	if err := unlockClipboardMemory(handle); err == nil || !errors.Is(err, winapi.ERROR_NOT_LOCKED) {
		t.Fatalf("expected unlocked test memory, got %v", err)
	}
}
