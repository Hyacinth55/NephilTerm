package main

import (
	"errors"
	"strings"
	"testing"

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
