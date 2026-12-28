package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type ExportBundle struct {
	Folders  []Folder  `json:"folders"`
	Profiles []Profile `json:"profiles"`
}

func ExportConnections(store *Store) (string, error) {
	snap := store.GetSnapshot()
	bundle := ExportBundle{
		Folders:  snap.Folders,
		Profiles: stripSecrets(snap.Profiles),
	}
	b, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func ImportConnections(store *Store, jsonText string, merge bool) error {
	bundle, format, err := ParseImportFile("import.json", []byte(jsonText))
	if err != nil {
		return err
	}
	dup := DupPolicySkip
	if merge {
		dup = DupPolicyAdd
	}
	_, err = ApplyImport(store, bundle, format, !merge, dup)
	return err
}

func stripSecrets(profiles []Profile) []Profile {
	out := make([]Profile, len(profiles))
	copy(out, profiles)
	for i := range out {
		out[i].KeyPath = ""
	}
	return out
}

func SaveConnectionsToFile(store *Store, path string) error {
	text, err := ExportConnections(store)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o600)
}

func LoadConnectionsFromFile(store *Store, path string, merge bool) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	bundle, format, err := ParseImportFile(path, b)
	if err != nil {
		return err
	}
	dup := DupPolicySkip
	if merge {
		dup = DupPolicyAdd
	}
	_, err = ApplyImport(store, bundle, format, !merge, dup)
	return err
}

func SearchProfiles(store *Store, query string) []Profile {
	q := strings.ToLower(strings.TrimSpace(query))
	snap := store.GetSnapshot()
	if q == "" {
		return snap.Profiles
	}
	out := make([]Profile, 0)
	for _, p := range snap.Profiles {
		if strings.Contains(strings.ToLower(p.Name), q) ||
			strings.Contains(strings.ToLower(p.Host), q) ||
			strings.Contains(strings.ToLower(p.Username), q) {
			out = append(out, p)
		}
	}
	return out
}

func ValidateProfile(p Profile) error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("name required")
	}
	if strings.TrimSpace(p.Host) == "" {
		return fmt.Errorf("host required")
	}
	if p.Port < 1 || p.Port > 65535 {
		return fmt.Errorf("port must be 1–65535")
	}
	if p.AuthType != "password" && p.AuthType != "key" {
		return fmt.Errorf("invalid authentication type")
	}
	return nil
}
func ValidateConnectProfile(p Profile) error {
	if err := ValidateProfile(p); err != nil {
		return err
	}
	if strings.TrimSpace(p.Username) == "" {
		return fmt.Errorf("PROFILE_INCOMPLETE: username required")
	}
	if p.AuthType == "key" && strings.TrimSpace(p.KeyPath) == "" {
		return fmt.Errorf("PROFILE_INCOMPLETE: private key required")
	}
	return nil
}

// A password may only be reused for the same authentication target. Usernames are case-sensitive.
func sameCredentialsTarget(a, b Profile) bool {
	return strings.EqualFold(strings.TrimSpace(a.Host), strings.TrimSpace(b.Host)) && a.Port == b.Port && strings.TrimSpace(a.Username) == strings.TrimSpace(b.Username) && a.AuthType == b.AuthType && a.KeyPath == b.KeyPath
}
