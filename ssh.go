package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"math/big"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/ssh"
)

const (
	sshDialTimeout      = 15 * time.Second
	sshHandshakeTimeout = 60 * time.Second
	sshShellTimeout     = 20 * time.Second
	sshQuestionTimeout  = 2 * time.Minute
	sshCwdTimeout       = 4 * time.Second
)

type sshSession struct {
	id, profileID, title string
	profile              Profile
	ctx                  context.Context
	client               *ssh.Client
	shell                *ssh.Session
	stdin                io.WriteCloser
	output               io.ReadCloser
	keepCancel           context.CancelFunc
	log                  *SessionLogger

	mu       sync.Mutex
	closed   bool
	cwdQuery bool
}
type secretProvider interface {
	Get(string) (string, error)
	Set(string, string) error
}
type sshQuestion struct {
	ID             string `json:"id"`
	ProfileID      string `json:"profileId"`
	Title          string `json:"title"`
	Address        string `json:"address"`
	Question       string `json:"question"`
	CanUsePassword bool   `json:"canUsePassword"`
}
type sshQuestionAnswer struct {
	text                string
	usePassword, cancel bool
}
type pendingSSHQuestion struct {
	answer         chan sshQuestionAnswer
	canUsePassword bool
}
type keyboardPrompt func(name, instruction, question string) (string, error)

type SSHManager struct {
	mu         sync.Mutex
	profileMu  sync.Mutex
	sessions   map[string]*sshSession
	secrets    secretProvider
	emit       func(context.Context, string, ...interface{})
	hostPrompt func(context.Context) hostKeyPrompt
	store      *Store
	questionMu sync.Mutex
	questions  map[string]pendingSSHQuestion
}

func NewSSHManager(store *Store, secrets secretProvider) *SSHManager {
	return &SSHManager{sessions: map[string]*sshSession{}, store: store, secrets: secrets, emit: runtime.EventsEmit, hostPrompt: promptHostKey, questions: map[string]pendingSSHQuestion{}}
}
func promptHostKey(ctx context.Context) hostKeyPrompt {
	return func(host, fp string) bool {
		answer, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{Type: runtime.QuestionDialog, Title: "SSH host key", Message: host + "\n" + fp + "\n\nTrust this server key? / Доверять ключу сервера?", Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No"})
		return err == nil && answer == "Yes"
	}
}
func (m *SSHManager) Connect(ctx context.Context, profileID string) (string, error) {
	return m.connect(ctx, profileID, "", false, true, nil)
}
func (m *SSHManager) ConnectWithSecret(ctx context.Context, profileID, secret string, remember bool) (string, error) {
	return m.connect(ctx, profileID, secret, remember, false, nil)
}
func (m *SSHManager) ConnectWithSecretForProfile(ctx context.Context, profileID, secret string, remember bool, expected Profile) (string, error) {
	return m.connect(ctx, profileID, secret, remember, false, &expected)
}
func (m *SSHManager) connect(ctx context.Context, profileID, secret string, remember, stored bool, expected *Profile) (string, error) {
	m.profileMu.Lock()
	p, ok := m.store.ProfileByID(profileID)
	if ok && expected != nil && !sameCredentialsTarget(p, *expected) {
		m.profileMu.Unlock()
		return "", fmt.Errorf("PROFILE_CHANGED: connection details changed; open the server from the server list")
	}
	if !ok {
		m.profileMu.Unlock()
		return "", fmt.Errorf("PROFILE_INCOMPLETE: profile not found")
	}
	if stored {
		var err error
		secret, err = m.secrets.Get(profileID)
		if err != nil {
			m.profileMu.Unlock()
			return "", fmt.Errorf("SECRET_READ: %w", err)
		}
	}
	m.profileMu.Unlock()

	if err := ValidateConnectProfile(p); err != nil {
		return "", fmt.Errorf("PROFILE_INVALID: %w", err)
	}
	if p.AuthType == "password" && secret == "" {
		return "", fmt.Errorf("AUTH_REQUIRED")
	}
	stage := func(name string) { m.emit(ctx, "connection:stage", map[string]string{"id": profileID, "stage": name}) }
	stage("stageNetwork")
	confirm := m.hostPrompt(ctx)
	client, rememberAllowed, err := m.dialProfile(ctx, p, secret, func(host, fp string) bool { stage("stageHost"); return confirm != nil && confirm(host, fp) })
	if err != nil {
		return "", err
	}
	stage("stageShell")
	shell, stdin, output, err := startShellTimed(client, sshShellTimeout)
	if err != nil {
		client.Close()
		return "", fmt.Errorf("SHELL: %w", err)
	}
	st := m.store.GetSnapshot().Settings
	var logWarning string
	if st.LogEnabled {
		stage("stageLog")
	}
	logger, err := m.store.openSessionLog(p.Name)
	if err != nil {
		logWarning = fmt.Sprintf("SESSION_LOG: %v", err)
	}
	id := newID()
	// Credential persistence is optional and must not destroy an authenticated terminal.
	var saveWarning string
	if remember && !rememberAllowed {
		saveWarning = "SAVE_SECRET: interactive answer differed from the connection password; password was not stored"
	} else if remember {
		m.profileMu.Lock()
		current, exists := m.store.ProfileByID(profileID)
		if !exists || !sameCredentialsTarget(p, current) {
			saveWarning = "SAVE_SECRET: connection details changed; password was not stored"
		} else if err := m.secrets.Set(profileID, secret); err != nil {
			saveWarning = fmt.Sprintf("SAVE_SECRET: %v", err)
		}
		m.profileMu.Unlock()
	}
	kaCtx, cancel := context.WithCancel(context.Background())
	sess := &sshSession{id: id, profileID: profileID, title: p.Name, profile: p, ctx: ctx, client: client, shell: shell, stdin: stdin, output: output, log: logger, keepCancel: cancel}
	m.mu.Lock()
	m.sessions[id] = sess
	m.mu.Unlock()
	// Only the common setting is used. A zero value disables the keepalive
	// worker; open sessions retain their chosen interval until reconnect.
	if st.DefaultKeepAlive > 0 {
		go keepAliveLoop(kaCtx, client, time.Duration(st.DefaultKeepAlive)*time.Second)
	}
	go m.pumpOutput(ctx, sess)
	m.emit(ctx, "session:opened", map[string]string{"id": id, "title": p.Name, "type": "ssh"})
	if warning := strings.TrimSpace(strings.Join([]string{logWarning, saveWarning}, "\n")); warning != "" {
		m.emit(ctx, "term:error", map[string]string{"id": id, "error": warning})
	}
	return id, nil
}
func (m *SSHManager) get(id string) (*sshSession, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok {
		return nil, fmt.Errorf("session not found")
	}
	return s, nil
}
func (m *SSHManager) Reconnect(ctx context.Context, oldID string) (string, error) {
	return m.reconnect(ctx, oldID, "", false, true)
}
func (m *SSHManager) ReconnectWithSecret(ctx context.Context, oldID, secret string, remember bool) (string, error) {
	return m.reconnect(ctx, oldID, secret, remember, false)
}
func (m *SSHManager) reconnect(ctx context.Context, oldID, secret string, remember, stored bool) (string, error) {
	old, err := m.get(oldID)
	if err != nil {
		return "", err
	}
	id, err := m.connect(ctx, old.profileID, secret, remember, stored, &old.profile)
	if err == nil {
		_ = m.Close(oldID)
	}
	return id, err
}

// Ask about a single hidden interactive server question. Never automatically
// return the login password; only an explicit user choice may reuse it.
func (m *SSHManager) askQuestion(ctx context.Context, p Profile, question, initialPassword string) (string, error) {
	if len(question) > 4096 {
		return "", fmt.Errorf("INTERACTIVE_UNSUPPORTED: question too long")
	}
	id := newID()
	ch := make(chan sshQuestionAnswer, 1)
	m.questionMu.Lock()
	m.questions[id] = pendingSSHQuestion{answer: ch, canUsePassword: initialPassword != ""}
	m.questionMu.Unlock()
	defer func() {
		m.questionMu.Lock()
		delete(m.questions, id)
		m.questionMu.Unlock()
		m.emit(ctx, "auth:questionClosed", map[string]string{"id": id})
	}()
	m.emit(ctx, "connection:stage", map[string]string{"id": p.ID, "stage": "stageQuestion"})
	m.emit(ctx, "auth:question", sshQuestion{ID: id, ProfileID: p.ID, Title: p.Name, Address: p.Username + "@" + net.JoinHostPort(stringsTrimHost(p.Host), fmt.Sprint(p.Port)), Question: question, CanUsePassword: initialPassword != ""})
	timer := time.NewTimer(sshQuestionTimeout)
	defer timer.Stop()
	select {
	case a := <-ch:
		if a.cancel {
			return "", fmt.Errorf("INTERACTIVE_CANCELLED")
		}
		if a.usePassword {
			return initialPassword, nil
		}
		return a.text, nil
	case <-ctx.Done():
		return "", fmt.Errorf("INTERACTIVE_CANCELLED")
	case <-timer.C:
		return "", fmt.Errorf("INTERACTIVE_TIMEOUT")
	}
}

func (m *SSHManager) AnswerQuestion(id, text string, usePassword, cancel bool) error {
	m.questionMu.Lock()
	defer m.questionMu.Unlock()
	q, ok := m.questions[id]
	if !ok {
		return fmt.Errorf("INTERACTIVE_EXPIRED")
	}
	if usePassword && !q.canUsePassword {
		return fmt.Errorf("INTERACTIVE_PASSWORD_UNAVAILABLE")
	}
	delete(m.questions, id)
	q.answer <- sshQuestionAnswer{text: text, usePassword: usePassword, cancel: cancel}
	return nil
}

func (m *SSHManager) dialProfile(ctx context.Context, p Profile, secret string, hostPrompt hostKeyPrompt) (*ssh.Client, bool, error) {
	rememberAllowed := true
	client, err := dialSSH(p, secret, m.store.KnownHostsPath(), hostPrompt, func(_, _, question string) (string, error) {
		answer, err := m.askQuestion(ctx, p, question, secret)
		if answer != secret {
			rememberAllowed = false
		}
		return answer, err
	})
	return client, rememberAllowed, err
}

func (m *SSHManager) Write(id, data string) error {
	s, err := m.get(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	closed := s.closed
	stdin := s.stdin
	s.mu.Unlock()
	if closed {
		return fmt.Errorf("session disconnected")
	}
	_, err = stdin.Write([]byte(data))
	if err != nil {
		return err
	}
	return nil
}
func (m *SSHManager) Resize(id string, cols, rows int) error {
	if cols < 2 || rows < 1 {
		return nil
	}
	s, err := m.get(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return fmt.Errorf("session disconnected")
	}
	return s.shell.WindowChange(rows, cols)
}
func (m *SSHManager) Client(id string) (*ssh.Client, error) {
	s, err := m.get(id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, fmt.Errorf("session disconnected")
	}
	return s.client, nil
}

// One interactive PTY per SSH connection is opened by startShell. On Linux
// OpenSSH, commands executed without a PTY on a separate channel share the
// per-connection sshd parent. Identify that parent's unique PTY session leader
// (not a foreground child command), and read its actual cwd. Never send a
// command into the user's live terminal or choose another connection's process.
// The explicit marker and NUL terminator also preserve spaces and newlines in
// path names and allow harmless shell-startup output before the result.
const terminalCwdMarker = "NEPHILTERM_CWD\x00"
const terminalCwdCommand = `exec /bin/sh -c '
read_stat() {
  stat=$(cat "$1" 2>/dev/null) || return 1
  rest=${stat##*) }
  set -- $rest
  [ "$#" -ge 5 ] || return 1
  ppid=$2; sid=$4; tty=$5
}
read_stat /proc/$$/stat || exit 1
parent=$ppid
[ "$tty" = 0 ] || exit 1
IFS= read -r daemon < /proc/$parent/comm || exit 1
case $daemon in sshd|sshd-session) ;; *) exit 1 ;; esac
children=$(cat /proc/$parent/task/$parent/children 2>/dev/null) ||
  children=$(ps -o pid= --ppid "$parent" 2>/dev/null) || exit 1
candidate=
for pid in $children; do
  case $pid in *[!0-9]*|"") continue ;; esac
  read_stat /proc/$pid/stat || continue
  if [ "$ppid" = "$parent" ] && [ "$sid" = "$pid" ] && [ "$tty" != 0 ]; then
    [ -z "$candidate" ] || exit 1
    candidate=$pid
  fi
done
[ -n "$candidate" ] || exit 1
printf "NEPHILTERM_CWD\000"
readlink -z /proc/$candidate/cwd || exit 1
read_stat /proc/$candidate/stat || exit 1
[ "$ppid" = "$parent" ] && [ "$sid" = "$candidate" ] && [ "$tty" != 0 ]
'`

// Cap output from this background command independently of terminal output.
type cwdOutput struct{ buf bytes.Buffer }

func (w *cwdOutput) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > 65536 {
		return 0, fmt.Errorf("working directory response too large")
	}
	return w.buf.Write(p)
}

func parseTerminalWorkingDir(output []byte) (string, error) {
	i := bytes.LastIndex(output, []byte(terminalCwdMarker))
	if i < 0 {
		return "", fmt.Errorf("terminal directory unavailable")
	}
	raw := output[i+len(terminalCwdMarker):]
	if len(raw) < 2 || raw[len(raw)-1] != 0 || raw[0] != '/' || bytes.IndexByte(raw[:len(raw)-1], 0) >= 0 || !utf8.Valid(raw[:len(raw)-1]) {
		return "", fmt.Errorf("invalid terminal directory")
	}
	return string(raw[:len(raw)-1]), nil
}

func terminalWorkingDir(ctx context.Context, client *ssh.Client) (string, error) {
	command, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer command.Close()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = command.Close() // Close this exec channel, never the SSH connection.
		case <-done:
		}
	}()
	var output cwdOutput
	command.Stdout = &output
	command.Stderr = io.Discard
	if err := command.Run(terminalCwdCommand); err != nil {
		return "", err
	}
	return parseTerminalWorkingDir(output.buf.Bytes())
}

// Bound repeated requests per connection even if a channel-open request stalls.
func (m *SSHManager) TerminalWorkingDir(id string) (string, error) {
	s, err := m.get(id)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	if s.closed || s.cwdQuery {
		s.mu.Unlock()
		return "", fmt.Errorf("terminal directory unavailable")
	}
	s.cwdQuery = true
	s.mu.Unlock()

	type result struct {
		path string
		err  error
	}
	results := make(chan result, 1)
	ctx, cancel := context.WithTimeout(context.Background(), sshCwdTimeout)
	defer cancel()
	go func() {
		path, err := terminalWorkingDir(ctx, s.client)
		s.mu.Lock()
		s.cwdQuery = false
		closed := s.closed
		s.mu.Unlock()
		if closed {
			err = fmt.Errorf("session disconnected")
		}
		results <- result{path, err}
	}()
	select {
	case r := <-results:
		return r.path, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (s *sshSession) disconnect() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.mu.Unlock()
	s.keepCancel()
	_ = s.client.Close()
	_ = s.output.Close()
	_ = s.stdin.Close()
	if s.log != nil {
		_ = s.log.Close()
	}
}
func (m *SSHManager) Close(id string) error {
	m.mu.Lock()
	s := m.sessions[id]
	delete(m.sessions, id)
	m.mu.Unlock()
	if s != nil {
		s.disconnect()
	}
	return nil
}
func (m *SSHManager) CloseAll() {
	m.questionMu.Lock()
	for id, q := range m.questions {
		delete(m.questions, id)
		q.answer <- sshQuestionAnswer{cancel: true}
	}
	m.questionMu.Unlock()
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
func (m *SSHManager) pumpOutput(ctx context.Context, s *sshSession) {
	buf := make([]byte, 32*1024)
	for {
		n, err := s.output.Read(buf)
		if n > 0 {
			if s.log != nil {
				if e := s.log.Write(buf[:n]); e != nil {
					m.emit(ctx, "term:error", map[string]string{"id": s.id, "error": "log: " + e.Error()})
				}
			}
			m.emit(ctx, "term:output", map[string]string{"id": s.id, "data": base64.StdEncoding.EncodeToString(buf[:n])})
		}
		if err != nil {
			s.disconnect()
			msg := ""
			if !errors.Is(err, io.EOF) {
				msg = err.Error()
			}
			m.emit(ctx, "term:closed", map[string]string{"id": s.id, "error": msg})
			return
		}
	}
}
func dialSSH(p Profile, password, knownHosts string, confirm hostKeyPrompt, prompts ...keyboardPrompt) (*ssh.Client, error) {
	var auths []ssh.AuthMethod
	var conn net.Conn
	var promptErr error
	asked := false
	if p.AuthType == "key" {
		signer, err := loadSigner(p.KeyPath, password)
		if err != nil {
			if strings.Contains(err.Error(), "AUTH_REQUIRED") {
				return nil, err
			}
			if strings.Contains(strings.ToLower(err.Error()), "incorrect password") || strings.Contains(strings.ToLower(err.Error()), "incorrect passphrase") {
				return nil, fmt.Errorf("KEY_PASSPHRASE_INVALID: %w", err)
			}
			return nil, fmt.Errorf("PRIVATE_KEY: %w", err)
		}
		auths = append(auths, ssh.PublicKeys(signer))
	} else {
		auths = append(auths, ssh.Password(password))
		if len(prompts) > 0 && prompts[0] != nil {
			auths = append(auths, ssh.KeyboardInteractive(func(name, instruction string, questions []string, echo []bool) ([]string, error) {
				if asked || len(questions) != 1 || len(echo) != 1 || echo[0] {
					promptErr = fmt.Errorf("INTERACTIVE_UNSUPPORTED: expected one hidden password question")
					return nil, promptErr
				}
				asked = true
				// Network handshake remains bounded, but allow the user time
				// to read and explicitly answer the server's question.
				if conn != nil {
					_ = conn.SetDeadline(time.Now().Add(sshQuestionTimeout + sshHandshakeTimeout))
				}
				question := strings.TrimSpace(strings.Join([]string{name, instruction, questions[0]}, "\n"))
				answer, err := prompts[0](name, instruction, question)
				if conn != nil {
					_ = conn.SetDeadline(time.Now().Add(sshHandshakeTimeout))
				}
				if err != nil {
					promptErr = err
					return nil, err
				}
				return []string{answer}, nil
			}))
		}
	}
	address := net.JoinHostPort(stringsTrimHost(p.Host), fmt.Sprint(p.Port))
	cfg := &ssh.ClientConfig{User: p.Username, Auth: auths, HostKeyCallback: hostKeyCallback(knownHosts, confirm), Timeout: sshDialTimeout}
	var err error
	conn, err = net.DialTimeout("tcp", address, cfg.Timeout)
	if err != nil {
		return nil, fmt.Errorf("NETWORK: %s: %w", address, err)
	}
	_ = conn.SetDeadline(time.Now().Add(sshHandshakeTimeout))
	c, chans, reqs, err := ssh.NewClientConn(conn, address, cfg)
	clear(auths)
	cfg.Auth = nil
	password = ""
	if err != nil {
		conn.Close()
		if promptErr != nil {
			return nil, promptErr
		}
		var ne net.Error
		if strings.Contains(err.Error(), "HOST_KEY_") {
			return nil, err
		}
		if errors.As(err, &ne) && ne.Timeout() {
			return nil, fmt.Errorf("HANDSHAKE_TIMEOUT: %w", err)
		}
		if strings.Contains(strings.ToLower(err.Error()), "unable to authenticate") {
			if p.AuthType == "key" {
				return nil, fmt.Errorf("KEY_REJECTED: %w", err)
			}
			return nil, fmt.Errorf("AUTH_FAILED: %w", err)
		}
		return nil, fmt.Errorf("SSH_HANDSHAKE: %w", err)
	}
	_ = conn.SetDeadline(time.Time{})
	return ssh.NewClient(c, chans, reqs), nil
}
func stringsTrimHost(host string) string {
	if len(host) > 2 && host[0] == '[' && host[len(host)-1] == ']' {
		return host[1 : len(host)-1]
	}
	return host
}
func loadSigner(path, password string) (ssh.Signer, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if bytes.HasPrefix(raw, []byte("PuTTY-User-Key-File-")) {
		return parsePPK(raw, password)
	}
	signer, err := ssh.ParsePrivateKey(raw)
	if err == nil {
		return signer, nil
	}
	var missing *ssh.PassphraseMissingError
	if errors.As(err, &missing) {
		if password == "" {
			return nil, fmt.Errorf("AUTH_REQUIRED")
		}
		return ssh.ParsePrivateKeyWithPassphrase(raw, []byte(password))
	}
	return nil, err
}

// Bound all channel/PTY/shell requests, not just the TCP/SSH handshake.
func startShellTimed(client *ssh.Client, timeout time.Duration) (*ssh.Session, io.WriteCloser, io.ReadCloser, error) {
	type result struct {
		shell  *ssh.Session
		stdin  io.WriteCloser
		output io.ReadCloser
		err    error
	}
	done := make(chan result, 1)
	go func() { a, b, c, e := startShell(client); done <- result{a, b, c, e} }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case r := <-done:
		return r.shell, r.stdin, r.output, r.err
	case <-timer.C:
		_ = client.Close() // Unblocks outstanding SSH requests.
		r := <-done
		if r.output != nil {
			_ = r.output.Close()
		}
		if r.stdin != nil {
			_ = r.stdin.Close()
		}
		if r.shell != nil {
			_ = r.shell.Close()
		}
		return nil, nil, nil, fmt.Errorf("timeout opening shell after %s", timeout)
	}
}
func startShell(client *ssh.Client) (*ssh.Session, io.WriteCloser, io.ReadCloser, error) {
	shell, err := client.NewSession()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("session channel: %w", err)
	}
	stdin, err := shell.StdinPipe()
	if err != nil {
		shell.Close()
		return nil, nil, nil, err
	}
	reader, writer := io.Pipe()
	shell.Stdout = writer
	shell.Stderr = writer
	modes := ssh.TerminalModes{ssh.ECHO: 1, ssh.TTY_OP_ISPEED: 14400, ssh.TTY_OP_OSPEED: 14400}
	if err = shell.RequestPty("xterm-256color", 40, 120, modes); err != nil {
		shell.Close()
		reader.Close()
		writer.Close()
		return nil, nil, nil, fmt.Errorf("PTY: %w", err)
	}
	if err = shell.Shell(); err != nil {
		shell.Close()
		reader.Close()
		writer.Close()
		return nil, nil, nil, fmt.Errorf("shell request: %w", err)
	}
	go func() { err := shell.Wait(); _ = writer.CloseWithError(err) }()
	return shell, stdin, reader, nil
}
func keepAliveLoop(ctx context.Context, client *ssh.Client, every time.Duration) {
	if every <= 0 {
		return
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			done := make(chan error, 1)
			go func() { _, _, err := client.SendRequest("keepalive@openssh.com", true, nil); done <- err }()
			timer := time.NewTimer(15 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case err := <-done:
				timer.Stop()
				if err != nil {
					_ = client.Close()
					return
				}
			case <-timer.C:
				_ = client.Close()
				return
			}
		}
	}
}

// PuTTY PPK v2/v3 reader, using only existing Go cryptographic primitives.
// Format reference: PuTTY documentation, Appendix C. Authenticate and validate
// both halves of the key before constructing an SSH signer.
func parsePPK(raw []byte, password string) (ssh.Signer, error) {
	if len(raw) > 2<<20 {
		return nil, errors.New("PPK file too large")
	}
	lines := strings.Split(strings.ReplaceAll(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\r", "\n"), "\n")
	at := 0
	field := func(name string) (string, error) {
		if at >= len(lines) {
			return "", fmt.Errorf("PPK missing %s", name)
		}
		line := lines[at]
		at++
		prefix := name + ": "
		if !strings.HasPrefix(line, prefix) {
			return "", fmt.Errorf("PPK invalid %s", name)
		}
		return line[len(prefix):], nil
	}
	var version int
	switch {
	case strings.HasPrefix(lines[0], "PuTTY-User-Key-File-2: "):
		version = 2
	case strings.HasPrefix(lines[0], "PuTTY-User-Key-File-3: "):
		version = 3
	default:
		return nil, errors.New("unsupported PPK version (expected 2 or 3)")
	}
	algorithm, err := field(fmt.Sprintf("PuTTY-User-Key-File-%d", version))
	if err != nil {
		return nil, err
	}
	encryption, err := field("Encryption")
	if err != nil {
		return nil, err
	}
	if encryption != "none" && encryption != "aes256-cbc" {
		return nil, errors.New("unsupported PPK encryption")
	}
	comment, err := field("Comment")
	if err != nil {
		return nil, err
	}
	readBlob := func(name string) ([]byte, error) {
		v, e := field(name)
		if e != nil {
			return nil, e
		}
		n, e := strconv.Atoi(v)
		if e != nil || n <= 0 || n > 4096 || n > len(lines)-at {
			return nil, fmt.Errorf("PPK invalid %s", name)
		}
		b, e := base64.StdEncoding.DecodeString(strings.Join(lines[at:at+n], ""))
		at += n
		if e != nil {
			return nil, fmt.Errorf("PPK invalid %s data", name)
		}
		return b, nil
	}
	pub, err := readBlob("Public-Lines")
	if err != nil {
		return nil, err
	}
	public, err := ssh.ParsePublicKey(pub)
	if err != nil || public.Type() != algorithm {
		return nil, errors.New("PPK invalid public key")
	}
	var cipherKey, iv, macKey []byte
	var macHash func() hash.Hash = sha256.New
	if version == 3 && encryption != "none" {
		variant, e := field("Key-Derivation")
		if e != nil {
			return nil, e
		}
		if variant != "Argon2id" && variant != "Argon2i" {
			return nil, errors.New("unsupported PPK key derivation (Argon2id or Argon2i required)")
		}
		number := func(name string) (uint32, error) {
			v, e := field(name)
			if e != nil {
				return 0, e
			}
			x, e := strconv.ParseUint(v, 10, 32)
			if e != nil || x == 0 {
				return 0, fmt.Errorf("PPK invalid %s", name)
			}
			return uint32(x), nil
		}
		memory, e := number("Argon2-Memory")
		if e != nil {
			return nil, e
		}
		passes, e := number("Argon2-Passes")
		if e != nil {
			return nil, e
		}
		threads, e := number("Argon2-Parallelism")
		if e != nil {
			return nil, e
		}
		saltHex, e := field("Argon2-Salt")
		if e != nil {
			return nil, e
		}
		salt, e := hex.DecodeString(saltHex)
		// Refuse malformed or unreasonably expensive input instead of exhausting memory.
		if e != nil || len(salt) < 8 || len(salt) > 1024 || threads > 32 || memory < 8*threads || memory > 256*1024 || passes > 128 || uint64(memory)*uint64(passes) > 8*1024*1024 {
			return nil, errors.New("PPK invalid or excessive Argon2 parameters")
		}
		if password == "" {
			return nil, errors.New("AUTH_REQUIRED")
		}
		var key []byte
		if variant == "Argon2id" {
			key = argon2.IDKey([]byte(password), salt, passes, memory, uint8(threads), 80)
		} else {
			key = argon2.Key([]byte(password), salt, passes, memory, uint8(threads), 80)
		}
		cipherKey, iv, macKey = key[:32], key[32:48], key[48:]
	} else if version == 2 {
		macHash = sha1.New
		pass := password
		if encryption == "none" {
			pass = ""
		} else if pass == "" {
			return nil, errors.New("AUTH_REQUIRED")
		}
		h := sha1.Sum([]byte("putty-private-key-file-mac-key" + pass))
		macKey = h[:]
		if encryption != "none" {
			k0 := sha1.Sum(append([]byte{0, 0, 0, 0}, []byte(pass)...))
			k1 := sha1.Sum(append([]byte{0, 0, 0, 1}, []byte(pass)...))
			cipherKey = append(k0[:], k1[:12]...)
			iv = make([]byte, aes.BlockSize)
		}
	}
	private, err := readBlob("Private-Lines")
	if err != nil {
		return nil, err
	}
	macText, err := field("Private-MAC")
	if err != nil {
		return nil, err
	}
	expectedMAC, err := hex.DecodeString(macText)
	if err != nil {
		return nil, errors.New("PPK invalid MAC")
	}
	for _, tail := range lines[at:] {
		if strings.TrimSpace(tail) != "" {
			return nil, errors.New("PPK unexpected data after MAC")
		}
	}
	if encryption != "none" {
		if len(private) == 0 || len(private)%aes.BlockSize != 0 {
			return nil, errors.New("PPK invalid encrypted data length")
		}
		block, e := aes.NewCipher(cipherKey)
		if e != nil {
			return nil, e
		}
		cipher.NewCBCDecrypter(block, iv).CryptBlocks(private, private)
	}
	mac := hmac.New(macHash, macKey)
	for _, v := range [][]byte{[]byte(algorithm), []byte(encryption), []byte(comment), pub, private} {
		var size [4]byte
		binary.BigEndian.PutUint32(size[:], uint32(len(v)))
		mac.Write(size[:])
		mac.Write(v)
	}
	if !hmac.Equal(mac.Sum(nil), expectedMAC) {
		if encryption != "none" {
			return nil, errors.New("incorrect passphrase or damaged PPK file")
		}
		return nil, errors.New("PPK MAC verification failed")
	}
	return ppkSigner(public, private, encryption != "none")
}

func ppkSigner(public ssh.PublicKey, private []byte, padded bool) (ssh.Signer, error) {
	getInt := func() (*big.Int, error) {
		if len(private) < 4 {
			return nil, errors.New("PPK truncated private integer")
		}
		n := uint64(binary.BigEndian.Uint32(private[:4]))
		private = private[4:]
		if n > uint64(len(private)) || n > 16384 {
			return nil, errors.New("PPK invalid private integer length")
		}
		b := private[:int(n)]
		private = private[int(n):]
		if len(b) > 0 && b[0]&0x80 != 0 {
			return nil, errors.New("PPK negative private integer")
		}
		return new(big.Int).SetBytes(b), nil
	}
	cpk, ok := public.(ssh.CryptoPublicKey)
	if !ok {
		return nil, errors.New("unsupported PPK key algorithm")
	}
	var key any
	switch pub := cpk.CryptoPublicKey().(type) {
	case *rsa.PublicKey:
		d, e := getInt()
		if e != nil {
			return nil, e
		}
		p, e := getInt()
		if e != nil {
			return nil, e
		}
		q, e := getInt()
		if e != nil {
			return nil, e
		}
		iq, e := getInt()
		if e != nil {
			return nil, e
		}
		if d.Sign() <= 0 || p.Cmp(big.NewInt(2)) < 0 || q.Cmp(big.NewInt(2)) < 0 || p.Cmp(q) == 0 {
			return nil, errors.New("PPK invalid RSA private parameters")
		}
		if inv := new(big.Int).ModInverse(q, p); inv == nil || inv.Cmp(iq) != 0 {
			return nil, errors.New("PPK RSA inverse does not match")
		}
		k := &rsa.PrivateKey{PublicKey: *pub, D: d, Primes: []*big.Int{p, q}}
		if e = k.Validate(); e != nil {
			return nil, errors.New("PPK RSA private key does not match public key")
		}
		k.Precompute()
		key = k
	case *ecdsa.PublicKey:
		d, e := getInt()
		if e != nil {
			return nil, e
		}
		if d.Sign() <= 0 || d.Cmp(pub.Params().N) >= 0 {
			return nil, errors.New("PPK invalid ECDSA private exponent")
		}
		x, y := pub.Curve.ScalarBaseMult(d.Bytes())
		if x.Cmp(pub.X) != 0 || y.Cmp(pub.Y) != 0 {
			return nil, errors.New("PPK ECDSA private key does not match public key")
		}
		key = &ecdsa.PrivateKey{PublicKey: *pub, D: d}
	case ed25519.PublicKey:
		d, e := getInt()
		if e != nil {
			return nil, e
		}
		if d.BitLen() > 256 {
			return nil, errors.New("PPK invalid Ed25519 seed")
		}
		seed := d.FillBytes(make([]byte, ed25519.SeedSize))
		k := ed25519.NewKeyFromSeed(seed)
		if !bytes.Equal(k.Public().(ed25519.PublicKey), pub) {
			return nil, errors.New("PPK Ed25519 private key does not match public key")
		}
		key = k
	default:
		return nil, errors.New("unsupported PPK key algorithm")
	}
	if (!padded && len(private) != 0) || (padded && len(private) >= aes.BlockSize) {
		return nil, errors.New("PPK invalid private key padding")
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(signer.PublicKey().Marshal(), public.Marshal()) {
		return nil, errors.New("PPK private key does not match public key")
	}
	return signer, nil
}
