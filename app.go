package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx          context.Context
	store        *Store
	secret       *SecretStore
	ssh          *SSHManager
	local        *LocalManager
	startupError error
	ready        chan struct{}

	exitMu          sync.Mutex
	exitUIReady     bool
	exitSequence    uint64
	exitPending     uint64
	exitRequestedAt time.Time
	exitShown       bool
	exitApproved    bool
}

func NewApp() *App {
	return &App{ready: make(chan struct{})}
}

func (a *App) startup(ctx context.Context) {
	defer close(a.ready)
	a.ctx = ctx
	store, err := NewStore()
	if err != nil {
		a.startupError = fmt.Errorf("connections.json: %w", err)
		runtime.LogErrorf(ctx, "store: %v", err)
		return
	}
	secret, err := NewSecretStore(store.DataDir())
	if err != nil {
		a.startupError = fmt.Errorf("secrets.dat: %w", err)
		runtime.LogErrorf(ctx, "secrets: %v", err)
		return
	}
	a.store = store
	a.secret = secret
	a.ssh = NewSSHManager(store, secret)
	a.local = NewLocalManager(store)
}

// Wails calls this for the native window close button, Alt+F4 and runtime.Quit.
func (a *App) beforeClose(ctx context.Context) bool {
	return a.requestExit(func(id uint64) {
		// The native close handler must return before the WebView can respond.
		go runtime.EventsEmit(ctx, "app:confirmExit", id)
	}, func(options runtime.MessageDialogOptions) (string, error) {
		return runtime.MessageDialog(ctx, options)
	})
}

func (a *App) EnableExitDialog() {
	a.exitMu.Lock()
	a.exitUIReady = true
	a.exitMu.Unlock()
}

// The native dialog remains available during startup and if the WebView
// did not acknowledge a previous close request.
func (a *App) requestExit(emit func(uint64), ask func(runtime.MessageDialogOptions) (string, error)) bool {
	settings := a.exitSettings()
	a.exitMu.Lock()
	if a.exitApproved {
		a.exitApproved = false
		a.exitMu.Unlock()
		return false
	}
	if !settings.ConfirmExit {
		a.exitPending = 0
		a.exitMu.Unlock()
		return false
	}
	if !a.exitUIReady || (a.exitPending != 0 && !a.exitShown && time.Since(a.exitRequestedAt) >= 3*time.Second) {
		a.exitPending = 0
		a.exitMu.Unlock()
		return a.preventExit(ask)
	}
	if a.exitPending == 0 {
		a.exitSequence++
		a.exitPending = a.exitSequence
		a.exitRequestedAt = time.Now()
		a.exitShown = false
	}
	id := a.exitPending
	a.exitMu.Unlock()
	emit(id)
	return true
}

func (a *App) ExitDialogShown(id uint64) bool {
	a.exitMu.Lock()
	defer a.exitMu.Unlock()
	if id == 0 || a.exitPending != id {
		return false
	}
	a.exitShown = true
	return true
}

func (a *App) RespondExitDialog(id uint64, approved bool) {
	a.resolveExitDialog(id, approved, func() { go runtime.Quit(a.ctx) })
}

func (a *App) resolveExitDialog(id uint64, approved bool, quit func()) {
	a.exitMu.Lock()
	if id == 0 || a.exitPending != id || !a.exitShown {
		a.exitMu.Unlock()
		return
	}
	a.exitPending = 0
	a.exitApproved = approved
	a.exitMu.Unlock()
	if approved {
		quit()
	}
}

func (a *App) exitSettings() Settings {
	settings := defaultSettings()
	// Startup may still be in progress. Do not read the store before it is published.
	ready := a.ready == nil
	if a.ready != nil {
		select {
		case <-a.ready:
			ready = true
		default:
		}
	}
	if ready && a.store != nil {
		settings = a.store.GetSnapshot().Settings
	}
	return settings
}

func (a *App) preventExit(ask func(runtime.MessageDialogOptions) (string, error)) bool {
	settings := a.exitSettings()
	if !settings.ConfirmExit {
		return false
	}
	message := "Закрыть NephilTerm? Все открытые сессии будут завершены."
	if settings.Language == "en" {
		message = "Close NephilTerm? All open sessions will be ended."
	}
	answer, err := ask(runtime.MessageDialogOptions{
		Type: runtime.QuestionDialog, Title: "NephilTerm", Message: message,
		Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No",
	})
	// Cancel on an error, a negative answer or dismissal.
	return err != nil || answer != "Yes"
}

func (a *App) shutdown(ctx context.Context) {
	if a.ssh != nil {
		a.ssh.CloseAll()
	}
	if a.local != nil {
		a.local.CloseAll()
	}
}

func (a *App) GetState() (ConnectionStore, error) {
	if a.ready != nil {
		select {
		case <-a.ready:
		case <-time.After(15 * time.Second):
			return ConnectionStore{}, errors.New("Application startup timed out")
		}
	}
	if a.startupError != nil {
		return ConnectionStore{}, a.startupError
	}
	if a.store == nil {
		return ConnectionStore{}, errors.New("app not ready")
	}
	return a.store.GetSnapshot(), nil
}

func (a *App) SaveSettings(settings Settings) error {
	return a.store.UpdateSettings(settings)
}

func (a *App) SaveStore(folders []Folder, profiles []Profile) error {
	if err := validateFolders(folders, profiles); err != nil {
		return err
	}
	a.ssh.profileMu.Lock()
	defer a.ssh.profileMu.Unlock()
	old := a.store.GetSnapshot().Profiles
	// First invalidate credentials that no longer belong to the target, then publish the new profiles.
	if err := a.secret.Reconcile(old, profiles); err != nil {
		return fmt.Errorf("SAVE_SECRET: %w", err)
	}
	return a.store.SetProfiles(folders, profiles)
}
func (a *App) SetProfileSecret(profileID, secret string) error {
	a.ssh.profileMu.Lock()
	defer a.ssh.profileMu.Unlock()
	if _, ok := a.store.ProfileByID(profileID); !ok {
		return errorsProfileNotFound()
	}
	return a.secret.Set(profileID, secret)
}

func (a *App) SearchServers(query string) []Profile {
	return SearchProfiles(a.store, query)
}

func (a *App) ConnectProfile(profileID string) (string, error) {
	return a.ssh.Connect(a.ctx, profileID)
}

func (a *App) ConnectProfileWithSecret(profileID, secret string, remember bool, expected Profile) (string, error) {
	return a.ssh.ConnectWithSecretForProfile(a.ctx, profileID, secret, remember, expected)
}

func (a *App) ReconnectSession(sessionID string) (string, error) {
	return a.ssh.Reconnect(a.ctx, sessionID)
}
func (a *App) ReconnectSessionWithSecret(sessionID, secret string, remember bool) (string, error) {
	return a.ssh.ReconnectWithSecret(a.ctx, sessionID, secret, remember)
}
func (a *App) AnswerSSHQuestion(id, text string, usePassword, cancel bool) error {
	return a.ssh.AnswerQuestion(id, text, usePassword, cancel)
}

func (a *App) WriteTerminal(sessionID, data string) error {
	if err := a.local.Write(sessionID, data); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return a.ssh.Write(sessionID, data)
}

func (a *App) ResizeTerminal(sessionID string, cols, rows int) error {
	if err := a.local.Resize(sessionID, cols, rows); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return a.ssh.Resize(sessionID, cols, rows)
}

func (a *App) CloseSession(sessionID string) error {
	_ = a.local.Close(sessionID)
	return a.ssh.Close(sessionID)
}

func (a *App) StartLocal(shell string) (string, error) {
	return a.local.Start(a.ctx, shell)
}

func (a *App) ExportConnectionsJSON() (string, error) {
	return ExportConnections(a.store)
}

func (a *App) ImportConnectionsJSON(jsonText string, merge bool) error {
	if !merge {
		return errors.New("IMPORT_REPLACE_CONFIRM_REQUIRED")
	}
	bundle, format, err := ParseImportFile("import.json", []byte(jsonText))
	if err != nil {
		return err
	}
	dup := DupPolicySkip
	if merge {
		dup = DupPolicyAdd
	}
	a.ssh.profileMu.Lock()
	defer a.ssh.profileMu.Unlock()
	_, err = applyImportBeforeSave(a.store, bundle, format, !merge, dup, a.secret.Reconcile)
	return err
}

func (a *App) ExportConnectionsDialog() error {
	text, err := ExportConnections(a.store)
	if err != nil {
		return err
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export connections",
		DefaultFilename: "nephilterm-connections.json",
		Filters:         []runtime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return err
	}
	return writeText(path, text)
}

func (a *App) PickImportFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Import connections",
		Filters: []runtime.FileFilter{
			{DisplayName: "Supported", Pattern: "*.json;*.reg;*.ini;*.mxtsessions"},
			{DisplayName: "NephilTerm JSON", Pattern: "*.json"},
			{DisplayName: "PuTTY sessions", Pattern: "*.reg"},
			{DisplayName: "MobaXterm", Pattern: "*.ini;*.mxtsessions"},
		},
	})
}

func (a *App) PreviewImportPath(path string, appendMode bool) (ImportPreview, error) {
	if a.store == nil {
		return ImportPreview{}, errors.New("app not ready")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ImportPreview{}, err
	}
	bundle, format, err := ParseImportFile(path, b)
	if err != nil {
		return ImportPreview{}, err
	}
	if err := validateFolders(bundle.Folders, bundle.Profiles); err != nil {
		return ImportPreview{}, err
	}
	preview := PreviewImport(a.store, bundle, format, appendMode)
	if !appendMode {
		preview = importReplacementPreview(preview, b, a.store.GetSnapshot())
	}
	return preview, nil
}

func (a *App) ImportFromPath(path string, replace bool, duplicatePolicy string) (ImportResult, error) {
	if replace {
		return ImportResult{}, errors.New("IMPORT_REPLACE_CONFIRM_REQUIRED")
	}
	return a.importFromPath(path, false, duplicatePolicy, "")
}

func (a *App) ImportConfirmedReplacement(path, confirmation string) (ImportResult, error) {
	if confirmation == "" {
		return ImportResult{}, errors.New("IMPORT_REPLACE_CONFIRM_REQUIRED")
	}
	return a.importFromPath(path, true, DupPolicySkip, confirmation)
}

func (a *App) importFromPath(path string, replace bool, duplicatePolicy, confirmation string) (ImportResult, error) {
	if a.store == nil {
		return ImportResult{}, errors.New("app not ready")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ImportResult{}, err
	}
	bundle, format, err := ParseImportFile(path, b)
	if err != nil {
		return ImportResult{}, err
	}
	a.ssh.profileMu.Lock()
	defer a.ssh.profileMu.Unlock()
	if replace && confirmation != importReplacementPreview(ImportPreview{}, b, a.store.GetSnapshot()).Confirmation {
		return ImportResult{}, errors.New("IMPORT_PREVIEW_CHANGED")
	}
	return applyImportBeforeSave(a.store, bundle, format, replace, duplicatePolicy, a.secret.Reconcile)
}

func (a *App) ImportConnectionsDialog(merge bool) error {
	if !merge {
		return errors.New("IMPORT_REPLACE_CONFIRM_REQUIRED")
	}
	path, err := a.PickImportFile()
	if err != nil || path == "" {
		return err
	}
	dup := DupPolicySkip
	if merge {
		dup = DupPolicyAdd
	}
	_, err = a.ImportFromPath(path, !merge, dup)
	return err
}

func (a *App) SftpList(sessionID, path string) (SFTPDirectory, error) {
	return SftpListDirectory(a.ssh, sessionID, path)
}

func (a *App) SftpDownload(sessionID, remotePath, localPath string) error {
	return SftpDownload(a.ssh, sessionID, remotePath, localPath)
}

func (a *App) SftpUpload(sessionID, localPath, remotePath string, overwrite bool) error {
	return SftpUploadChecked(a.ssh, sessionID, localPath, remotePath, overwrite)
}

func (a *App) folderProgress(sessionID, transferID string) func(FolderTransferProgress) {
	return func(progress FolderTransferProgress) {
		a.ssh.emit(a.ctx, "sftp:folderProgress", map[string]interface{}{"sessionId": sessionID, "transferId": transferID, "progress": progress})
	}
}
func (a *App) SftpDownloadFolder(sessionID, remoteFolder, localParent, transferID string, overwrite bool) (FolderTransferResult, error) {
	return SftpDownloadFolder(a.ssh, sessionID, remoteFolder, localParent, overwrite, a.folderProgress(sessionID, transferID))
}
func (a *App) SftpUploadFolder(sessionID, localFolder, remoteParent, transferID string, overwrite bool) (FolderTransferResult, error) {
	return SftpUploadFolder(a.ssh, sessionID, localFolder, remoteParent, overwrite, a.folderProgress(sessionID, transferID))
}
func (a *App) SftpLocalList(directory string) (SFTPDirectory, error) {
	if directory == "" {
		var err error
		directory, err = os.UserHomeDir()
		if err != nil {
			return SFTPDirectory{}, err
		}
	}
	return localSftpList(directory)
}
func (a *App) SftpPreviewTransfer(sessionID, direction string, sources []string, destination string, saveAs bool) (TransferPreview, error) {
	return SftpPreviewTransfer(a.ssh, sessionID, direction, sources, destination, saveAs)
}
func (a *App) SftpBatchTransfer(sessionID, direction string, sources []string, destination string, saveAs bool, token string, replace []string, transferID string) (FolderTransferResult, error) {
	return SftpBatchTransfer(a.ssh, sessionID, direction, sources, destination, saveAs, token, replace, a.folderProgress(sessionID, transferID))
}
func (a *App) PickFolder() (string, error) {
	title := "Выберите папку"
	if a.store != nil && a.store.GetSnapshot().Settings.Language == "en" {
		title = "Select folder"
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: title})
}

func (a *App) SftpDelete(sessionID, remotePath string) error {
	return SftpDelete(a.ssh, sessionID, remotePath)
}

func (a *App) SftpRename(sessionID, oldPath, newPath string) error {
	return SftpRename(a.ssh, sessionID, oldPath, newPath)
}

func (a *App) SftpChmod(sessionID, remotePath, mode string) error {
	return SftpChmod(a.ssh, sessionID, remotePath, mode)
}

// Check locally whether the selected private key actually requires a passphrase.
func (a *App) PrivateKeyNeedsPassphrase(path string) (bool, error) {
	_, err := loadSigner(path, "")
	if err != nil && err.Error() == "AUTH_REQUIRED" {
		return true, nil
	}
	return false, err
}
func (a *App) PickKeyFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "SSH private key",
		Filters: []runtime.FileFilter{
			{DisplayName: "Key files", Pattern: "*"},
		},
	})
}

func (a *App) PickOpenFiles() ([]string, error) {
	title := "Выберите файлы"
	if a.store != nil && a.store.GetSnapshot().Settings.Language == "en" {
		title = "Select files"
	}
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{Title: title})
}

func (a *App) PickOpenFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Select file"})
}

func (a *App) PickSaveFile(defaultName string) (string, error) {
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "Save file", DefaultFilename: defaultName})
}

// Save only the displayed terminal text, independently of automatic session logs.
func (a *App) SaveTerminalOutput(path, text string) error {
	if path == "" {
		return errors.New("file path is empty")
	}
	return writeText(path, text)
}

func (a *App) PickRemoteSaveName() (string, error) {
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "Local destination"})
}

func writeText(path, text string) error {
	return os.WriteFile(path, []byte(text), 0o600)
}

const (
	projectRepositoryURL = "https://github.com/Hyacinth55/NephilTerm"
	projectCopyright     = "Copyright (c) 2026 Hyacinth55"
)

//go:embed LICENSE
var projectLicenseText string

//go:embed THIRD_PARTY_NOTICES.txt
var thirdPartyNoticesText string

type AppInfo struct {
	Version             string `json:"version"`
	RepositoryURL       string `json:"repositoryURL"`
	Copyright           string `json:"copyright"`
	DataDir             string `json:"dataDir"`
	DefaultLogDirectory string `json:"defaultLogDirectory"`
}

func (a *App) GetAppInfo() AppInfo {
	dir := ""
	if a.store != nil {
		dir = a.store.DataDir()
	}
	return AppInfo{
		Version:             "1.2",
		RepositoryURL:       projectRepositoryURL,
		Copyright:           projectCopyright,
		DataDir:             dir,
		DefaultLogDirectory: DefaultLogDirectory(),
	}
}

// Open only the project's fixed repository URL, never arbitrary terminal input.
func (a *App) OpenProjectRepository() {
	runtime.BrowserOpenURL(a.ctx, projectRepositoryURL)
}

func (a *App) GetLicenseNotices() string {
	return projectLicenseText + "\n\n" + thirdPartyNoticesText
}

func (a *App) PickLogFolder() (string, error) {
	start := DefaultLogDirectory()
	if a.store != nil {
		start = ResolveLogDirectory(a.store.GetSnapshot().Settings.LogDirectory)
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Папка логов сессий",
		DefaultDirectory: start,
	})
}

func (a *App) TestProfile(profileID string) error {
	a.ssh.profileMu.Lock()
	p, ok := a.store.ProfileByID(profileID)
	if !ok {
		a.ssh.profileMu.Unlock()
		return errorsProfileNotFound()
	}
	pass, err := a.secret.Get(profileID)
	a.ssh.profileMu.Unlock()
	if err != nil {
		return fmt.Errorf("SECRET_READ: %w", err)
	}
	client, _, err := a.ssh.dialProfile(a.ctx, p, pass, promptHostKey(a.ctx))
	if err != nil {
		return err
	}
	shell, stdin, output, err := startShellTimed(client, sshShellTimeout)
	if err != nil {
		_ = client.Close()
		return fmt.Errorf("SHELL: %w", err)
	}
	_ = client.Close()
	_ = output.Close()
	_ = stdin.Close()
	_ = shell.Close()
	return nil
}

func (a *App) TestProfileDraft(p Profile, secret string) error {
	if err := ValidateConnectProfile(p); err != nil {
		return fmt.Errorf("PROFILE_INVALID: %w", err)
	}
	if secret == "" {
		a.ssh.profileMu.Lock()
		var err error
		if old, ok := a.store.ProfileByID(p.ID); ok && sameCredentialsTarget(old, p) {
			secret, err = a.secret.Get(p.ID)
		}
		a.ssh.profileMu.Unlock()
		if err != nil {
			return fmt.Errorf("SECRET_READ: %w", err)
		}
	}
	if p.AuthType == "password" && secret == "" {
		return errors.New("AUTH_REQUIRED")
	}
	client, _, err := a.ssh.dialProfile(a.ctx, p, secret, promptHostKey(a.ctx))
	if err != nil {
		return err
	}
	shell, stdin, output, err := startShellTimed(client, sshShellTimeout)
	if err != nil {
		_ = client.Close()
		return fmt.Errorf("SHELL: %w", err)
	}
	_ = client.Close()
	_ = output.Close()
	_ = stdin.Close()
	_ = shell.Close()
	return nil
}

func errorsProfileNotFound() error  { return errors.New("profile not found") }
func errorsPasswordRequired() error { return errors.New("password required") }
