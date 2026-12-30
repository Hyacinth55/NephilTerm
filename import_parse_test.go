package main

import (
	"fmt"
	"golang.org/x/text/encoding/charmap"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestParseImportJSON(t *testing.T) {
	data := []byte(`{
  "folders": [{ "id": "f1", "name": "Lab" }],
  "profiles": [
    {
      "id": "p1",
      "name": "test-json",
      "host": "10.0.0.1",
      "port": 22,
      "username": "root",
      "authType": "password"
    }
  ]
}`)
	b, format, err := ParseImportFile("x.json", data)
	if err != nil || format != importFmtJSON {
		t.Fatalf("json: %v format=%s", err, format)
	}
	if len(b.Profiles) != 1 || b.Profiles[0].Host != "10.0.0.1" {
		t.Fatalf("profiles: %+v", b.Profiles)
	}
}

func TestParseImportPuTTY(t *testing.T) {
	data := []byte(`Windows Registry Editor Version 5.00

[HKEY_CURRENT_USER\Software\SimonTatham\PuTTY\Sessions\my%20server]
"HostName"="putty.example.com"
"PortNumber"=dword:00000016
"UserName"="admin"
"Protocol"="ssh"`)
	b, format, err := ParseImportFile("sessions.reg", data)
	if err != nil || format != importFmtPuTTY {
		t.Fatalf("putty: %v format=%s", err, format)
	}
	if len(b.Profiles) != 1 {
		t.Fatalf("want 1 profile, got %d", len(b.Profiles))
	}
	p := b.Profiles[0]
	if p.Host != "putty.example.com" || p.Port != 22 || p.Username != "admin" {
		t.Fatalf("profile: %+v", p)
	}
}

func TestParseImportMoba(t *testing.T) {
	data := []byte(`[Bookmarks]
Subrep=1 VPS Home
Rep=#109#0%192.168.1.50%22%deploy%#-1#22##0#,#109#0%192.168.1.50%22%deploy%#-1#22##0#`)
	b, format, err := ParseImportFile("MobaXterm.ini", data)
	if err != nil || format != importFmtMoba {
		t.Fatalf("moba: %v format=%s", err, format)
	}
	if len(b.Profiles) < 1 {
		t.Fatalf("want profiles, got %d", len(b.Profiles))
	}
}

func TestApplyImportAppendSkip(t *testing.T) {
	store := testStore(t)
	if err := store.SetProfiles(nil, []Profile{{
		ID: "1", Name: "x", Host: "h", Port: 22, Username: "u", AuthType: "password",
	}}); err != nil {
		t.Fatal(err)
	}
	in := ExportBundle{Profiles: []Profile{{
		Name: "x2", Host: "h", Port: 22, Username: "u", AuthType: "password",
	}}}
	res, err := ApplyImport(store, in, importFmtJSON, false, DupPolicySkip)
	if err != nil {
		t.Fatal(err)
	}
	if res.ProfilesSkipped != 1 || res.ProfilesAdded != 0 {
		t.Fatalf("skip: %+v", res)
	}
}

func testStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	return &Store{dir: dir, dataPath: filepath.Join(dir, "connections.json"), store: ConnectionStore{Settings: defaultSettings()}}
}
func TestMobaNestedFoldersAndNames(t *testing.T) {
	input := `[Bookmarks]
SubRep=
Home=#109#0%host%22%tester%
[Bookmarks_1]
SubRep=Production
Server A=#109#0%a%2222%root%
Server B=#109#0%b%22%root%
[Bookmarks_2]
SubRep=Production\Europe
Europe A=#109#0%a%2222%root%
[Other]
Fake=#109#0%fake%22%root%
`
	b, _, err := ParseImportFile("Moba.ini", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Folders) != 2 || len(b.Profiles) != 4 {
		t.Fatalf("%+v", b)
	}
	if b.Profiles[1].Name != "Server A" || b.Profiles[2].Name != "Server B" || b.Profiles[3].Name != "Europe A" || b.Profiles[3].FolderID != b.Folders[1].ID || b.Folders[1].ParentID != b.Folders[0].ID {
		t.Fatalf("%+v", b)
	}
	st := testStore(t)
	r, err := ApplyImport(st, b, importFmtMoba, true, DupPolicySkip)
	if err != nil {
		t.Fatal(err)
	}
	if r.ProfilesAdded != 4 || r.FoldersAdded != 2 {
		t.Fatalf("%+v", r)
	}
	r, err = ApplyImport(st, b, importFmtMoba, false, DupPolicySkip)
	if err != nil {
		t.Fatal(err)
	}
	if r.ProfilesSkipped != 4 || r.FoldersAdded != 0 {
		t.Fatalf("%+v", r)
	}
	if err := st.load(); err != nil {
		t.Fatal(err)
	}
	copy := st.GetSnapshot()
	if len(copy.Profiles) != 4 || len(copy.Folders) != 2 {
		t.Fatal(copy)
	}
}
func TestImportInvalidFolderIsNonDestructive(t *testing.T) {
	st := testStore(t)
	p := Profile{ID: "old", Name: "existing", Host: "host", Port: 22, Username: "u", AuthType: "password"}
	if err := st.SetProfiles(nil, []Profile{p}); err != nil {
		t.Fatal(err)
	}
	b := ExportBundle{Folders: []Folder{{ID: "f", Name: "broken", ParentID: "f"}}, Profiles: []Profile{{ID: "p", Name: "new", Host: "remote", Port: 22, AuthType: "password", FolderID: "f"}}}
	if _, err := ApplyImport(st, b, importFmtJSON, true, DupPolicyOverwrite); err == nil {
		t.Fatal("cycle accepted")
	}
	if st.GetSnapshot().Profiles[0].ID != "old" {
		t.Fatal("existing data changed")
	}
}

func TestAppendPreservesIncomingBookmarks(t *testing.T) {
	st := testStore(t)
	b := ExportBundle{Folders: []Folder{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}, Profiles: []Profile{
		{ID: "p1", Name: "one", Host: "h", Port: 22, Username: "u", AuthType: "password", FolderID: "a"},
		{ID: "p2", Name: "two", Host: "h", Port: 22, Username: "u", AuthType: "password", FolderID: "b"},
	}}
	r, e := ApplyImport(st, b, importFmtMoba, false, DupPolicySkip)
	if e != nil || r.ProfilesAdded != 2 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestImportOverwriteReusesFolderAndProfileID(t *testing.T) {
	st := testStore(t)
	a := ExportBundle{Folders: []Folder{{ID: "a", Name: "Production"}}, Profiles: []Profile{{ID: "p", Name: "old", Host: "srv", Port: 22, Username: "u", AuthType: "password", FolderID: "a"}}}
	if _, e := ApplyImport(st, a, importFmtJSON, true, DupPolicySkip); e != nil {
		t.Fatal(e)
	}
	old := st.GetSnapshot()
	a.Folders[0].ID = "newfolder"
	a.Profiles[0].FolderID = "newfolder"
	a.Profiles[0].Name = "new"
	r, e := ApplyImport(st, a, importFmtJSON, false, DupPolicyOverwrite)
	if e != nil || r.ProfilesUpdated != 1 || r.FoldersAdded != 0 {
		t.Fatalf("%+v %v", r, e)
	}
	cur := st.GetSnapshot()
	if cur.Profiles[0].ID != old.Profiles[0].ID || cur.Profiles[0].FolderID != old.Folders[0].ID || cur.Profiles[0].Name != "new" {
		t.Fatal(cur)
	}
}
func TestImportUTF8BOM(t *testing.T) {
	data := append([]byte{0xef, 0xbb, 0xbf}, []byte("[Bookmarks]\nServer=#109#0%host%22%user%")...)
	b, _, e := ParseImportFile("x.ini", data)
	if e != nil || len(b.Profiles) != 1 {
		t.Fatalf("%+v %v", b, e)
	}
}

func TestCyrillicMobaImport(t *testing.T) {
	text := `[Bookmarks_1]
SubRep=1 Серверы\Основные
Германия=#109#0%host%22%root%
`
	data, e := charmap.Windows1251.NewEncoder().Bytes([]byte(text))
	if e != nil {
		t.Fatal(e)
	}
	b, _, e := ParseImportFile("x.ini", data)
	if e != nil || len(b.Folders) != 2 || b.Folders[0].Name != "1 Серверы" || b.Profiles[0].Name != "Германия" {
		t.Fatalf("%+v %v", b, e)
	}
}

func TestMobaImportPrivateKeyAndPassword(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	// Same complete field layout as the user's export, with all identifying data replaced.
	data := `[Bookmarks_3]
SubRep=Test folder
ImgNum=41
Example key=#109#0%server.example%7299%tester%%-1%-1%%%%%0%-1%0%_ProfileDir_\Документы\Ключи\example.ppk%%-1%0%0%0%%1080%%0%0%1%%0%%%%0%-1%-1%0%%%0%#MobaFont%12%0%0%-1%15%236,236,236%30,30,30%180,180,192%0%-1%0%%xterm%-1%0%_Std_Colors_0_%80%24%0%1%-1%cd log%%0%0%-1%0%#0# #-1
Example password=#109#0%server.example%7299%tester%%-1%-1%%%%%0%0%0%%%0%0%0%0%%1080%%0%0%0%%0%%%%0%-1%-1%0#MobaFont%12%0%0%-1%15%236,236,236%30,30,30%180,180,192%0%-1%0%%xterm%-1%0%_Std_Colors_0_%80%24%0%1%-1%<none>%%0%0%-1%0%#0# #-1`
	b, format, e := ParseImportFile("example.mxtsessions", []byte(data))
	if e != nil || format != importFmtMoba || len(b.Profiles) != 2 {
		t.Fatalf("%+v %v", b, e)
	}
	key, pass := b.Profiles[0], b.Profiles[1]
	want := filepath.Join(home, "Документы", "Ключи", "example.ppk")
	if key.AuthType != "key" || key.KeyPath != want || key.Host != "server.example" || key.Port != 7299 || key.Username != "tester" {
		t.Fatalf("key profile: %+v", key)
	}
	if pass.AuthType != "password" || pass.KeyPath != "" {
		t.Fatalf("password profile: %+v", pass)
	}
	st := testStore(t)
	old := b
	old.Profiles = append([]Profile{}, b.Profiles...)
	old.Profiles[0].AuthType = "password"
	old.Profiles[0].KeyPath = ""
	if _, e = ApplyImport(st, old, format, true, DupPolicySkip); e != nil {
		t.Fatal(e)
	}
	before := st.GetSnapshot()
	r, e := ApplyImport(st, b, format, false, DupPolicyOverwrite)
	if e != nil || r.ProfilesUpdated != 2 {
		t.Fatalf("reimport: %+v %v", r, e)
	}
	after := st.GetSnapshot()
	if len(after.Profiles) != 2 || after.Profiles[0].ID != before.Profiles[0].ID || after.Profiles[1].ID != before.Profiles[1].ID || after.Profiles[0].AuthType != "key" || after.Profiles[1].AuthType != "password" {
		t.Fatal(after.Profiles)
	}
}

func TestConfirmationSettingsMigrationAndColorPersistence(t *testing.T) {
	st := testStore(t)
	if got := st.GetSnapshot().Settings; !got.ConfirmCloseSession || !got.ConfirmExit {
		t.Fatalf("new installs must confirm both: %+v", got)
	}
	legacy := []byte(`{"settings":{"language":"ru","fontSize":14,"defaultKeepAlive":30,"termTheme":"classic"},"folders":[],"profiles":[]}`)
	if err := os.WriteFile(st.dataPath, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	if err := st.load(); err != nil {
		t.Fatal(err)
	}
	s := st.GetSnapshot().Settings
	if !s.ConfirmCloseSession || !s.ConfirmExit || s.TermTheme != "classic" || s.TermBackground != "" || s.TermForeground != "" {
		t.Fatalf("legacy migration must preserve scheme and enable confirmation: %+v", s)
	}
	for _, values := range []struct{ session, exit bool }{{false, true}, {true, false}, {false, false}, {true, true}} {
		s.ConfirmCloseSession, s.ConfirmExit = values.session, values.exit
		s.TermBackground, s.TermForeground = "navy", "amber"
		if err := st.UpdateSettings(s); err != nil {
			t.Fatal(err)
		}
		if err := st.load(); err != nil {
			t.Fatal(err)
		}
		got := st.GetSnapshot().Settings
		if got.ConfirmCloseSession != values.session || got.ConfirmExit != values.exit || got.TermBackground != "navy" || got.TermForeground != "amber" {
			t.Fatalf("settings did not round-trip: %+v", got)
		}
	}
}

func TestServerFormattingSettingsMigration(t *testing.T) {
	st := testStore(t)
	s := st.GetSnapshot().Settings
	if !s.ServerStyle || !s.ServerColors || !s.ServerBold {
		t.Fatal("formatting must default to enabled")
	}
	legacy := []byte(`{"settings":{"logEnabled":true,"logMode":"transcript","fontSize":14,"defaultKeepAlive":30},"profiles":[],"folders":[]}`)
	if err := os.WriteFile(st.dataPath, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	if err := st.load(); err != nil {
		t.Fatal(err)
	}
	s = st.GetSnapshot().Settings
	if !s.ServerStyle || !s.ServerColors || !s.ServerBold || !s.LogEnabled {
		t.Fatalf("legacy migration: %+v", s)
	}
	s.ServerStyle = false
	s.ServerBold = false
	s.ServerColors = true
	if err := st.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	if err := st.load(); err != nil {
		t.Fatal(err)
	}
	s = st.GetSnapshot().Settings
	if s.ServerStyle || s.ServerBold || !s.ServerColors || !s.LogEnabled {
		t.Fatalf("wrong persisted settings: %+v", s)
	}
	b, err := os.ReadFile(st.dataPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "\"logMode\"") {
		t.Fatal("obsolete log mode saved")
	}
}

func TestGlobalKeepAliveSettingsMigration(t *testing.T) {
	st := testStore(t)
	if got := st.GetSnapshot().Settings.DefaultKeepAlive; got != 30 {
		t.Fatalf("new install default: %d", got)
	}
	for _, tc := range []struct {
		settings string
		want     int
	}{{`{"fontSize":14}`, 30}, {`{"fontSize":14,"defaultKeepAlive":0}`, 0}, {`{"fontSize":14,"defaultKeepAlive":6}`, 6}, {`{"fontSize":14,"defaultKeepAlive":-1}`, 30}} {
		data := `{"settings":` + tc.settings + `,"folders":[],"profiles":[{"id":"test","name":"Server","host":"localhost","port":22,"username":"tester","authType":"password","keepAlive":60}]}`
		if err := os.WriteFile(st.dataPath, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if err := st.load(); err != nil {
			t.Fatal(err)
		}
		s := st.GetSnapshot()
		if s.Settings.DefaultKeepAlive != tc.want || len(s.Profiles) != 1 {
			t.Fatalf("bad migration: %+v", s)
		}
		if err := st.UpdateSettings(s.Settings); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(st.dataPath)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "\"keepAlive\"") {
			t.Fatal("obsolete personal interval persisted")
		}
	}
	settings := st.GetSnapshot().Settings
	for _, n := range []int{0, 1, 6, 86400} {
		settings.DefaultKeepAlive = n
		if err := st.UpdateSettings(settings); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []int{-1, 86401} {
		settings.DefaultKeepAlive = n
		if err := st.UpdateSettings(settings); err == nil {
			t.Fatalf("invalid value %d accepted", n)
		}
	}
}

func TestFontAndShortcutMigration(t *testing.T) {
	st := testStore(t)
	s := st.GetSnapshot().Settings
	if s.FontFamily != defaultFontFamily || len(s.Hotkeys) != 6 {
		t.Fatalf("defaults: %+v", s)
	}
	for _, tc := range []struct{ font, want string }{
		{"", defaultFontFamily}, {"MobaFont", defaultFontFamily}, {"MobaFanta", defaultFontFamily}, {"MobaFira", defaultFontFamily}, {"Consolas", "Consolas"}, {"JetBrains Mono", "JetBrains Mono"},
	} {
		t.Run(tc.font, func(t *testing.T) {
			legacy := fmt.Sprintf(`{"settings":{"layoutVersion":2,"fontFamily":%q,"fontSize":14,"defaultKeepAlive":0,"hotkeys":{"search":"ctrl+alt+f","newConn":"","reconnect":"ctrl+shift+r","closeTab":"ctrl+shift+w","focusPanel":"ctrl+shift+b"}},"profiles":[],"folders":[]}`, tc.font)
			if err := os.WriteFile(st.dataPath, []byte(legacy), 0600); err != nil {
				t.Fatal(err)
			}
			if err := st.load(); err != nil {
				t.Fatal(err)
			}
			s := st.GetSnapshot().Settings
			if s.FontFamily != tc.want || len(s.Hotkeys) != 6 || s.Hotkeys["search"] != "ctrl+alt+f" || s.Hotkeys["newConn"] != "" || s.Hotkeys["nextTab"] != "ctrl+tab" || s.Hotkeys["prevTab"] != "ctrl+shift+tab" {
				t.Fatalf("migration: %+v", s)
			}
			if _, ok := s.Hotkeys["focusPanel"]; ok {
				t.Fatal("obsolete shortcut remains")
			}
			s.Hotkeys["focusPanel"] = "ctrl+shift+b"
			s.Hotkeys["nextTab"] = "alt+arrowright"
			s.Hotkeys["prevTab"] = ""
			if err := st.UpdateSettings(s); err != nil {
				t.Fatal(err)
			}
			if err := st.load(); err != nil {
				t.Fatal(err)
			}
			if s = st.GetSnapshot().Settings; s.FontFamily != tc.want || len(s.Hotkeys) != 6 || s.Hotkeys["search"] != "ctrl+alt+f" || s.Hotkeys["newConn"] != "" || s.Hotkeys["nextTab"] != "alt+arrowright" || s.Hotkeys["prevTab"] != "" {
				t.Fatalf("save: %+v", s)
			}
			raw, err := os.ReadFile(st.dataPath)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(raw), "\"focusPanel\"") {
				t.Fatal("obsolete shortcut persisted")
			}
		})
	}
}

func TestTabShortcutCollisionMigration(t *testing.T) {
	st := testStore(t)
	legacy := `{"settings":{"layoutVersion":2,"fontSize":14,"defaultKeepAlive":0,"hotkeys":{"search":" CTRL + TAB ","newConn":"Shift + Ctrl + Tab","reconnect":"ctrl+shift+r","closeTab":"ctrl+shift+w"}},"profiles":[],"folders":[]}`
	if err := os.WriteFile(st.dataPath, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	if err := st.load(); err != nil {
		t.Fatal(err)
	}
	s := st.GetSnapshot().Settings
	if s.Hotkeys["search"] != " CTRL + TAB " || s.Hotkeys["newConn"] != "Shift + Ctrl + Tab" || s.Hotkeys["nextTab"] != "" || s.Hotkeys["prevTab"] != "" {
		t.Fatalf("legacy shortcuts not preserved: %+v", s.Hotkeys)
	}
	s.Hotkeys["nextTab"] = "alt+arrowright"
	s.Hotkeys["prevTab"] = "ALT + ArrowRight"
	if err := st.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	if err := st.load(); err != nil {
		t.Fatal(err)
	}
	s = st.GetSnapshot().Settings
	if s.Hotkeys["nextTab"] != "alt+arrowright" || s.Hotkeys["prevTab"] != "" || s.Hotkeys["search"] != " CTRL + TAB " {
		t.Fatalf("duplicate tab shortcut: %+v", s.Hotkeys)
	}
	s.Hotkeys["prevTab"] = "shift+ctrl+v"
	if err := st.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	if st.GetSnapshot().Settings.Hotkeys["prevTab"] != "" {
		t.Fatal("terminal clipboard shortcut was stolen")
	}
}

func TestHotkeyLayoutSignature(t *testing.T) {
	for _, pair := range [][2]string{
		{"Ctrl+Shift+А", "ctrl+shift+f"},
		{"Shift+Ctrl+Т", "ctrl+shift+n"},
		{"Ctrl+Shift+К", "ctrl+shift+r"},
		{"Ctrl+Shift+Ц", "ctrl+shift+w"},
		{"Ctrl+Shift+М", "ctrl+shift+v"},
		{"Ctrl+Shift+Х", "ctrl+shift+{"},
		{"Ctrl+Э", "ctrl+'"},
		{"Ctrl+Tab", "ctrl+tab"},
	} {
		if hotkeySignature(pair[0]) != hotkeySignature(pair[1]) {
			t.Errorf("different signatures for %q and %q", pair[0], pair[1])
		}
	}
	s := defaultSettings()
	s.Hotkeys["nextTab"] = "Ctrl+Shift+А"
	s.Hotkeys["prevTab"] = "Ctrl+Shift+М"
	s.mergeHotkeys()
	if s.Hotkeys["nextTab"] != "" || s.Hotkeys["prevTab"] != "" || s.Hotkeys["search"] != "ctrl+shift+f" {
		t.Fatalf("layout alias conflicts not prevented: %+v", s.Hotkeys)
	}
}

func TestPasteConfirmationMigration(t *testing.T) {
	st := testStore(t)
	if !st.GetSnapshot().Settings.ConfirmPaste {
		t.Fatal("paste confirmation default must be on")
	}
	legacy := []byte(`{"settings":{"layoutVersion":2,"fontSize":14,"defaultKeepAlive":0,"confirmExit":false},"profiles":[],"folders":[]}`)
	if err := os.WriteFile(st.dataPath, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	if err := st.load(); err != nil {
		t.Fatal(err)
	}
	s := st.GetSnapshot().Settings
	if !s.ConfirmPaste || s.ConfirmExit {
		t.Fatalf("legacy migration: %+v", s)
	}
	s.ConfirmPaste = false
	if err := st.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	if err := st.load(); err != nil {
		t.Fatal(err)
	}
	if st.GetSnapshot().Settings.ConfirmPaste {
		t.Fatal("disabled preference lost")
	}
}

func TestJSONImportRejectsUnrelatedAndMalformedDocuments(t *testing.T) {
	for _, data := range []string{
		`{}`, `null`, `[]`, `{"other":[]}`, `{"folders":[]}`, `{"profiles":[]}`,
		`{"folders":null,"profiles":[]}`, `{"folders":[],"profiles":null}`,
		`{"folders":{},"profiles":[]}`, `{"folders":[],"profiles":{}}`,
		`{"folders":[],"profiles":[],"unrelated":1}`,
		`{"folders":[],"profiles":[{}]}`,
	} {
		if _, _, err := ParseImportFile("other.json", []byte(data)); err == nil {
			t.Errorf("unexpectedly accepted %s", data)
		}
	}
	st := testStore(t)
	export, err := ExportConnections(st)
	if err != nil {
		t.Fatal(err)
	}
	bundle, format, err := ParseImportFile("empty.json", []byte(export))
	if err != nil || format != importFmtJSON || len(bundle.Profiles) != 0 || len(bundle.Folders) != 0 {
		t.Fatalf("valid empty export must parse: %+v %s %v", bundle, format, err)
	}
}

func TestImportReplacementRequiresCurrentConfirmation(t *testing.T) {
	st := testStore(t)
	old := Profile{ID: "old", Name: "Old server", Host: "old.example", Port: 22, Username: "tester", AuthType: "password"}
	if err := st.SetProfiles(nil, []Profile{old}); err != nil {
		t.Fatal(err)
	}
	sec, err := NewSecretStore(st.DataDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = sec.Set(old.ID, "test-password"); err != nil {
		t.Fatal(err)
	}
	a := NewApp()
	a.store, a.secret, a.ssh = st, sec, NewSSHManager(st, sec)
	path := filepath.Join(st.DataDir(), "import.json")
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	stillOld := func() {
		t.Helper()
		snap := st.GetSnapshot()
		if len(snap.Profiles) != 1 || snap.Profiles[0].ID != old.ID {
			t.Fatalf("existing profile changed: %+v", snap)
		}
		pass, err := sec.Get(old.ID)
		if err != nil || pass != "test-password" {
			t.Fatalf("saved credential changed: %v", err)
		}
	}
	write(`{}`)
	if _, err = a.PreviewImportPath(path, false); err == nil {
		t.Fatal("unrelated JSON preview accepted")
	}
	stillOld()
	const empty = `{"folders":[],"profiles":[]}`
	write(empty)
	if _, err := a.ImportFromPath(path, true, DupPolicySkip); err == nil {
		t.Fatal("legacy replacement accepted without confirmation")
	}
	if _, err := a.ImportConfirmedReplacement(path, ""); err == nil {
		t.Fatal("replacement accepted without confirmation")
	}
	if err := a.ImportConnectionsJSON(empty, false); err == nil {
		t.Fatal("legacy JSON replacement accepted without confirmation")
	}
	if err := a.ImportConnectionsDialog(false); err == nil {
		t.Fatal("legacy replacement dialog accepted without confirmation")
	}
	preview, err := a.PreviewImportPath(path, false)
	if err != nil || preview.ExistingProfileCount != 1 || preview.ProfileCount != 0 || preview.Confirmation == "" {
		t.Fatalf("empty preview: %+v %v", preview, err)
	}
	stillOld() // cancellation leaves the preview unused and changes neither store nor credentials.
	write(empty + "\n")
	if _, err = a.ImportConfirmedReplacement(path, preview.Confirmation); err == nil || !strings.Contains(err.Error(), "IMPORT_PREVIEW_CHANGED") {
		t.Fatalf("changed file accepted: %v", err)
	}
	stillOld()
	write(empty)
	old.Name = "Changed after preview"
	if err = st.SetProfiles(nil, []Profile{old}); err != nil {
		t.Fatal(err)
	}
	if _, err = a.ImportConfirmedReplacement(path, preview.Confirmation); err == nil || !strings.Contains(err.Error(), "IMPORT_PREVIEW_CHANGED") {
		t.Fatalf("changed list accepted: %v", err)
	}
	stillOld()
	preview, err = a.PreviewImportPath(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.ImportConfirmedReplacement(path, preview.Confirmation); err != nil {
		t.Fatal(err)
	}
	if len(st.GetSnapshot().Profiles) != 0 {
		t.Fatal("confirmed valid empty export did not replace list")
	}
	if runtime.GOOS == "windows" {
		// Native Windows tests use the real DPAPI store. The Linux-only
		// test double does not implement credential reconciliation.
		if pass, err := sec.Get(old.ID); err != nil || pass != "" {
			t.Fatalf("confirmed replacement did not remove the old credential: %v", err)
		}
	}
	if _, err = a.ImportConfirmedReplacement(path, preview.Confirmation); err == nil {
		t.Fatal("stale replacement confirmation accepted")
	}
}

func TestImportReplacementConfirmationForMobaAndPuTTY(t *testing.T) {
	for _, fixture := range []struct{ name, raw, format string }{
		{"session.mxtsessions", "[Bookmarks]\nServer=#109#0%host%22%tester%", importFmtMoba},
		{"sessions.reg", `Windows Registry Editor Version 5.00
[HKEY_CURRENT_USER\Software\SimonTatham\PuTTY\Sessions\Server]
"HostName"="host"
"PortNumber"=dword:00000016
"UserName"="tester"
"Protocol"="ssh"`, importFmtPuTTY},
	} {
		t.Run(fixture.format, func(t *testing.T) {
			st := testStore(t)
			sec, err := NewSecretStore(st.DataDir())
			if err != nil {
				t.Fatal(err)
			}
			a := NewApp()
			a.store, a.secret, a.ssh = st, sec, NewSSHManager(st, sec)
			path := filepath.Join(st.DataDir(), fixture.name)
			if err = os.WriteFile(path, []byte(fixture.raw), 0600); err != nil {
				t.Fatal(err)
			}
			preview, err := a.PreviewImportPath(path, false)
			if err != nil || preview.Format != fixture.format || preview.ProfileCount != 1 || preview.ExistingProfileCount != 0 {
				t.Fatalf("preview: %+v %v", preview, err)
			}
			if len(st.GetSnapshot().Profiles) != 0 {
				t.Fatal("preview mutated list")
			}
			if _, err = a.ImportConfirmedReplacement(path, preview.Confirmation); err != nil {
				t.Fatal(err)
			}
			if len(st.GetSnapshot().Profiles) != 1 || st.GetSnapshot().Profiles[0].Name != "Server" {
				t.Fatal(st.GetSnapshot())
			}
		})
	}
}
