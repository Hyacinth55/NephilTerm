package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	defaultKeepAlive  = 30
	defaultFontFamily = "DejaVu Sans Mono"
	appDirName        = "NephilTerm"
)

type Settings struct {
	Language            string            `json:"language"` // ru, en
	Theme               string            `json:"theme"`    // light, dark
	FontFamily          string            `json:"fontFamily"`
	FontSize            int               `json:"fontSize"`
	LogDirectory        string            `json:"logDirectory"`
	LogEnabled          bool              `json:"logEnabled"`
	DefaultKeepAlive    int               `json:"defaultKeepAlive"`
	PanelSide           string            `json:"panelSide"` // left, right
	PanelWidth          int               `json:"panelWidth"`
	LayoutVersion       int               `json:"layoutVersion"`
	PanelCollapsed      bool              `json:"panelCollapsed"`
	ConfirmCloseSession bool              `json:"confirmCloseSession"`
	ConfirmExit         bool              `json:"confirmExit"`
	ConfirmPaste        bool              `json:"confirmPaste"`
	ServerStyle         bool              `json:"serverStyle"`
	ServerColors        bool              `json:"serverColors"`
	ServerBold          bool              `json:"serverBold"`
	TermBackground      string            `json:"termBackground,omitempty"`
	TermForeground      string            `json:"termForeground,omitempty"`
	TermTheme           string            `json:"termTheme"` // dark, light, classic
	Hotkeys             map[string]string `json:"hotkeys,omitempty"`
}

type Folder struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ParentID string `json:"parentId,omitempty"`
}

type Profile struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	AuthType string `json:"authType"` // password, key
	KeyPath  string `json:"keyPath,omitempty"`
	FolderID string `json:"folderId,omitempty"`
}

type ConnectionStore struct {
	Settings Settings  `json:"settings"`
	Folders  []Folder  `json:"folders"`
	Profiles []Profile `json:"profiles"`
}

type Store struct {
	mu         sync.Mutex
	dir        string
	dataPath   string
	store      ConnectionStore
	activeLogs map[*SessionLogger]struct{}
}

func defaultHotkeys() map[string]string {
	return map[string]string{
		"search":    "ctrl+shift+f",
		"newConn":   "ctrl+shift+n",
		"reconnect": "ctrl+shift+r",
		"closeTab":  "ctrl+shift+w",
		"nextTab":   "ctrl+tab",
		"prevTab":   "ctrl+shift+tab",
	}
}

func defaultSettings() Settings {
	return Settings{
		Language:         "ru",
		Theme:            "dark",
		FontFamily:       defaultFontFamily,
		FontSize:         14,
		DefaultKeepAlive: defaultKeepAlive,
		PanelSide:        "right",
		PanelWidth:       280, LayoutVersion: 2,
		TermTheme:           "dark",
		ConfirmCloseSession: true,
		ConfirmExit:         true,
		ConfirmPaste:        true,
		ServerStyle:         true,
		ServerColors:        true,
		ServerBold:          true,
		Hotkeys:             defaultHotkeys(),
	}
}

// Keep English and Russian spellings of a physical shortcut equivalent.
func hotkeyKey(key string) string {
	const russian = "ёйцукенгшщзхъфывапролджэячсмитьбю"
	const latin = "`qwertyuiop[]asdfghjkl;'zxcvbnm,."
	for i, r := range []rune(russian) {
		if key == string(r) {
			return string(latin[i])
		}
	}
	const shifted = "~{}:\"<>"
	const unshifted = "`[];',."
	if len(key) == 1 {
		if i := strings.Index(shifted, key); i >= 0 {
			return string(unshifted[i])
		}
	}
	return key
}

// Compare shortcuts using the same final key and modifier order as the UI.
// Existing custom commands take precedence over newly introduced tab keys.
func hotkeySignature(combo string) string {
	parts := strings.FieldsFunc(strings.ToLower(combo), func(r rune) bool { return r == '+' })
	clean := parts[:0]
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			clean = append(clean, part)
		}
	}
	if len(clean) == 0 {
		return ""
	}
	key := hotkeyKey(clean[len(clean)-1])
	mods := clean[:len(clean)-1]
	signature := ""
	for _, modifier := range []string{"ctrl", "shift", "alt", "meta"} {
		for _, part := range mods {
			if part == modifier {
				signature += modifier + "+"
				break
			}
		}
	}
	return signature + key
}

func (s *Settings) mergeHotkeys() {
	// Keep the supported commands, including deliberately empty or custom
	// shortcuts. Drop the obsolete duplicate and any unknown legacy keys.
	keys := defaultHotkeys()
	for k := range keys {
		if v, ok := s.Hotkeys[k]; ok {
			keys[k] = v
		}
	}
	// Do not introduce defaults which steal existing user-defined shortcuts.
	// Also repair collisions already saved by an earlier release of tab keys.
	used := map[string]bool{
		"ctrl+c": true, "ctrl+v": true, "ctrl+shift+c": true, "ctrl+shift+v": true,
	}
	for _, name := range []string{"search", "newConn", "reconnect", "closeTab"} {
		used[hotkeySignature(keys[name])] = true
	}
	for _, name := range []string{"nextTab", "prevTab"} {
		signature := hotkeySignature(keys[name])
		if signature == "" {
			continue
		}
		if used[signature] {
			keys[name] = ""
		} else {
			used[signature] = true
		}
	}
	s.Hotkeys = keys
}

func normalizeFontFamily(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "mobafont", "mobafanta", "mobafira":
		return defaultFontFamily
	}
	return name
}

func NewStore() (*Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	root := filepath.Join(dir, appDirName)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	s := &Store{
		dir:      root,
		dataPath: filepath.Join(root, "connections.json"),
		store: ConnectionStore{
			Settings: defaultSettings(),
			Folders:  []Folder{},
			Profiles: []Profile{},
		},
	}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

func (s *Store) DataDir() string { return s.dir }

func (s *Store) KnownHostsPath() string {
	return filepath.Join(s.dir, "known_hosts")
}

func (s *Store) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := os.ReadFile(s.dataPath)
	if err != nil {
		return err
	}
	var raw struct {
		Settings Settings `json:"settings"`
		Folders  []Folder `json:"folders"`
		Profiles []struct {
			Profile
			LogEnabled bool `json:"logEnabled"`
		} `json:"profiles"`
	}
	// Missing confirmation settings in older versions default to enabled.
	raw.Settings.DefaultKeepAlive = defaultKeepAlive
	raw.Settings.ConfirmCloseSession = true
	raw.Settings.ConfirmExit = true
	raw.Settings.ConfirmPaste = true
	raw.Settings.ServerStyle = true
	raw.Settings.ServerColors = true
	raw.Settings.ServerBold = true
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	s.store.Settings = raw.Settings
	if s.store.Settings.LayoutVersion == 0 {
		for k, v := range defaultHotkeys() {
			if s.store.Settings.Hotkeys[k] == strings.Replace(v, "shift+", "", 1) {
				s.store.Settings.Hotkeys[k] = v
			}
		}
		s.store.Settings.LayoutVersion = 1
	}
	if s.store.Settings.LayoutVersion < 2 {
		s.store.Settings.LayoutVersion = 2
		s.store.Settings.PanelCollapsed = false
	}
	if s.store.Settings.PanelWidth < 220 || s.store.Settings.PanelWidth > 520 {
		s.store.Settings.PanelWidth = 280
	}

	s.store.Settings.FontFamily = normalizeFontFamily(s.store.Settings.FontFamily)
	if s.store.Settings.FontSize < 10 || s.store.Settings.FontSize > 28 {
		s.store.Settings.FontSize = 14
	}
	if s.store.Settings.Language != "en" {
		s.store.Settings.Language = "ru"
	}
	if s.store.Settings.DefaultKeepAlive < 0 || s.store.Settings.DefaultKeepAlive > 86400 {
		s.store.Settings.DefaultKeepAlive = defaultKeepAlive
	}
	s.store.Folders = raw.Folders
	s.store.Profiles = make([]Profile, 0, len(raw.Profiles))
	for _, rp := range raw.Profiles {
		if rp.LogEnabled && !s.store.Settings.LogEnabled {
			s.store.Settings.LogEnabled = true
		}
		s.store.Profiles = append(s.store.Profiles, rp.Profile)
	}
	s.store.Settings.mergeHotkeys()
	return nil
}

// Save entire configuration before changing the in-memory state.
func (s *Store) save(next ConnectionStore) error {
	b, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(s.dataPath, b)
}
func atomicWrite(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".nephilterm-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func (s *Store) GetSnapshot() ConnectionStore {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.store
	out.Folders = append([]Folder{}, out.Folders...)
	out.Profiles = append([]Profile{}, out.Profiles...)
	out.Settings.Hotkeys = map[string]string{}
	for k, v := range s.store.Settings.Hotkeys {
		out.Settings.Hotkeys[k] = v
	}
	return out
}
func (s *Store) UpdateSettings(settings Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if settings.DefaultKeepAlive < 0 || settings.DefaultKeepAlive > 86400 {
		return fmt.Errorf("invalid KeepAlive interval")
	}
	if settings.FontSize < 10 || settings.FontSize > 28 {
		return fmt.Errorf("invalid font size")
	}
	settings.FontFamily = normalizeFontFamily(settings.FontFamily)
	settings.mergeHotkeys()
	next := s.store
	next.Settings = settings
	if err := s.save(next); err != nil {
		return err
	}
	s.store = next
	// A successful disable closes every log before returning to the UI.
	// Opening a log uses this same lock, so even an in-flight connection
	// cannot open an old-settings log after the switch has been saved.
	if !settings.LogEnabled {
		for l := range s.activeLogs {
			_ = l.closeFile()
			delete(s.activeLogs, l)
		}
	}
	return nil
}
func (s *Store) SetProfiles(folders []Folder, profiles []Profile) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := validateFolders(folders, profiles); err != nil {
		return err
	}
	next := s.store
	next.Folders = append([]Folder{}, folders...)
	next.Profiles = append([]Profile{}, profiles...)
	if err := s.save(next); err != nil {
		return err
	}
	s.store = next
	return nil
}
func validateFolders(folders []Folder, profiles []Profile) error {
	byID := map[string]Folder{}
	for _, f := range folders {
		if f.ID == "" || strings.TrimSpace(f.Name) == "" {
			return fmt.Errorf("invalid folder")
		}
		if _, ok := byID[f.ID]; ok {
			return fmt.Errorf("duplicate folder ID: %s", f.ID)
		}
		byID[f.ID] = f
	}
	for _, f := range folders {
		seen := map[string]bool{f.ID: true}
		for id := f.ParentID; id != ""; {
			parent, ok := byID[id]
			if !ok || seen[id] {
				return fmt.Errorf("invalid folder hierarchy: %s", f.Name)
			}
			seen[id] = true
			id = parent.ParentID
		}
	}
	seen := map[string]bool{}
	for _, p := range profiles {
		if err := ValidateProfile(p); err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		if p.ID == "" || seen[p.ID] {
			return fmt.Errorf("invalid or duplicate profile ID")
		}
		seen[p.ID] = true
		if p.FolderID != "" {
			if _, ok := byID[p.FolderID]; !ok {
				return fmt.Errorf("unknown folder for %s", p.Name)
			}
		}
	}
	return nil
}

func (s *Store) ProfileByID(id string) (Profile, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.store.Profiles {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
