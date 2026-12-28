//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"unsafe"
)

var (
	modCrypt32             = syscall.NewLazyDLL("crypt32.dll")
	procCryptProtectData   = modCrypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = modCrypt32.NewProc("CryptUnprotectData")
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

type SecretStore struct {
	mu   sync.Mutex
	path string
}

func NewSecretStore(dir string) (*SecretStore, error) {
	ss := &SecretStore{path: filepath.Join(dir, "secrets.dat")}
	// Do not decrypt saved credentials at startup. Read them on demand.
	if _, err := os.Stat(ss.path); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return ss, nil
}

// Caller holds ss.mu. No decrypted map is retained by SecretStore.
func (ss *SecretStore) read() (map[string]string, error) {
	raw, err := os.ReadFile(ss.path)
	if os.IsNotExist(err) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	plain, err := unprotect(raw)
	if err != nil {
		return nil, err
	}
	defer clear(plain)
	var data map[string]string
	if err := json.Unmarshal(plain, &data); err != nil {
		return nil, err
	}
	if data == nil {
		data = map[string]string{}
	}
	return data, nil
}

// Caller holds ss.mu. The on-disk format remains the existing DPAPI JSON blob.
func (ss *SecretStore) save(next map[string]string) error {
	b, err := json.Marshal(next)
	if err != nil {
		return err
	}
	defer clear(b)
	enc, err := protect(b)
	if err != nil {
		return err
	}
	return atomicWrite(ss.path, enc)
}

func (ss *SecretStore) Get(profileID string) (string, error) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	data, err := ss.read()
	if err != nil {
		return "", err
	}
	defer clear(data)
	return data[profileID], nil
}

func (ss *SecretStore) Set(profileID, secret string) error {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	data, err := ss.read()
	if err != nil {
		return err
	}
	defer clear(data)
	data[profileID] = secret
	return ss.save(data)
}

func (ss *SecretStore) Delete(profileID string) error {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	data, err := ss.read()
	if err != nil {
		return err
	}
	defer clear(data)
	if _, ok := data[profileID]; !ok {
		return nil
	}
	delete(data, profileID)
	return ss.save(data)
}

func protect(data []byte) ([]byte, error) {
	in, out := blobFrom(data), dataBlob{}
	r, _, err := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, err
	}
	defer localFree(out.pbData)
	return blobBytes(out), nil
}

func unprotect(data []byte) ([]byte, error) {
	in, out := blobFrom(data), dataBlob{}
	r, _, err := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, err
	}
	defer func() {
		if out.pbData != nil && out.cbData > 0 {
			clear(unsafe.Slice(out.pbData, out.cbData))
		}
		localFree(out.pbData)
	}()
	return blobBytes(out), nil
}

func blobFrom(b []byte) dataBlob {
	if len(b) == 0 {
		return dataBlob{}
	}
	return dataBlob{cbData: uint32(len(b)), pbData: &b[0]}
}

func blobBytes(b dataBlob) []byte {
	if b.cbData == 0 || b.pbData == nil {
		return nil
	}
	out := make([]byte, b.cbData)
	copy(out, unsafe.Slice(b.pbData, b.cbData))
	return out
}

func localFree(p *byte) {
	syscall.LocalFree((syscall.Handle)(unsafe.Pointer(p)))
}

func (ss *SecretStore) Reconcile(old, next []Profile) error {
	byID := map[string]Profile{}
	for _, p := range next {
		byID[p.ID] = p
	}
	var stale []string
	for _, p := range old {
		n, ok := byID[p.ID]
		if !ok || !sameCredentialsTarget(n, p) {
			stale = append(stale, p.ID)
		}
	}
	if len(stale) == 0 {
		return nil
	}
	ss.mu.Lock()
	defer ss.mu.Unlock()
	data, err := ss.read()
	if err != nil {
		return err
	}
	defer clear(data)
	changed := false
	for _, id := range stale {
		if _, exists := data[id]; exists {
			delete(data, id)
			changed = true
		}
	}
	if changed {
		if err := ss.save(data); err != nil {
			return fmt.Errorf("reconcile saved credentials: %w", err)
		}
	}
	return nil
}
