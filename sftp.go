package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/pkg/sftp"
)

type SFTPItem struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
	Mode  string `json:"mode"`
	Mtime int64  `json:"mtime"`
}

func sftpClient(sessionID string, sshm *SSHManager) (*sftp.Client, error) {
	c, err := sshm.Client(sessionID)
	if err != nil {
		return nil, err
	}
	return sftp.NewClient(c)
}

type SFTPDirectory struct {
	Path   string     `json:"path"`
	Parent string     `json:"parent,omitempty"`
	Items  []SFTPItem `json:"items"`
}

func SftpList(sshm *SSHManager, sessionID, remoteDir string) ([]SFTPItem, error) {
	d, e := SftpListDirectory(sshm, sessionID, remoteDir)
	return d.Items, e
}
func SftpListDirectory(sshm *SSHManager, sessionID, remoteDir string) (SFTPDirectory, error) {
	if remoteDir == "" {
		remoteDir = "."
	}
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return SFTPDirectory{}, err
	}
	defer cl.Close()
	absolute, err := cl.RealPath(remoteDir)
	if err != nil {
		return SFTPDirectory{}, err
	}
	entries, err := cl.ReadDir(absolute)
	if err != nil {
		return SFTPDirectory{}, err
	}
	out := make([]SFTPItem, 0, len(entries))
	for _, e := range entries {
		out = append(out, SFTPItem{Name: e.Name(), Path: path.Join(absolute, e.Name()), IsDir: e.IsDir(), Size: e.Size(), Mode: e.Mode().String(), Mtime: e.ModTime().Unix()})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return SFTPDirectory{Path: absolute, Items: out}, nil
}

func SftpDownload(sshm *SSHManager, sessionID, remotePath, localPath string) error {
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return err
	}
	defer cl.Close()
	src, err := cl.Open(remotePath)
	if err != nil {
		return err
	}
	defer src.Close()
	if err := os.MkdirAll(filepath.Dir(localPath), 0o755); err != nil {
		return err
	}
	dst, err := os.CreateTemp(filepath.Dir(localPath), ".nephilterm-download-*")
	if err != nil {
		return err
	}
	defer os.Remove(dst.Name())
	_, err = io.Copy(dst, src)
	if err != nil {
		dst.Close()
		return err
	}
	if err = dst.Sync(); err != nil {
		dst.Close()
		return err
	}
	if err = dst.Close(); err != nil {
		return err
	}
	return os.Rename(dst.Name(), localPath)
}

func SftpUpload(sshm *SSHManager, sessionID, localPath, remotePath string) error {
	return SftpUploadChecked(sshm, sessionID, localPath, remotePath, false)
}
func SftpUploadChecked(sshm *SSHManager, sessionID, localPath, remotePath string, overwrite bool) error {
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return err
	}
	defer cl.Close()
	existing, err := remoteUploadDestination(cl, remotePath, overwrite)
	if err != nil {
		return err
	}
	src, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer src.Close()
	temp := path.Join(path.Dir(remotePath), ".nephilterm-upload-"+newID())
	dst, err := cl.OpenFile(temp, os.O_CREATE|os.O_WRONLY|os.O_EXCL)
	if err != nil {
		return err
	}
	defer cl.Remove(temp)
	if existing != nil {
		if err := protectReplacementUpload(dst, existing, remotePath); err != nil {
			dst.Close()
			return err
		}
	}
	if _, err = io.Copy(dst, src); err != nil {
		dst.Close()
		return err
	}
	if err = dst.Close(); err != nil {
		return err
	}
	return finishRemoteUpload(cl, temp, remotePath, existing)
}

// Both upload paths use the same replacement policy. The original remains in
// place until the complete temporary file has the verified original metadata.
type remoteUploadClient interface {
	Lstat(string) (os.FileInfo, error)
	HasExtension(string) (string, bool)
	Chown(string, int, int) error
	Chmod(string, os.FileMode) error
	Rename(string, string) error
	PosixRename(string, string) error
}

func remoteUploadDestination(cl remoteUploadClient, remote string, overwrite bool) (os.FileInfo, error) {
	info, err := cl.Lstat(remote)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !overwrite {
		return nil, fmt.Errorf("FILE_EXISTS: %s", remote)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("DESTINATION_CONFLICT: %s", remote)
	}
	if _, ok := cl.HasExtension("posix-rename@openssh.com"); !ok {
		return nil, fmt.Errorf("server does not support safe replacement of an existing file: %s", remote)
	}
	return info, nil
}

const remotePermissionBits = os.ModePerm | os.ModeSetuid | os.ModeSetgid | os.ModeSticky

type remotePermissions struct {
	mode     os.FileMode
	uid, gid uint32
}

func uploadPermissions(info os.FileInfo) (remotePermissions, error) {
	if info == nil || !info.Mode().IsRegular() {
		return remotePermissions{}, fmt.Errorf("not a regular file")
	}
	stat, ok := info.Sys().(*sftp.FileStat)
	// SFTP must provide a regular-file type along with the mode.
	if !ok || stat == nil || stat.Mode&0o170000 != 0o100000 {
		return remotePermissions{}, fmt.Errorf("server did not supply file permissions")
	}
	return remotePermissions{info.Mode() & remotePermissionBits, stat.UID, stat.GID}, nil
}

// Restrict a replacement before writing any bytes. Some servers report
// synthetic modes; do not allow the staged contents to have broader access
// than the existing file even when a server silently ignores chmod.
func protectReplacementUpload(dst *sftp.File, original os.FileInfo, remote string) error {
	want, err := uploadPermissions(original)
	if err == nil {
		err = dst.Chmod(0o600)
	}
	if err == nil {
		var info os.FileInfo
		info, err = dst.Stat()
		if err == nil {
			var actual remotePermissions
			actual, err = uploadPermissions(info)
			if err == nil && (actual.mode.Perm()&0o077&^want.mode.Perm() != 0 ||
				actual.mode.Perm()&0o070 != 0 && actual.gid != want.gid) {
				err = fmt.Errorf("server did not restrict temporary file access")
			}
		}
	}
	if err != nil {
		return fmt.Errorf("PRESERVE_PERMISSIONS: %s: %w", remote, err)
	}
	return nil
}

func sameRemoteUploadDestination(cl remoteUploadClient, remote string, original os.FileInfo) error {
	current, err := cl.Lstat(remote)
	if original == nil && os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("DESTINATION_CHANGED: %s", remote)
		}
		return err
	}
	if original == nil || original.Size() != current.Size() || !original.ModTime().Equal(current.ModTime()) {
		return fmt.Errorf("DESTINATION_CHANGED: %s", remote)
	}
	before, e := uploadPermissions(original)
	now, e2 := uploadPermissions(current)
	if e != nil || e2 != nil || before != now {
		return fmt.Errorf("DESTINATION_CHANGED: %s", remote)
	}
	return nil
}

func finishRemoteUpload(cl remoteUploadClient, temp, remote string, original os.FileInfo) error {
	if err := sameRemoteUploadDestination(cl, remote, original); err != nil {
		return err
	}
	if original == nil {
		return cl.Rename(temp, remote)
	}
	want, err := uploadPermissions(original)
	if err != nil {
		return fmt.Errorf("PRESERVE_PERMISSIONS: %s: %w", remote, err)
	}
	readTemp := func() (remotePermissions, error) {
		info, err := cl.Lstat(temp)
		if err != nil {
			return remotePermissions{}, err
		}
		return uploadPermissions(info)
	}
	have, err := readTemp()
	if err == nil && (have.uid != want.uid || have.gid != want.gid) {
		err = cl.Chown(temp, int(want.uid), int(want.gid))
		if err == nil {
			// chown can clear setuid/setgid; read back before setting the mode.
			have, err = readTemp()
		}
	}
	if err == nil && have.mode != want.mode {
		err = cl.Chmod(temp, want.mode)
	}
	if err == nil {
		have, err = readTemp()
		if err == nil && have != want {
			err = fmt.Errorf("server did not retain original permissions or ownership")
		}
	}
	if err != nil {
		return fmt.Errorf("PRESERVE_PERMISSIONS: %s: %w", remote, err)
	}
	if err := sameRemoteUploadDestination(cl, remote, original); err != nil {
		return err
	}
	return cl.PosixRename(temp, remote)
}

func SftpDelete(sshm *SSHManager, sessionID, remotePath string) error {
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return err
	}
	defer cl.Close()
	fi, err := cl.Lstat(remotePath)
	if err != nil {
		return err
	}
	if fi.IsDir() {
		return cl.RemoveDirectory(remotePath)
	}
	return cl.Remove(remotePath)
}

func SftpRename(sshm *SSHManager, sessionID, oldPath, newPath string) error {
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return err
	}
	defer cl.Close()
	return cl.Rename(oldPath, newPath)
}

func SftpChmod(sshm *SSHManager, sessionID, remotePath, mode string) error {
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return err
	}
	defer cl.Close()
	if len(mode) < 3 || len(mode) > 4 || strings.IndexFunc(mode, func(r rune) bool { return r < '0' || r > '7' }) >= 0 {
		return fmt.Errorf("mode must be octal like 755")
	}
	n, err := strconv.ParseUint(mode, 8, 12)
	if err != nil {
		return err
	}
	perm := os.FileMode(n & 0777)
	if n&04000 != 0 {
		perm |= os.ModeSetuid
	}
	if n&02000 != 0 {
		perm |= os.ModeSetgid
	}
	if n&01000 != 0 {
		perm |= os.ModeSticky
	}
	return cl.Chmod(remotePath, perm)
}

// Folder transfers copy a tree under the chosen destination directory. They
// never delete unrelated files, follow source symlinks or replace a directory
// with a file. Each file is first transferred to a temporary sibling.
type FolderTransferResult struct {
	Files            int      `json:"files"`
	Directories      int      `json:"directories"`
	Bytes            int64    `json:"bytes"`
	Skipped          int      `json:"skipped"`
	SkippedPaths     []string `json:"skippedPaths"`
	SkippedConflicts int      `json:"skippedConflicts"`
}
type FolderTransferProgress struct {
	Phase      string `json:"phase"`
	Current    string `json:"current"`
	Files      int    `json:"files"`
	TotalFiles int    `json:"totalFiles"`
	Bytes      int64  `json:"bytes"`
	TotalBytes int64  `json:"totalBytes"`
}
type folderEntry struct {
	rel  string // slash-separated path relative to the source root
	dir  bool
	size int64
	info fs.FileInfo
}
type folderPlan struct {
	entries  []folderEntry
	files    int
	bytes    int64
	skipped  int
	examples []string
}

func (p *folderPlan) add(rel string, info fs.FileInfo) {
	p.entries = append(p.entries, folderEntry{rel: rel, dir: info.IsDir(), size: info.Size(), info: info})
	if !info.IsDir() {
		p.files++
		p.bytes += info.Size()
	}
}
func (p *folderPlan) skip(rel string) {
	p.skipped++
	if len(p.examples) < 10 {
		p.examples = append(p.examples, rel)
	}
}
func folderComponent(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\\x00")
}

// Windows names must be representable without normalization or device-name
// aliases. Reject rather than silently rename files or collapse case variants.
func windowsFolderComponent(name string) bool {
	if !folderComponent(name) || strings.ContainsAny(name, ":*?\"<>|") || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	base := strings.ToUpper(strings.TrimSpace(strings.SplitN(name, ".", 2)[0]))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return false
	}
	for _, prefix := range []string{"COM", "LPT"} {
		if strings.HasPrefix(base, prefix) {
			suffix := strings.TrimPrefix(base, prefix)
			if strings.Contains("123456789¹²³", suffix) && suffix != "" && len([]rune(suffix)) == 1 {
				return false
			}
		}
	}
	return true
}
func usableFolderEntry(info fs.FileInfo) bool {
	return info.Mode()&os.ModeSymlink == 0 && (info.IsDir() || info.Mode().IsRegular())
}

// RealPath detects an intermediate symlink substituted while walking a tree.
func checkRemoteCanonical(cl *sftp.Client, name string) error {
	resolved, err := cl.RealPath(name)
	if err != nil {
		return err
	}
	if path.Clean(resolved) != path.Clean(name) {
		return fmt.Errorf("SYMLINK_PATH: %s", name)
	}
	return nil
}
func scanRemoteFolder(cl *sftp.Client, source string) (folderPlan, error) {
	var plan folderPlan
	rootInfo, err := cl.Lstat(source)
	if err != nil {
		return plan, err
	}
	if !rootInfo.IsDir() || !usableFolderEntry(rootInfo) {
		return plan, fmt.Errorf("NOT_DIRECTORY: %s", source)
	}
	var walk func(string, fs.FileInfo) error
	walk = func(rel string, info fs.FileInfo) error {
		remote := path.Join(source, rel)
		if !usableFolderEntry(info) {
			plan.skip(rel)
			return nil
		}
		plan.add(rel, info)
		if !info.IsDir() {
			return nil
		}
		if rel != "." {
			current, err := cl.Lstat(remote)
			if err != nil {
				return fmt.Errorf("%s: %w", remote, err)
			}
			if !current.IsDir() || !usableFolderEntry(current) {
				return fmt.Errorf("SOURCE_CHANGED: %s", remote)
			}
		}
		if err := checkRemoteCanonical(cl, remote); err != nil {
			return err
		}
		children, err := cl.ReadDir(remote)
		if err != nil {
			return fmt.Errorf("%s: %w", remote, err)
		}
		sort.Slice(children, func(i, j int) bool { return children[i].Name() < children[j].Name() })
		seen := map[string]bool{}
		for _, entry := range children {
			name := entry.Name()
			if !folderComponent(name) {
				return fmt.Errorf("INVALID_NAME: %q", name)
			}
			child := path.Join(rel, name)
			if !usableFolderEntry(entry) {
				plan.skip(child)
				continue
			}
			if !windowsFolderComponent(name) {
				return fmt.Errorf("WINDOWS_NAME: %s", child)
			}
			key := strings.ToLower(name)
			if seen[key] {
				return fmt.Errorf("WINDOWS_NAME_COLLISION: %s", child)
			}
			seen[key] = true
			if err := walk(child, entry); err != nil {
				return err
			}
		}
		return nil
	}
	err = walk(".", rootInfo)
	return plan, err
}
func scanLocalFolder(root *os.Root) (folderPlan, error) {
	var plan folderPlan
	err := fs.WalkDir(root.FS(), ".", func(rel string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !usableFolderEntry(info) {
			plan.skip(rel)
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if rel != "." && !folderComponent(entry.Name()) {
			return fmt.Errorf("INVALID_NAME: %q", rel)
		}
		plan.add(rel, info)
		return nil
	})
	return plan, err
}

type folderMeter struct {
	progress FolderTransferProgress
	emit     func(FolderTransferProgress)
	last     time.Time
}

func (m *folderMeter) report(force bool) {
	if m.emit != nil && (force || time.Since(m.last) >= 150*time.Millisecond) {
		m.last = time.Now()
		m.emit(m.progress)
	}
}

type meteredFolderWriter struct {
	io.Writer
	m *folderMeter
}

func (w meteredFolderWriter) Write(b []byte) (int, error) {
	n, err := w.Writer.Write(b)
	w.m.progress.Bytes += int64(n)
	w.m.report(false)
	return n, err
}
func (m *folderMeter) begin(plan folderPlan) {
	m.progress.Phase = "copy"
	m.progress.TotalFiles = plan.files
	m.progress.TotalBytes = plan.bytes
	m.report(true)
}
func (m *folderMeter) start(rel string) { m.progress.Current = rel; m.report(false) }
func (m *folderMeter) complete()        { m.progress.Files++; m.report(false) }

func checkFolderDestination(info fs.FileInfo, err error, dir, overwrite bool, where string) error {
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%s: %w", where, err)
	}
	if !usableFolderEntry(info) || info.IsDir() != dir {
		return fmt.Errorf("DESTINATION_CONFLICT: %s", where)
	}
	if !overwrite {
		return fmt.Errorf("FOLDER_EXISTS: %s", where)
	}
	return nil
}
func ensureLocalFolder(root *os.Root, rel string, overwrite bool) error {
	if !overwrite {
		return root.Mkdir(rel, 0o755)
	}
	info, err := root.Lstat(rel)
	if err == nil {
		return checkFolderDestination(info, nil, true, overwrite, rel)
	}
	if !os.IsNotExist(err) {
		return err
	}
	return root.Mkdir(rel, 0o755)
}
func ensureRemoteFolder(cl *sftp.Client, remote string, overwrite bool) error {
	if !overwrite {
		return cl.Mkdir(remote)
	}
	info, err := cl.Lstat(remote)
	if err == nil {
		return checkFolderDestination(info, nil, true, overwrite, remote)
	}
	if !os.IsNotExist(err) {
		return err
	}
	return cl.Mkdir(remote)
}
func copyFolderFileToLocal(cl *sftp.Client, remote string, root *os.Root, rel string, size int64, overwrite bool, m *folderMeter, approved ...fs.FileInfo) error {
	if len(approved) > 0 {
		if err := checkApprovedLocal(root, rel, approved[0]); err != nil {
			return err
		}
	}
	info, err := cl.Lstat(remote)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != size {
		return fmt.Errorf("SOURCE_CHANGED: %s", remote)
	}
	if err := checkRemoteCanonical(cl, remote); err != nil {
		return err
	}
	src, err := cl.Open(remote)
	if err != nil {
		return err
	}
	defer src.Close()
	temp := filepath.Join(filepath.Dir(rel), ".nephilterm-download-"+newID())
	dst, err := root.OpenFile(temp, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer root.Remove(temp)
	n, err := io.Copy(meteredFolderWriter{dst, m}, src)
	if err == nil && n != size {
		err = fmt.Errorf("SOURCE_CHANGED: %s", remote)
	}
	if err == nil {
		err = dst.Sync()
	}
	closeErr := dst.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if len(approved) > 0 {
		if err := checkApprovedLocal(root, rel, approved[0]); err != nil {
			return err
		}
	}
	existing, e := root.Lstat(rel)
	if err := checkFolderDestination(existing, e, false, overwrite, rel); err != nil {
		return err
	}
	if e == nil {
		return root.Rename(temp, rel)
	}
	// Reserve the destination only after a complete copy. O_EXCL prevents
	// clobbering a file created independently during this transfer.
	reserved, err := root.OpenFile(rel, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	reservedInfo, statErr := reserved.Stat()
	err = reserved.Close()
	if statErr != nil || err != nil {
		_ = root.Remove(rel)
		if statErr != nil {
			return statErr
		}
		return err
	}
	if err = root.Rename(temp, rel); err != nil {
		if current, e := root.Lstat(rel); e == nil && os.SameFile(reservedInfo, current) {
			_ = root.Remove(rel)
		}
		return err
	}
	return nil
}
func copyFolderFileToRemote(root *os.Root, rel string, cl *sftp.Client, remote string, size int64, overwrite bool, m *folderMeter, approved ...fs.FileInfo) error {
	info, err := root.Lstat(rel)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != size {
		return fmt.Errorf("SOURCE_CHANGED: %s", rel)
	}
	src, err := root.Open(rel)
	if err != nil {
		return err
	}
	defer src.Close()
	opened, err := src.Stat()
	if err != nil {
		return err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) || opened.Size() != size {
		return fmt.Errorf("SOURCE_CHANGED: %s", rel)
	}
	if err := checkRemoteCanonical(cl, path.Dir(remote)); err != nil {
		return err
	}
	existing, err := remoteUploadDestination(cl, remote, overwrite)
	if err != nil {
		return err
	}
	if len(approved) > 0 {
		if err := sameRemoteUploadDestination(cl, remote, approved[0]); err != nil {
			return err
		}
	}
	temp := path.Join(path.Dir(remote), ".nephilterm-upload-"+newID())
	dst, err := cl.OpenFile(temp, os.O_CREATE|os.O_WRONLY|os.O_EXCL)
	if err != nil {
		return err
	}
	defer cl.Remove(temp)
	if existing != nil {
		if err := protectReplacementUpload(dst, existing, remote); err != nil {
			dst.Close()
			return err
		}
	}
	n, err := io.Copy(meteredFolderWriter{dst, m}, struct{ io.Reader }{src})
	if err == nil && n != size {
		err = fmt.Errorf("SOURCE_CHANGED: %s", rel)
	}
	closeErr := dst.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return finishRemoteUpload(cl, temp, remote, existing)
}

func SftpDownloadFolder(sshm *SSHManager, sessionID, remoteFolder, localParent string, overwrite bool, progress func(FolderTransferProgress)) (FolderTransferResult, error) {
	var result FolderTransferResult
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return result, err
	}
	defer cl.Close()
	base := path.Base(path.Clean(remoteFolder))
	if !windowsFolderComponent(base) {
		return result, fmt.Errorf("WINDOWS_NAME: %s", base)
	}
	sourceInfo, err := cl.Lstat(remoteFolder)
	if err != nil {
		return result, err
	}
	if !sourceInfo.IsDir() || !usableFolderEntry(sourceInfo) {
		return result, fmt.Errorf("NOT_DIRECTORY: %s", remoteFolder)
	}
	remoteFolder, err = cl.RealPath(remoteFolder)
	if err != nil {
		return result, err
	}
	root, err := os.OpenRoot(localParent)
	if err != nil {
		return result, err
	}
	defer root.Close()
	info, e := root.Lstat(base)
	if err = checkFolderDestination(info, e, true, overwrite, filepath.Join(localParent, base)); err != nil {
		return result, err
	}
	m := &folderMeter{emit: progress}
	m.progress.Phase = "scan"
	m.report(true)
	plan, err := scanRemoteFolder(cl, remoteFolder)
	if err != nil {
		return result, err
	}
	// Preflight all destination entries before creating directories or files.
	if e == nil {
		for _, entry := range plan.entries {
			dest := filepath.Join(base, filepath.FromSlash(entry.rel))
			info, e := root.Lstat(dest)
			if err := checkFolderDestination(info, e, entry.dir, overwrite, dest); err != nil {
				return result, err
			}
		}
	}
	m.begin(plan)
	result.Skipped = plan.skipped
	result.SkippedPaths = plan.examples
	for _, entry := range plan.entries {
		remote := path.Join(remoteFolder, entry.rel)
		dest := filepath.Join(base, filepath.FromSlash(entry.rel))
		m.start(entry.rel)
		if entry.dir {
			info, err := cl.Lstat(remote)
			if err != nil {
				return result, err
			}
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return result, fmt.Errorf("SOURCE_CHANGED: %s", remote)
			}
			if err := ensureLocalFolder(root, dest, overwrite); err != nil {
				return result, fmt.Errorf("%s: %w", dest, err)
			}
			result.Directories++
			continue
		}
		if err := copyFolderFileToLocal(cl, remote, root, dest, entry.size, overwrite, m); err != nil {
			return result, fmt.Errorf("%s: %w", entry.rel, err)
		}
		result.Files++
		result.Bytes += entry.size
		m.complete()
	}
	m.progress.Phase = "done"
	m.report(true)
	return result, nil
}
func SftpUploadFolder(sshm *SSHManager, sessionID, localFolder, remoteParent string, overwrite bool, progress func(FolderTransferProgress)) (FolderTransferResult, error) {
	var result FolderTransferResult
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return result, err
	}
	defer cl.Close()
	localFolder = filepath.Clean(localFolder)
	base := filepath.Base(localFolder)
	if !folderComponent(base) || base == filepath.VolumeName(localFolder) {
		return result, fmt.Errorf("NOT_DIRECTORY: select a named folder")
	}
	sourceInfo, err := os.Lstat(localFolder)
	if err != nil {
		return result, err
	}
	if !sourceInfo.IsDir() || sourceInfo.Mode()&os.ModeSymlink != 0 {
		return result, fmt.Errorf("NOT_DIRECTORY: %s", localFolder)
	}
	root, err := os.OpenRoot(localFolder)
	if err != nil {
		return result, err
	}
	defer root.Close()
	parent, err := cl.RealPath(remoteParent)
	if err != nil {
		return result, err
	}
	destRoot := path.Join(parent, base)
	info, e := cl.Lstat(destRoot)
	if err = checkFolderDestination(info, e, true, overwrite, destRoot); err != nil {
		return result, err
	}
	m := &folderMeter{emit: progress}
	m.progress.Phase = "scan"
	m.report(true)
	plan, err := scanLocalFolder(root)
	if err != nil {
		return result, err
	}
	if e == nil {
		for _, entry := range plan.entries {
			dest := path.Join(destRoot, entry.rel)
			info, e := cl.Lstat(dest)
			if err := checkFolderDestination(info, e, entry.dir, overwrite, dest); err != nil {
				return result, err
			}
			if e == nil && !entry.dir {
				if _, ok := cl.HasExtension("posix-rename@openssh.com"); !ok {
					return result, fmt.Errorf("server does not support safe replacement of an existing file: %s", dest)
				}
			}
		}
	}
	m.begin(plan)
	result.Skipped = plan.skipped
	result.SkippedPaths = plan.examples
	for _, entry := range plan.entries {
		dest := path.Join(destRoot, entry.rel)
		rel := filepath.FromSlash(entry.rel)
		m.start(entry.rel)
		if entry.dir {
			info, err := root.Lstat(rel)
			if err != nil {
				return result, err
			}
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return result, fmt.Errorf("SOURCE_CHANGED: %s", rel)
			}
			if err := checkRemoteCanonical(cl, path.Dir(dest)); err != nil {
				return result, err
			}
			if err := ensureRemoteFolder(cl, dest, overwrite); err != nil {
				return result, fmt.Errorf("%s: %w", dest, err)
			}
			result.Directories++
			continue
		}
		if err := copyFolderFileToRemote(root, rel, cl, dest, entry.size, overwrite, m); err != nil {
			return result, fmt.Errorf("%s: %w", entry.rel, err)
		}
		result.Files++
		result.Bytes += entry.size
		m.complete()
	}
	m.progress.Phase = "done"
	m.report(true)
	return result, nil
}

// A transfer is previewed before any writes. The same plan must still be valid
// when it is executed; an overwrite authorizes only the file shown in preview.
type TransferFileInfo struct {
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	Mtime     int64  `json:"mtime"`
	MtimeNano int64  `json:"mtimeNano"`
	Mode      string `json:"mode"`
	IsDir     bool   `json:"isDir"`
	UID       uint32 `json:"uid"`
	GID       uint32 `json:"gid"`
	Remote    bool   `json:"remote"`
}
type TransferConflict struct {
	Source      TransferFileInfo `json:"source"`
	Destination TransferFileInfo `json:"destination"`
}
type TransferPreview struct {
	Token      string             `json:"token"`
	Conflicts  []TransferConflict `json:"conflicts"`
	TotalFiles int                `json:"totalFiles"`
	TotalBytes int64              `json:"totalBytes"`
}
type batchEntry struct {
	source, destination string
	src, dst            fs.FileInfo
	localRoot, localRel string
	rootInfo            fs.FileInfo
}
type batchPlan struct {
	entries      []batchEntry
	preview      TransferPreview
	skipped      int
	skippedPaths []string
	localParent  string
	upload       bool
}

func transferInfo(name string, info fs.FileInfo, remote bool) TransferFileInfo {
	out := TransferFileInfo{Path: name, Remote: remote}
	if info == nil {
		return out
	}
	out.Size = info.Size()
	out.IsDir = info.IsDir()
	out.Mtime = info.ModTime().Unix()
	out.MtimeNano = info.ModTime().UnixNano()
	out.Mode = info.Mode().String()
	if stat, ok := info.Sys().(*sftp.FileStat); ok && stat != nil {
		out.UID = stat.UID
		out.GID = stat.GID
	}
	return out
}
func checkApprovedLocal(root *os.Root, rel string, approved fs.FileInfo) error {
	info, err := root.Lstat(rel)
	if approved == nil && os.IsNotExist(err) {
		return nil
	}
	if err != nil || approved == nil || !os.SameFile(info, approved) || info.Size() != approved.Size() || !info.ModTime().Equal(approved.ModTime()) || info.Mode() != approved.Mode() {
		return fmt.Errorf("DESTINATION_CHANGED: %s", rel)
	}
	return nil
}
func localSftpList(dir string) (SFTPDirectory, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return SFTPDirectory{}, err
	}
	items, err := os.ReadDir(dir)
	if err != nil {
		return SFTPDirectory{}, err
	}
	out := SFTPDirectory{Path: dir, Items: []SFTPItem{}}
	if parent := filepath.Dir(dir); parent != dir {
		out.Parent = parent
	}
	for _, item := range items {
		info, err := item.Info()
		if err != nil {
			return SFTPDirectory{}, err
		}
		if !usableFolderEntry(info) {
			continue
		}
		out.Items = append(out.Items, SFTPItem{Name: info.Name(), Path: filepath.Join(dir, info.Name()), IsDir: info.IsDir(), Size: info.Size(), Mode: info.Mode().String(), Mtime: info.ModTime().Unix()})
	}
	return out, nil
}
func buildBatchPlan(cl *sftp.Client, direction string, sources []string, destination string, saveAs bool) (batchPlan, error) {
	p := batchPlan{upload: direction == "upload", preview: TransferPreview{Conflicts: []TransferConflict{}}}
	if (direction != "upload" && direction != "download") || len(sources) == 0 || saveAs && (p.upload || len(sources) != 1) {
		return p, fmt.Errorf("invalid transfer selection")
	}
	var err error
	var localRoot *os.Root
	if p.upload {
		destination, err = cl.RealPath(destination)
	} else {
		destination, err = filepath.Abs(destination)
		if err == nil {
			p.localParent = destination
			if saveAs {
				if !windowsFolderComponent(filepath.Base(destination)) {
					return p, fmt.Errorf("WINDOWS_NAME: %s", destination)
				}
				p.localParent = filepath.Dir(destination)
			}
			localRoot, err = os.OpenRoot(p.localParent)
			if err == nil {
				defer localRoot.Close()
			}
		}
	}
	if err != nil {
		return p, err
	}
	seen := map[string]bool{}
	// The digest includes the exact paths, sizes, nanosecond timestamps and modes
	// of all sources and existing destinations, including remote ownership.
	hash := sha256.New()
	encoder := json.NewEncoder(hash)
	if err = encoder.Encode(direction); err != nil {
		return p, err
	}
	for _, source := range sources {
		var info fs.FileInfo
		var base string
		var plan folderPlan
		var sourceRoot string
		var rootInfo fs.FileInfo
		if p.upload {
			source, err = filepath.Abs(source)
			if err == nil {
				info, err = os.Lstat(source)
			}
			base = filepath.Base(source)
		} else {
			if !path.IsAbs(source) {
				return p, fmt.Errorf("invalid remote path: %s", source)
			}
			source = path.Clean(source)
			base = path.Base(source)
			info, err = cl.Lstat(source)
		}
		if err != nil {
			return p, err
		}
		if !usableFolderEntry(info) || !folderComponent(base) || p.upload && base == filepath.VolumeName(source) {
			return p, fmt.Errorf("invalid source: %s", source)
		}
		if !p.upload && !windowsFolderComponent(base) {
			return p, fmt.Errorf("WINDOWS_NAME: %s", base)
		}
		if saveAs && info.IsDir() {
			return p, fmt.Errorf("invalid file destination")
		}
		if p.upload {
			sourceRoot = filepath.Dir(source)
			if info.IsDir() {
				sourceRoot = source
			}
			rootInfo, err = os.Stat(sourceRoot)
			if err != nil {
				return p, err
			}
		}
		if info.IsDir() {
			if p.upload {
				root, e := os.OpenRoot(source)
				if e != nil {
					return p, e
				}
				opened, e := root.Stat(".")
				if e != nil || !os.SameFile(info, opened) {
					root.Close()
					return p, fmt.Errorf("SOURCE_CHANGED: %s", source)
				}
				plan, err = scanLocalFolder(root)
				root.Close()
			} else {
				plan, err = scanRemoteFolder(cl, source)
			}
			if err != nil {
				return p, err
			}
		} else {
			plan.add(".", info)
		}
		p.skipped += plan.skipped
		for _, rel := range plan.examples {
			if len(p.skippedPaths) < 10 {
				p.skippedPaths = append(p.skippedPaths, source+" / "+rel)
			}
		}
		for _, entry := range plan.entries {
			src, dst := source, destination
			if p.upload {
				src = filepath.Join(source, filepath.FromSlash(entry.rel))
				dst = path.Join(destination, base, entry.rel)
			} else {
				src = path.Join(source, entry.rel)
				if !saveAs {
					dst = filepath.Join(destination, base, filepath.FromSlash(entry.rel))
				}
			}
			key := dst
			if !p.upload {
				key = strings.ToLower(key)
			}
			if seen[key] {
				return p, fmt.Errorf("DESTINATION_CONFLICT: %s", dst)
			}
			seen[key] = true
			var dest fs.FileInfo
			if p.upload {
				dest, err = cl.Lstat(dst)
			} else {
				rel, e := filepath.Rel(p.localParent, dst)
				if e != nil {
					return p, e
				}
				dest, err = localRoot.Lstat(rel)
			}
			if os.IsNotExist(err) {
				dest = nil
				err = nil
			}
			if err != nil {
				return p, err
			}
			if dest != nil && (!usableFolderEntry(dest) || entry.dir != dest.IsDir()) {
				return p, fmt.Errorf("DESTINATION_CONFLICT: %s", dst)
			}
			item := batchEntry{source: src, destination: dst, src: entry.info, dst: dest, localRoot: sourceRoot, rootInfo: rootInfo}
			if p.upload {
				item.localRel, err = filepath.Rel(sourceRoot, src)
				if err != nil {
					return p, err
				}
			}
			p.entries = append(p.entries, item)
			sourceMeta := transferInfo(src, entry.info, !p.upload)
			var destMeta *TransferFileInfo
			if dest != nil {
				v := transferInfo(dst, dest, p.upload)
				destMeta = &v
			}
			if err = encoder.Encode(struct {
				Source          TransferFileInfo
				DestinationPath string
				Destination     *TransferFileInfo
			}{sourceMeta, dst, destMeta}); err != nil {
				return p, err
			}
			if !entry.dir {
				p.preview.TotalFiles++
				p.preview.TotalBytes += entry.size
				if destMeta != nil {
					p.preview.Conflicts = append(p.preview.Conflicts, TransferConflict{sourceMeta, *destMeta})
				}
			}
		}
	}
	p.preview.Token = fmt.Sprintf("%x", hash.Sum(nil))
	return p, nil
}
func SftpPreviewTransfer(sshm *SSHManager, sessionID, direction string, sources []string, destination string, saveAs bool) (TransferPreview, error) {
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return TransferPreview{}, err
	}
	defer cl.Close()
	plan, err := buildBatchPlan(cl, direction, sources, destination, saveAs)
	return plan.preview, err
}
func SftpBatchTransfer(sshm *SSHManager, sessionID, direction string, sources []string, destination string, saveAs bool, token string, replace []string, progress func(FolderTransferProgress)) (FolderTransferResult, error) {
	cl, err := sftpClient(sessionID, sshm)
	if err != nil {
		return FolderTransferResult{}, err
	}
	defer cl.Close()
	return executeBatchTransfer(cl, direction, sources, destination, saveAs, token, replace, progress)
}
func executeBatchTransfer(cl *sftp.Client, direction string, sources []string, destination string, saveAs bool, token string, replace []string, progress func(FolderTransferProgress)) (FolderTransferResult, error) {
	var result FolderTransferResult
	meter := &folderMeter{emit: progress}
	meter.progress.Phase = "scan"
	meter.report(true)
	plan, err := buildBatchPlan(cl, direction, sources, destination, saveAs)
	if err != nil {
		return result, err
	}
	if plan.preview.Token != token {
		return result, fmt.Errorf("TRANSFER_CHANGED: %s", destination)
	}
	allowed := map[string]bool{}
	for _, name := range replace {
		allowed[name] = true
	}
	var totals folderPlan
	for _, entry := range plan.entries {
		if entry.src.IsDir() {
			continue
		}
		if entry.dst != nil && !allowed[entry.destination] {
			result.SkippedConflicts++
			continue
		}
		if plan.upload && entry.dst != nil {
			if _, err := remoteUploadDestination(cl, entry.destination, true); err != nil {
				return result, err
			}
		}
		totals.files++
		totals.bytes += entry.src.Size()
	}
	result.Skipped = plan.skipped
	result.SkippedPaths = plan.skippedPaths
	var localRoot *os.Root
	if !plan.upload {
		localRoot, err = os.OpenRoot(plan.localParent)
		if err != nil {
			return result, err
		}
		defer localRoot.Close()
	}
	meter.begin(totals)
	var uploadRoot *os.Root
	var uploadRootPath string
	defer func() {
		if uploadRoot != nil {
			uploadRoot.Close()
		}
	}()
	for _, entry := range plan.entries {
		if !entry.src.IsDir() && entry.dst != nil && !allowed[entry.destination] {
			continue
		}
		var current fs.FileInfo
		if plan.upload {
			if uploadRoot == nil || uploadRootPath != entry.localRoot {
				if uploadRoot != nil {
					uploadRoot.Close()
					uploadRoot = nil
				}
				uploadRoot, err = os.OpenRoot(entry.localRoot)
				if err != nil {
					return result, err
				}
				opened, e := uploadRoot.Stat(".")
				if e != nil || !os.SameFile(entry.rootInfo, opened) {
					return result, fmt.Errorf("SOURCE_CHANGED: %s", entry.localRoot)
				}
				uploadRootPath = entry.localRoot
			}
			current, err = uploadRoot.Lstat(entry.localRel)
			if err == nil && !os.SameFile(current, entry.src) {
				return result, fmt.Errorf("SOURCE_CHANGED: %s", entry.source)
			}
		} else {
			current, err = cl.Lstat(entry.source)
		}
		if err != nil {
			return result, err
		}
		if !usableFolderEntry(current) || current.IsDir() != entry.src.IsDir() || !current.IsDir() && (current.Size() != entry.src.Size() || !current.ModTime().Equal(entry.src.ModTime()) || current.Mode() != entry.src.Mode()) {
			return result, fmt.Errorf("SOURCE_CHANGED: %s", entry.source)
		}
		if entry.src.IsDir() {
			if plan.upload {
				if err = checkRemoteCanonical(cl, path.Dir(entry.destination)); err == nil {
					err = ensureRemoteFolder(cl, entry.destination, entry.dst != nil)
				}
			} else {
				if err = checkRemoteCanonical(cl, entry.source); err == nil {
					rel, e := filepath.Rel(plan.localParent, entry.destination)
					if e != nil {
						return result, e
					}
					err = ensureLocalFolder(localRoot, rel, entry.dst != nil)
				}
			}
			if err != nil {
				return result, err
			}
			result.Directories++
			continue
		}
		meter.start(entry.source)
		if plan.upload {
			err = copyFolderFileToRemote(uploadRoot, entry.localRel, cl, entry.destination, entry.src.Size(), entry.dst != nil, meter, entry.dst)
		} else {
			rel, e := filepath.Rel(plan.localParent, entry.destination)
			if e != nil {
				return result, e
			}
			err = copyFolderFileToLocal(cl, entry.source, localRoot, rel, entry.src.Size(), entry.dst != nil, meter, entry.dst)
		}
		if err != nil {
			return result, err
		}
		result.Files++
		result.Bytes += entry.src.Size()
		meter.complete()
	}
	meter.progress.Phase = "done"
	meter.report(true)
	return result, nil
}
