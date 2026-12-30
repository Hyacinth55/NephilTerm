package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var folderPickerMu sync.Mutex

// PickOpenFolders opens the native Windows multi-folder picker. The Wails
// OpenDirectoryDialog returns only one folder, so use IFileOpenDialog directly.
// Closing or cancelling the dialog returns no paths, not an error.
func (a *App) PickOpenFolders() ([]string, error) {
	title := "Выберите папки"
	if a.store != nil && a.store.GetSnapshot().Settings.Language == "en" {
		title = "Select folders"
	}
	folderPickerMu.Lock()
	defer folderPickerMu.Unlock()
	return nativeOpenFolders(title)
}

// IFileOpenDialog, IShellItemArray and IShellItem are vtable-based COM
// interfaces. Unused slots preserve their documented ABI positions.
type folderDialog struct {
	vtbl *struct {
		_          [2]uintptr
		Release    uintptr
		Show       uintptr
		_          [5]uintptr
		SetOptions uintptr
		GetOptions uintptr
		_          [6]uintptr
		SetTitle   uintptr
		_          [9]uintptr
		GetResults uintptr
	}
}

type folderItems struct {
	vtbl *struct {
		_         [2]uintptr
		Release   uintptr
		_         [4]uintptr
		GetCount  uintptr
		GetItemAt uintptr
	}
}

type folderItem struct {
	vtbl *struct {
		_              [2]uintptr
		Release        uintptr
		_              [2]uintptr
		GetDisplayName uintptr
	}
}

var (
	folderDialogCLSID = windows.GUID{Data1: 0xdc1c5a9c, Data2: 0xe88a, Data3: 0x4dde, Data4: [8]byte{0xa5, 0xa1, 0x60, 0xf8, 0x2a, 0x20, 0xae, 0xf7}}
	folderDialogIID   = windows.GUID{Data1: 0xd57c7288, Data2: 0xd4ad, Data3: 0x4768, Data4: [8]byte{0xbe, 0x02, 0x9d, 0x96, 0x95, 0x32, 0xd9, 0x60}}
	folderCoCreate    = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
	folderFindWindow  = windows.NewLazySystemDLL("user32.dll").NewProc("FindWindowExW")
)

func folderHResult(operation string, result uintptr) error {
	if int32(result) < 0 {
		return fmt.Errorf("%s: HRESULT 0x%08X", operation, uint32(result))
	}
	return nil
}

// Wails does not expose a native window handle through its v2 runtime API.
// Match the application window by caption AND process ID rather than relying
// on whichever application happens to be in the foreground.
func folderPickerOwner() (windows.HWND, error) {
	caption := windows.StringToUTF16Ptr("NephilTerm")
	var after uintptr
	for {
		hwnd, _, _ := folderFindWindow.Call(0, after, 0, uintptr(unsafe.Pointer(caption)))
		if hwnd == 0 {
			return 0, fmt.Errorf("NephilTerm window not found")
		}
		var pid uint32
		if _, err := windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid); err == nil && pid == windows.GetCurrentProcessId() && windows.IsWindowVisible(windows.HWND(hwnd)) {
			return windows.HWND(hwnd), nil
		}
		after = hwnd
	}
}

func nativeOpenFolders(title string) ([]string, error) {
	owner, err := folderPickerOwner()
	if err != nil {
		return nil, err
	}
	// Each COM interface and the modal dialog must stay on the same STA thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE); err != nil && err != syscall.Errno(windows.S_FALSE) {
		return nil, fmt.Errorf("CoInitializeEx: %w", err)
	}
	defer windows.CoUninitialize()

	var dialog *folderDialog
	hr, _, _ := folderCoCreate.Call(uintptr(unsafe.Pointer(&folderDialogCLSID)), 0, windows.CLSCTX_INPROC_SERVER, uintptr(unsafe.Pointer(&folderDialogIID)), uintptr(unsafe.Pointer(&dialog)))
	if err := folderHResult("CoCreateInstance", hr); err != nil {
		return nil, err
	}
	if dialog == nil {
		return nil, fmt.Errorf("IFileOpenDialog is unavailable")
	}
	defer syscall.SyscallN(dialog.vtbl.Release, uintptr(unsafe.Pointer(dialog)))

	var options uint32
	hr, _, _ = syscall.SyscallN(dialog.vtbl.GetOptions, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&options)))
	if err := folderHResult("GetOptions", hr); err != nil {
		return nil, err
	}
	const (
		fosNoChangeDir      = 0x8
		fosPickFolders      = 0x20
		fosForceFileSystem  = 0x40
		fosAllowMultiSelect = 0x200
		fosPathMustExist    = 0x800
	)
	options |= fosNoChangeDir | fosPickFolders | fosForceFileSystem | fosAllowMultiSelect | fosPathMustExist
	hr, _, _ = syscall.SyscallN(dialog.vtbl.SetOptions, uintptr(unsafe.Pointer(dialog)), uintptr(options))
	if err := folderHResult("SetOptions", hr); err != nil {
		return nil, err
	}
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return nil, err
	}
	hr, _, _ = syscall.SyscallN(dialog.vtbl.SetTitle, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(titlePtr)))
	if err := folderHResult("SetTitle", hr); err != nil {
		return nil, err
	}
	hr, _, _ = syscall.SyscallN(dialog.vtbl.Show, uintptr(unsafe.Pointer(dialog)), uintptr(owner))
	if uint32(hr) == 0x800704c7 { // HRESULT_FROM_WIN32(ERROR_CANCELLED)
		return []string{}, nil
	}
	if err := folderHResult("Show", hr); err != nil {
		return nil, err
	}

	var items *folderItems
	hr, _, _ = syscall.SyscallN(dialog.vtbl.GetResults, uintptr(unsafe.Pointer(dialog)), uintptr(unsafe.Pointer(&items)))
	if err := folderHResult("GetResults", hr); err != nil {
		return nil, err
	}
	if items == nil {
		return nil, fmt.Errorf("GetResults returned no items")
	}
	defer syscall.SyscallN(items.vtbl.Release, uintptr(unsafe.Pointer(items)))
	var count uint32
	hr, _, _ = syscall.SyscallN(items.vtbl.GetCount, uintptr(unsafe.Pointer(items)), uintptr(unsafe.Pointer(&count)))
	if err := folderHResult("GetCount", hr); err != nil {
		return nil, err
	}
	paths := make([]string, 0, count)
	for i := uint32(0); i < count; i++ {
		path, err := folderPathAt(items, i)
		if err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func folderPathAt(items *folderItems, index uint32) (string, error) {
	var item *folderItem
	hr, _, _ := syscall.SyscallN(items.vtbl.GetItemAt, uintptr(unsafe.Pointer(items)), uintptr(index), uintptr(unsafe.Pointer(&item)))
	if err := folderHResult("GetItemAt", hr); err != nil {
		return "", err
	}
	if item == nil {
		return "", fmt.Errorf("GetItemAt returned no item")
	}
	defer syscall.SyscallN(item.vtbl.Release, uintptr(unsafe.Pointer(item)))
	var name *uint16
	const sigdnFileSysPath = 0x80058000
	hr, _, _ = syscall.SyscallN(item.vtbl.GetDisplayName, uintptr(unsafe.Pointer(item)), sigdnFileSysPath, uintptr(unsafe.Pointer(&name)))
	if err := folderHResult("GetDisplayName", hr); err != nil {
		return "", err
	}
	if name == nil {
		return "", fmt.Errorf("GetDisplayName returned no path")
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(name))
	path := windows.UTF16PtrToString(name)
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("Selected location is not an absolute filesystem path")
	}
	return path, nil
}
