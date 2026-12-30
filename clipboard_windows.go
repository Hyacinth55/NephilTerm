package main

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	clipboardUnicodeText = 13 // CF_UNICODETEXT
	// Clipboard data belongs to another application. Bound allocation and
	// scanning even if that application supplies a malformed memory block.
	clipboardMaxBytes = 32 * 1024 * 1024
)

var (
	clipboardUser32       = windows.NewLazySystemDLL("user32.dll")
	clipboardKernel32     = windows.NewLazySystemDLL("kernel32.dll")
	clipboardOpen         = clipboardUser32.NewProc("OpenClipboard")
	clipboardClose        = clipboardUser32.NewProc("CloseClipboard")
	clipboardHasFormat    = clipboardUser32.NewProc("IsClipboardFormatAvailable")
	clipboardGetData      = clipboardUser32.NewProc("GetClipboardData")
	clipboardGlobalSize   = clipboardKernel32.NewProc("GlobalSize")
	clipboardGlobalLock   = clipboardKernel32.NewProc("GlobalLock")
	clipboardGlobalUnlock = clipboardKernel32.NewProc("GlobalUnlock")
)

func clipboardWinError(operation string, err error) error {
	if err == nil || errors.Is(err, syscall.Errno(0)) {
		return fmt.Errorf("%s failed", operation)
	}
	return fmt.Errorf("%s: %w", operation, err)
}

// ReadClipboardText reads Unicode text without modifying the system clipboard.
// A clipboard which contains no text is a normal empty result.
func (a *App) ReadClipboardText() (text string, err error) {
	// OpenClipboard and CloseClipboard must run on the same OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := openClipboardForRead(); err != nil {
		return "", err
	}
	defer func() {
		closed, _, closeErr := clipboardClose.Call()
		if closed == 0 && err == nil {
			text, err = "", clipboardWinError("CloseClipboard", closeErr)
		}
	}()

	// Check after acquiring the clipboard so the format cannot change between
	// the check and GetClipboardData. A non-text clipboard is not an error.
	if available, _, _ := clipboardHasFormat.Call(clipboardUnicodeText); available == 0 {
		return "", nil
	}
	handle, _, getErr := clipboardGetData.Call(clipboardUnicodeText)
	if handle == 0 {
		return "", clipboardWinError("GetClipboardData", getErr)
	}
	return readGlobalClipboardText(handle)
}

func openClipboardForRead() error {
	deadline := time.Now().Add(time.Second)
	for {
		opened, _, err := clipboardOpen.Call(0)
		if opened != 0 {
			return nil
		}
		if !time.Now().Before(deadline) {
			return clipboardWinError("OpenClipboard", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func unlockClipboardMemory(handle uintptr) error {
	remaining, _, err := clipboardGlobalUnlock.Call(handle)
	// GlobalUnlock returns zero when the lock count reaches zero. That is
	// success if GetLastError reports NO_ERROR, not a failed read.
	if remaining == 0 && err != nil && !errors.Is(err, syscall.Errno(0)) {
		return clipboardWinError("GlobalUnlock", err)
	}
	return nil
}

func readGlobalClipboardText(handle uintptr) (text string, err error) {
	size, _, sizeErr := clipboardGlobalSize.Call(handle)
	if size == 0 {
		return "", clipboardWinError("GlobalSize", sizeErr)
	}
	if size < 2 || size > clipboardMaxBytes {
		return "", fmt.Errorf("Invalid Unicode clipboard size: %d bytes", size)
	}
	address, _, lockErr := clipboardGlobalLock.Call(handle)
	if address == 0 {
		return "", clipboardWinError("GlobalLock", lockErr)
	}
	defer func() {
		if unlockErr := unlockClipboardMemory(handle); unlockErr != nil && err == nil {
			text, err = "", unlockErr
		}
	}()

	// Never read past the actual allocation returned by GlobalSize. Decode
	// while the memory is locked; the returned Go string is independent of it.
	units := unsafe.Slice((*uint16)(unsafe.Pointer(address)), int(size/2))
	return decodeClipboardUnicode(units)
}

func decodeClipboardUnicode(units []uint16) (string, error) {
	for i, unit := range units {
		if unit == 0 {
			return windows.UTF16ToString(units[:i]), nil
		}
	}
	return "", fmt.Errorf("Unicode clipboard text has no terminator")
}
