package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
