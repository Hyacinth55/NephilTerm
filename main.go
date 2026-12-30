package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	winapi "golang.org/x/sys/windows"
)

//go:embed frontend/index.html frontend/app.css frontend/app.js frontend/backend.js frontend/icons frontend/fonts frontend/vendor
var assets embed.FS

// Stable across versions and installations. Global also covers simultaneous
// logons (for example RDP), while the account SID separates Windows users.
const instanceMutexPrefix = `Global\NephilTerm-6c8c0f64-1a19-4ce0-84bb-d6d031abd999-`

func instanceMutexName() (string, error) {
	user, err := winapi.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	sid := user.User.Sid.String()
	if sid == "" {
		return "", fmt.Errorf("cannot determine Windows account SID")
	}
	return instanceMutexPrefix + sid, nil
}

// We use the lifetime of the named kernel object, rather than thread ownership.
// Windows atomically creates it or tells us it already exists; the last handle
// is closed automatically if the process exits, including after a crash.
func acquireInstanceMutex(name string) (winapi.Handle, error) {
	namePtr, err := winapi.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	handle, err := winapi.CreateMutexEx(nil, namePtr, 0, winapi.SYNCHRONIZE)
	if err != nil {
		// ERROR_ALREADY_EXISTS still returns an open handle.
		if handle != 0 {
			_ = winapi.CloseHandle(handle)
		}
		return 0, err
	}
	return handle, nil
}

func instanceMessage(message string, flags uint32) {
	_, _ = winapi.MessageBox(0, winapi.StringToUTF16Ptr(message), winapi.StringToUTF16Ptr("NephilTerm"),
		winapi.MB_OK|winapi.MB_SETFOREGROUND|flags)
}

// Match the native caption to the saved UI theme before the window is shown.
// This read does not create or modify the connection store; App.startup still
// handles loading and reporting any errors from that store.
func initialWindowTheme(configDir string) windows.Theme {
	theme := defaultSettings().Theme
	if configDir != "" {
		data, err := os.ReadFile(filepath.Join(configDir, appDirName, "connections.json"))
		if err == nil {
			var saved struct {
				Settings struct {
					Theme string `json:"theme"`
				} `json:"settings"`
			}
			if json.Unmarshal(data, &saved) == nil && saved.Settings.Theme != "" {
				theme = saved.Settings.Theme
			}
		}
	}
	if theme == "light" {
		return windows.Light
	}
	return windows.Dark
}

func nativeWindowOptions(theme windows.Theme) *windows.Options {
	// Use the same chrome, text, secondary text and border colours as app.css.
	// Wails applies these on supported Windows versions; older systems retain
	// the native light/dark caption and high contrast remains system-controlled.
	return &windows.Options{
		WebviewIsTransparent: false,
		Theme:                theme,
		CustomTheme: &windows.ThemeSettings{
			DarkModeTitleBar:           windows.RGB(0x29, 0x2f, 0x39),
			DarkModeTitleBarInactive:   windows.RGB(0x29, 0x2f, 0x39),
			DarkModeTitleText:          windows.RGB(0xf1, 0xf4, 0xf8),
			DarkModeTitleTextInactive:  windows.RGB(0xc2, 0xcb, 0xd8),
			DarkModeBorder:             windows.RGB(0x75, 0x83, 0x97),
			DarkModeBorderInactive:     windows.RGB(0x42, 0x4b, 0x59),
			LightModeTitleBar:          windows.RGB(0xe9, 0xee, 0xf5),
			LightModeTitleBarInactive:  windows.RGB(0xe9, 0xee, 0xf5),
			LightModeTitleText:         windows.RGB(0x17, 0x26, 0x3a),
			LightModeTitleTextInactive: windows.RGB(0x37, 0x4b, 0x64),
			LightModeBorder:            windows.RGB(0x6d, 0x7f, 0x94),
			LightModeBorderInactive:    windows.RGB(0xcb, 0xd5, 0xe1),
		},
	}
}

func main() {
	// Wails' own single-instance helper may allow a second instance when
	// the first has not created its event window yet. Fail closed here,
	// before NewApp or the startup code reads or modifies shared app data.
	name, err := instanceMutexName()
	var lock winapi.Handle
	if err == nil {
		lock, err = acquireInstanceMutex(name)
	}
	if err != nil {
		if errors.Is(err, winapi.ERROR_ALREADY_EXISTS) {
			instanceMessage("NephilTerm уже запущен.\nNephilTerm is already running.", winapi.MB_ICONINFORMATION)
		} else {
			instanceMessage("Не удалось проверить единственный экземпляр NephilTerm. Запуск отменён.\nUnable to acquire the NephilTerm instance lock. Startup cancelled.\n\n"+err.Error(), winapi.MB_ICONERROR)
		}
		return
	}
	defer winapi.CloseHandle(lock)

	app := NewApp()
	ui, err := fs.Sub(assets, "frontend")
	if err != nil {
		log.Fatal(err)
	}
	configDir, _ := os.UserConfigDir()
	windowTheme := initialWindowTheme(configDir)
	background := &options.RGBA{R: 0x20, G: 0x25, B: 0x2d, A: 255}
	if windowTheme == windows.Light {
		background = &options.RGBA{R: 0xe6, G: 0xec, B: 0xf3, A: 255}
	}
	err = wails.Run(&options.App{
		Title:                    "NephilTerm",
		Width:                    1280,
		Height:                   800,
		MinWidth:                 900,
		MinHeight:                600,
		WindowStartState:         options.Maximised,
		EnableDefaultContextMenu: true,
		AssetServer: &assetserver.Options{
			Assets: ui,
		},
		BackgroundColour: background,
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		Bind: []interface{}{
			app,
		},
		Windows: nativeWindowOptions(windowTheme),
	})
	if err != nil {
		log.Fatal(err)
	}
}
