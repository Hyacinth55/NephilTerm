package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/UserExistsError/conpty"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type localSession struct {
	id, title string
	ctx       context.Context
	pty       *conpty.ConPty
	mu        sync.Mutex
	closed    bool
	log       *SessionLogger
}
type LocalManager struct {
	mu       sync.Mutex
	sessions map[string]*localSession
	store    *Store
}

func NewLocalManager(store *Store) *LocalManager {
	return &LocalManager{sessions: map[string]*localSession{}, store: store}
}
func (m *LocalManager) Start(ctx context.Context, shell string) (string, error) {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	var command, title string
	switch shell {
	case "cmd":
		command = `"` + filepath.Join(root, "System32", "cmd.exe") + `"`
		title = "CMD"
	case "powershell", "":
		command = `"` + filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe") + `" -NoLogo -NoProfile`
		title = "PowerShell"
	default:
		return "", fmt.Errorf("unknown local shell")
	}
	var logWarning string
	logger, err := m.store.openSessionLog(title)
	if err != nil {
		logWarning = fmt.Sprintf("SESSION_LOG: %v", err)
	}
	workDir, _ := os.UserHomeDir()
	pty, err := conpty.Start(command, conpty.ConPtyDimensions(120, 40), conpty.ConPtyWorkDir(workDir))
	if err != nil {
		if logger != nil {
			_ = logger.Close()
		}
		return "", fmt.Errorf("ConPTY: %w", err)
	}
	s := &localSession{id: newID(), title: title, ctx: ctx, pty: pty, log: logger}
	m.mu.Lock()
	m.sessions[s.id] = s
	m.mu.Unlock()
	go m.pump(ctx, s)
	go func() { _, _ = pty.Wait(context.Background()); s.disconnect() }()
	runtime.EventsEmit(ctx, "session:opened", map[string]string{"id": s.id, "title": title, "type": "local"})
	if logWarning != "" {
		runtime.EventsEmit(ctx, "term:error", map[string]string{"id": s.id, "error": logWarning})
	}
	return s.id, nil
}
func (m *LocalManager) get(id string) *localSession {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[id]
}
func (m *LocalManager) Write(id, data string) error {
	s := m.get(id)
	if s == nil {
		return os.ErrNotExist
	}
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return fmt.Errorf("session disconnected")
	}
	_, err := s.pty.Write([]byte(data))
	if err != nil {
		return err
	}
	return nil
}
func (m *LocalManager) Resize(id string, cols, rows int) error {
	s := m.get(id)
	if s == nil {
		return os.ErrNotExist
	}
	if cols < 2 || rows < 1 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	return s.pty.Resize(cols, rows)
}
func (s *localSession) disconnect() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.mu.Unlock()
	_ = s.pty.Close()
	if s.log != nil {
		_ = s.log.Close()
	}
}
func (m *LocalManager) Close(id string) error {
	m.mu.Lock()
	s := m.sessions[id]
	delete(m.sessions, id)
	m.mu.Unlock()
	if s != nil {
		s.disconnect()
	}
	return nil
}
func (m *LocalManager) CloseAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		_ = m.Close(id)
	}
}
func (m *LocalManager) pump(ctx context.Context, s *localSession) {
	buf := make([]byte, 32*1024)
	for {
		n, err := s.pty.Read(buf)
		if n > 0 {
			if s.log != nil {
				if e := s.log.Write(buf[:n]); e != nil {
					runtime.EventsEmit(ctx, "term:error", map[string]string{"id": s.id, "error": "log: " + e.Error()})
				}
			}
			runtime.EventsEmit(ctx, "term:output", map[string]string{"id": s.id, "data": base64.StdEncoding.EncodeToString(buf[:n])})
		}
		if err != nil || n == 0 {
			msg := ""
			if err != nil && err != io.EOF {
				msg = err.Error()
			}
			s.disconnect()
			runtime.EventsEmit(ctx, "term:closed", map[string]string{"id": s.id, "error": msg})
			return
		}
	}
}
