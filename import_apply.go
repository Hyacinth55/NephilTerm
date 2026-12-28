package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	DupPolicySkip      = "skip"
	DupPolicyAdd       = "add"
	DupPolicyOverwrite = "overwrite"
)

type ImportPreview struct {
	Format               string `json:"format"`
	FormatLabel          string `json:"formatLabel"`
	ProfileCount         int    `json:"profileCount"`
	FolderCount          int    `json:"folderCount"`
	ConflictCount        int    `json:"conflictCount"`
	ExistingProfileCount int    `json:"existingProfileCount"`
	Confirmation         string `json:"confirmation,omitempty"`
}

type ImportResult struct {
	Format          string `json:"format"`
	FormatLabel     string `json:"formatLabel"`
	ProfilesAdded   int    `json:"profilesAdded"`
	ProfilesSkipped int    `json:"profilesSkipped"`
	ProfilesUpdated int    `json:"profilesUpdated"`
	FoldersAdded    int    `json:"foldersAdded"`
}

func PreviewImport(store *Store, bundle ExportBundle, format string, appendMode bool) ImportPreview {
	p := ImportPreview{
		Format:       format,
		FormatLabel:  FormatLabel(format),
		ProfileCount: len(bundle.Profiles),
		FolderCount:  len(bundle.Folders),
	}
	if appendMode {
		p.ConflictCount = countImportConflicts(store, bundle.Profiles)
	}
	return p
}

// Bind a replacement confirmation to the exact source file and the current
// saved server/folder lists. A stale preview must not authorize deletion.
func importReplacementPreview(preview ImportPreview, raw []byte, current ConnectionStore) ImportPreview {
	preview.ExistingProfileCount = len(current.Profiles)
	list, _ := json.Marshal(ExportBundle{Folders: current.Folders, Profiles: current.Profiles})
	preview.Confirmation = fmt.Sprintf("%x:%x", sha256.Sum256(raw), sha256.Sum256(list))
	return preview
}

func countImportConflicts(store *Store, incoming []Profile) int {
	existing := map[string]bool{}
	for _, p := range store.GetSnapshot().Profiles {
		existing[profileKey(p)] = true
	}
	n := 0
	for _, p := range incoming {
		if existing[profileKey(p)] {
			n++
		}
	}
	return n
}

func ApplyImport(store *Store, bundle ExportBundle, format string, replace bool, duplicatePolicy string) (ImportResult, error) {
	return applyImportBeforeSave(store, bundle, format, replace, duplicatePolicy, nil)
}
func applyImportBeforeSave(store *Store, bundle ExportBundle, format string, replace bool, duplicatePolicy string, beforeSave func([]Profile, []Profile) error) (ImportResult, error) {
	normalizeImportBundle(&bundle)
	if err := validateFolders(bundle.Folders, bundle.Profiles); err != nil {
		return ImportResult{}, err
	}
	if duplicatePolicy == "" {
		duplicatePolicy = DupPolicySkip
	}
	if !replace && duplicatePolicy != DupPolicySkip && duplicatePolicy != DupPolicyAdd && duplicatePolicy != DupPolicyOverwrite {
		return ImportResult{}, fmt.Errorf("unknown duplicate policy: %s", duplicatePolicy)
	}
	res := ImportResult{Format: format, FormatLabel: FormatLabel(format)}
	snap := store.GetSnapshot()
	folders, profiles := snap.Folders, snap.Profiles
	if replace {
		folders = nil
		profiles = nil
	}
	// Merge folders by their full tree path, never by imported IDs.
	folderMap := map[string]string{}
	incoming := map[string]Folder{}
	for _, f := range bundle.Folders {
		incoming[f.ID] = f
	}
	var mapFolder func(string) string
	mapFolder = func(id string) string {
		if id == "" {
			return ""
		}
		if v, ok := folderMap[id]; ok {
			return v
		}
		f := incoming[id]
		parent := mapFolder(f.ParentID)
		for _, old := range folders {
			if old.ParentID == parent && strings.EqualFold(old.Name, f.Name) {
				folderMap[id] = old.ID
				return old.ID
			}
		}
		newFolder := Folder{ID: newID(), Name: f.Name, ParentID: parent}
		folders = append(folders, newFolder)
		folderMap[id] = newFolder.ID
		res.FoldersAdded++
		return newFolder.ID
	}
	for _, f := range bundle.Folders {
		mapFolder(f.ID)
	}
	byKey := map[string][]int{}
	for i, p := range profiles {
		byKey[profileKey(p)] = append(byKey[profileKey(p)], i)
	}
	overwritten := map[int]bool{}
	for _, p := range bundle.Profiles {
		p.FolderID = mapFolder(p.FolderID)
		key := profileKey(p)
		if matches := byKey[key]; len(matches) > 0 && !replace {
			switch duplicatePolicy {
			case DupPolicySkip:
				res.ProfilesSkipped++
				continue
			case DupPolicyOverwrite:
				// Key and password bookmarks can share the endpoint. Match their
				// names/folders first and never overwrite one existing slot twice.
				idx := -1
				for _, i := range matches {
					if !overwritten[i] && strings.EqualFold(profiles[i].Name, p.Name) && profiles[i].FolderID == p.FolderID {
						idx = i
						break
					}
				}
				if idx < 0 {
					for _, i := range matches {
						if !overwritten[i] && profiles[i].AuthType == p.AuthType {
							idx = i
							break
						}
					}
				}
				if idx < 0 {
					for _, i := range matches {
						if !overwritten[i] {
							idx = i
							break
						}
					}
				}
				if idx >= 0 {
					p.ID = profiles[idx].ID
					profiles[idx] = p
					overwritten[idx] = true
					res.ProfilesUpdated++
					continue
				}
			case DupPolicyAdd:
				p.Name = uniqueProfileName(profiles, p.Name)
			}
		}
		p.ID = newID()
		profiles = append(profiles, p)
		res.ProfilesAdded++
	}
	if err := validateFolders(folders, profiles); err != nil {
		return ImportResult{}, err
	}
	if beforeSave != nil {
		if err := beforeSave(snap.Profiles, profiles); err != nil {
			return ImportResult{}, err
		}
	}
	if err := store.SetProfiles(folders, profiles); err != nil {
		return ImportResult{}, err
	}
	return res, nil
}

func uniqueProfileName(existing []Profile, base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "imported"
	}
	used := map[string]bool{}
	for _, p := range existing {
		used[strings.ToLower(p.Name)] = true
	}
	if !used[strings.ToLower(base)] {
		return base
	}
	for i := 2; i < 1000; i++ {
		cand := fmt.Sprintf("%s (%d)", base, i)
		if !used[strings.ToLower(cand)] {
			return cand
		}
	}
	return base + " " + newID()[:6]
}
