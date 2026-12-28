package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"golang.org/x/text/encoding/charmap"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	importFmtJSON  = "nephilterm"
	importFmtPuTTY = "putty"
	importFmtMoba  = "moba"
)

var mobaSSHLine = regexp.MustCompile(`#\d+#0%([^%]+)%(\d+)%([^%]*)%`)

func ParseImportFile(path string, data []byte) (ExportBundle, string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	text := decodeImportText(data)
	trim := strings.TrimSpace(text)
	if ext == ".json" || strings.HasPrefix(trim, "{") {
		b, err := parseNephilTermJSON(trim)
		return b, importFmtJSON, err
	}
	if ext == ".reg" || strings.Contains(trim, `SimonTatham\PuTTY\Sessions`) {
		b, err := parsePuTTYReg(trim)
		return b, importFmtPuTTY, err
	}
	if ext == ".ini" || ext == ".mxtsessions" || strings.Contains(strings.ToLower(trim), "[bookmarks") || mobaSSHLine.MatchString(trim) {
		b, err := parseMobaIni(trim)
		return b, importFmtMoba, err
	}
	b, err := parseNephilTermJSON(trim)
	if err == nil && len(b.Profiles) > 0 {
		return b, importFmtJSON, nil
	}
	return ExportBundle{}, "", fmt.Errorf("unsupported import file format")
}

func decodeImportText(data []byte) string {
	if len(data) >= 2 && ((data[0] == 0xff && data[1] == 0xfe) || (data[0] == 0xfe && data[1] == 0xff)) {
		le := data[0] == 0xff
		u16 := make([]uint16, 0, len(data)/2)
		for i := 2; i+1 < len(data); i += 2 {
			if le {
				u16 = append(u16, uint16(data[i])|uint16(data[i+1])<<8)
			} else {
				u16 = append(u16, uint16(data[i+1])|uint16(data[i])<<8)
			}
		}
		return string(utf16.Decode(u16))
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if utf8.Valid(data) {
		return string(data)
	}
	// Old Windows exports may use ANSI; Russian UI exports use Windows-1251.
	decoded, err := charmap.Windows1251.NewDecoder().Bytes(data)
	if err == nil {
		return string(decoded)
	}
	return string(data)
}

func parseNephilTermJSON(text string) (ExportBundle, error) {
	// The exported object always contains both arrays, even when empty. An
	// unrelated JSON document must never be treated as an empty server list.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &fields); err != nil {
		return ExportBundle{}, fmt.Errorf("NEPHILTERM_JSON_FORMAT: %w", err)
	}
	if len(fields) != 2 || fields["folders"] == nil || fields["profiles"] == nil {
		return ExportBundle{}, fmt.Errorf("NEPHILTERM_JSON_FORMAT: expected folders and profiles arrays")
	}
	var bundle ExportBundle
	if err := json.Unmarshal(fields["folders"], &bundle.Folders); err != nil {
		return ExportBundle{}, fmt.Errorf("NEPHILTERM_JSON_FORMAT: folders: %w", err)
	}
	if err := json.Unmarshal(fields["profiles"], &bundle.Profiles); err != nil {
		return ExportBundle{}, fmt.Errorf("NEPHILTERM_JSON_FORMAT: profiles: %w", err)
	}
	if bundle.Folders == nil || bundle.Profiles == nil {
		return ExportBundle{}, fmt.Errorf("NEPHILTERM_JSON_FORMAT: folders and profiles must be arrays, not null")
	}
	normalizeImportBundle(&bundle)
	if err := validateFolders(bundle.Folders, bundle.Profiles); err != nil {
		return ExportBundle{}, fmt.Errorf("NEPHILTERM_JSON_FORMAT: %w", err)
	}
	return bundle, nil
}

func parsePuTTYReg(text string) (ExportBundle, error) {
	prefix := `\Software\SimonTatham\PuTTY\Sessions\`
	var bundle ExportBundle
	lines := strings.Split(text, "\n")
	var sessionName string
	kv := map[string]string{}

	flush := func() {
		if sessionName == "" || strings.EqualFold(sessionName, "Default%20Settings") {
			return
		}
		host := kv["HostName"]
		if host == "" {
			return
		}
		proto := strings.ToLower(kv["Protocol"])
		if proto != "" && proto != "ssh" {
			return
		}
		port := 22
		if p := kv["PortNumber"]; p != "" {
			port = parsePuTTYPort(p)
		}
		name, _ := url.PathUnescape(sessionName)
		name = strings.ReplaceAll(name, "%20", " ")
		if name == "" {
			name = host
		}
		prof := Profile{
			ID:       newID(),
			Name:     name,
			Host:     host,
			Port:     port,
			Username: kv["UserName"],
			AuthType: "password",
		}
		if k := strings.TrimSpace(kv["PublicKeyFile"]); k != "" {
			prof.AuthType = "key"
			prof.KeyPath = k
		}
		bundle.Profiles = append(bundle.Profiles, prof)
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			flush()
			kv = map[string]string{}
			section := line[1 : len(line)-1]
			if i := strings.Index(section, prefix); i >= 0 {
				sessionName = section[i+len(prefix):]
			} else if strings.Contains(section, `PuTTY\Sessions\`) {
				sessionName = section[strings.LastIndex(section, `\Sessions\`)+len(`\Sessions\`):]
			} else {
				sessionName = ""
			}
			continue
		}
		if key, val, ok := parseRegKV(line); ok {
			kv[key] = val
		}
	}
	flush()
	normalizeImportBundle(&bundle)
	if len(bundle.Profiles) == 0 {
		return bundle, fmt.Errorf("no PuTTY SSH sessions found in .reg file")
	}
	return bundle, nil
}

func parseRegKV(line string) (string, string, bool) {
	if !strings.Contains(line, "=") {
		return "", "", false
	}
	parts := strings.SplitN(line, "=", 2)
	key := strings.Trim(parts[0], `"`)
	val := strings.TrimSpace(parts[1])
	if strings.HasPrefix(strings.ToLower(val), "dword:") {
		return key, val, true
	}
	return key, strings.NewReplacer(`\\`, `\`, `\"`, `"`).Replace(strings.Trim(val, `"`)), true
}

func parsePuTTYPort(s string) int {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(strings.ToLower(s), "dword:") {
		s = strings.TrimSpace(s[6:])
		if n, err := strconv.ParseUint(s, 16, 32); err == nil {
			return int(n)
		}
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return 22
}

func parseMobaIni(text string) (ExportBundle, error) {
	var bundle ExportBundle
	folderIDs := map[string]string{}
	folderID := ""
	inBookmarks := false
	// MobaXterm stores each folder in a [Bookmarks_N] section; SubRep is the folder path.
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section := strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			inBookmarks = section == "bookmarks" || strings.HasPrefix(section, "bookmarks_")
			folderID = ""
			continue
		}
		if !inBookmarks {
			continue
		}
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		value = strings.TrimSpace(value)
		if strings.EqualFold(name, "SubRep") {
			folderID = ensureImportedFolder(&bundle, folderIDs, value)
			continue
		}
		if strings.EqualFold(name, "ImgNum") {
			continue
		}
		m := mobaSSHLine.FindStringSubmatch(value)
		if len(m) != 4 {
			continue
		}
		port, err := strconv.Atoi(m[2])
		if err != nil || port == 0 {
			port = 22
		}
		host, user := strings.TrimSpace(m[1]), strings.TrimSpace(m[3])
		if name == "" {
			name = host
		}
		profile := Profile{ID: newID(), Name: name, Host: host, Port: port, Username: user, AuthType: "password", FolderID: folderID}
		// The SSH settings are between the second and third #. The 15th %-field
		// is the private-key pathname, including empty fields; do not infer from names.
		fields := strings.SplitN(value, "#", 4)
		if len(fields) >= 3 {
			sshFields := strings.Split(fields[2], "%")
			if len(sshFields) > 14 && strings.TrimSpace(sshFields[14]) != "" {
				profile.AuthType = "key"
				profile.KeyPath = resolveMobaKeyPath(sshFields[14])
			}
		}
		bundle.Profiles = append(bundle.Profiles, profile)
	}
	normalizeImportBundle(&bundle)
	if len(bundle.Profiles) == 0 {
		return bundle, fmt.Errorf("no MobaXterm SSH sessions found in .ini file")
	}
	return bundle, nil
}
func resolveMobaKeyPath(raw string) string {
	raw = strings.Trim(strings.TrimSpace(raw), `"`)
	const prefix = "_ProfileDir_"
	if len(raw) >= len(prefix) && strings.EqualFold(raw[:len(prefix)], prefix) {
		relative := raw[len(prefix):]
		if relative == "" || strings.HasPrefix(relative, `\`) || strings.HasPrefix(relative, "/") {
			if home, err := os.UserHomeDir(); err == nil {
				relative = strings.TrimLeft(relative, `/\`)
				return filepath.Join(home, filepath.FromSlash(strings.ReplaceAll(relative, `\`, "/")))
			}
		}
	}
	return raw
}
func ensureImportedFolder(b *ExportBundle, ids map[string]string, raw string) string {
	raw = strings.TrimSpace(raw)
	parent := ""
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool { return r == '\\' || r == '/' }) {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		key := parent + "\x00" + strings.ToLower(name)
		if id, ok := ids[key]; ok {
			parent = id
			continue
		}
		id := newID()
		ids[key] = id
		b.Folders = append(b.Folders, Folder{ID: id, Name: name, ParentID: parent})
		parent = id
	}
	return parent
}

func normalizeImportBundle(b *ExportBundle) {
	for i := range b.Profiles {
		p := &b.Profiles[i]
		p.AuthType = strings.ToLower(p.AuthType)
		if p.AuthType != "key" {
			p.AuthType = "password"
		}
		if p.Port == 0 {
			p.Port = 22
		}
		if p.ID == "" {
			p.ID = newID()
		}
	}
}

func profileKey(p Profile) string {
	return strings.ToLower(strings.TrimSpace(p.Host)) + ":" +
		strconv.Itoa(p.Port) + ":" +
		strings.ToLower(strings.TrimSpace(p.Username))
}

func FormatLabel(format string) string {
	switch strings.ToLower(format) {
	case importFmtPuTTY:
		return "PuTTY"
	case importFmtMoba:
		return "MobaXterm"
	default:
		return "NephilTerm JSON"
	}
}
