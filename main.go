package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"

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
	err = wails.Run(&options.App{
		Title:     "NephilTerm",
		Width:     1280,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: ui,
		},
		BackgroundColour: &options.RGBA{R: 24, G: 24, B: 24, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			Theme:                windows.Dark,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
