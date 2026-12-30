package main

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"math/big"
	"net"
	"os"
	"path"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/ssh"
)

type testSecrets struct {
	mu   sync.Mutex
	data map[string]string
}

func (s *testSecrets) Get(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data[id], nil
}
func (s *testSecrets) Set(id, sec string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[id] = sec
	return nil
}
func testSigner(t *testing.T) ssh.Signer {
	t.Helper()
	_, pk, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	s, e := ssh.NewSignerFromKey(pk)
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestHostKeyTrustAndMismatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "known_hosts")
	host := "127.0.0.1:2222"
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 2222}
	a, b := testSigner(t), testSigner(t)
	if err := hostKeyCallback(path, func(string, string) bool { return false })(host, addr, a.PublicKey()); err == nil {
		t.Fatal("untrusted key accepted")
	}
	count := 0
	cb := hostKeyCallback(path, func(string, string) bool { count++; return true })
	if err := cb(host, addr, a.PublicKey()); err != nil {
		t.Fatal(err)
	}
	if err := cb(host, addr, a.PublicKey()); err != nil {
		t.Fatal(err)
	}
	if err := cb(host, addr, b.PublicKey()); err == nil || !strings.Contains(err.Error(), "HOST_KEY_CHANGED") {
		t.Fatalf("changed key: %v", err)
	}
	if count != 1 {
		t.Fatal(count)
	}
}
func TestLegacyHostKeyMigrates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "known_hosts")
	a, b := testSigner(t), testSigner(t)
	host := "localhost:2222"
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 2222}
	line := fmt.Sprintf("%s %s %s\n", host, a.PublicKey().Type(), base64.StdEncoding.EncodeToString(a.PublicKey().Marshal()))
	if err := os.WriteFile(path, []byte(line), 0600); err != nil {
		t.Fatal(err)
	}
	cb := hostKeyCallback(path, func(string, string) bool { t.Fatal("legacy key must not require new trust"); return false })
	if err := cb(host, addr, a.PublicKey()); err != nil {
		t.Fatal(err)
	}
	if err := cb(host, addr, b.PublicKey()); err == nil {
		t.Fatal("wrong key accepted")
	}
}
func TestDistinctSessionLogs(t *testing.T) {
	dir := t.TempDir()
	a, e := OpenSessionLog(dir, "Сервер")
	if e != nil {
		t.Fatal(e)
	}
	b, e := OpenSessionLog(dir, "Сервер")
	if e != nil {
		t.Fatal(e)
	}
	if a.file.Name() == b.file.Name() {
		t.Fatal("duplicate log path")
	}
	_ = a.Write([]byte("one"))
	_ = b.Write([]byte("two"))
	_ = a.Close()
	_ = b.Close()
	files, _ := os.ReadDir(dir)
	if len(files) != 2 {
		t.Fatal(files)
	}
}

// A real SSH server on a temporary loopback listener: no VPS, no account configuration.
func TestDisableActiveSessionLogs(t *testing.T) {
	st := testStore(t)
	settings := defaultSettings()
	settings.LogEnabled = true
	settings.LogDirectory = t.TempDir()
	if err := st.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	first, err := st.openSessionLog("SSH")
	if err != nil || first == nil {
		t.Fatalf("first log: %v", err)
	}
	second, err := st.openSessionLog("Local")
	if err != nil || second == nil {
		t.Fatalf("second log: %v", err)
	}
	paths := []string{first.file.Name(), second.file.Name()}
	for _, l := range []*SessionLogger{first, second} {
		if err := l.Write([]byte("before disable\r\npartial line")); err != nil {
			t.Fatal(err)
		}
	}
	// A rejected settings save must not silently disable logging.
	bad := settings
	bad.LogEnabled = false
	bad.FontSize = 1
	if err := st.UpdateSettings(bad); err == nil {
		t.Fatal("invalid setting accepted")
	}
	if err := first.Write([]byte(" still enabled\r\n")); err != nil {
		t.Fatal(err)
	}
	settings.LogEnabled = false
	if err := st.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	if first.file != nil || second.file != nil || len(st.activeLogs) != 0 {
		t.Fatal("active logs not closed")
	}
	if l, err := st.openSessionLog("disabled"); l != nil || err != nil {
		t.Fatalf("disabled new log: %v %v", l, err)
	}
	for _, l := range []*SessionLogger{first, second} {
		if err := l.Write([]byte("SECRET_WHILE_DISABLED\r\n")); err != nil {
			t.Fatal(err)
		}
	}
	settings.LogEnabled = true
	if err := st.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	for _, l := range []*SessionLogger{first, second} {
		if err := l.Write([]byte("SECRET_OLD_SESSION\r\n")); err != nil {
			t.Fatal(err)
		}
		if err := l.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil || !bytes.Contains(b, []byte("before disable")) || !bytes.Contains(b, []byte("partial line")) || bytes.Contains(b, []byte("SECRET_")) {
			t.Fatalf("log content after disable: %v %q", err, b)
		}
	}
	third, err := st.openSessionLog("New")
	if err != nil || third == nil {
		t.Fatalf("re-enabled new log: %v", err)
	}
	if err := third.Write([]byte("new session\r\n")); err != nil {
		t.Fatal(err)
	}
	newPath := third.file.Name()
	if err := third.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(newPath)
	if err != nil || !bytes.Contains(data, []byte("new session")) || len(st.activeLogs) != 0 {
		t.Fatalf("new log: %v %q", err, data)
	}
}

func TestDisableLogConcurrentOpen(t *testing.T) {
	st := testStore(t)
	settings := defaultSettings()
	settings.LogEnabled = true
	settings.LogDirectory = t.TempDir()
	if err := st.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			l, err := st.openSessionLog("Concurrent")
			if err != nil {
				t.Error(err)
				return
			}
			if l != nil {
				_ = l.Write([]byte("pending output\r\n"))
			}
		}()
	}
	close(start)
	settings.LogEnabled = false
	if err := st.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	st.mu.Lock()
	defer st.mu.Unlock()
	if len(st.activeLogs) != 0 {
		t.Fatal("connection opened a log after disable")
	}
}

func TestSessionConnectOutputReconnectSFTP(t *testing.T) {
	signer := testSigner(t)
	cfg := &ssh.ServerConfig{PasswordCallback: func(m ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if m.User() != "tester" || string(p) != "secret" {
			return nil, fmt.Errorf("bad credentials")
		}
		return nil, nil
	}}
	cfg.AddHostKey(signer)
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	root := t.TempDir()
	if e := os.WriteFile(filepath.Join(root, "sample.txt"), []byte("sample"), 0600); e != nil {
		t.Fatal(e)
	}
	var connections sync.WaitGroup
	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			connections.Add(1)
			go func() {
				defer connections.Done()
				defer nc.Close()
				server, chans, reqs, err := ssh.NewServerConn(nc, cfg)
				if err != nil {
					return
				}
				defer server.Close()
				go func() {
					for r := range reqs {
						r.Reply(true, nil)
					}
				}()
				for c := range chans {
					if c.ChannelType() != "session" {
						c.Reject(ssh.UnknownChannelType, "session only")
						continue
					}
					ch, reqs, err := c.Accept()
					if err != nil {
						continue
					}
					go func() {
						defer ch.Close()
						for r := range reqs {
							switch r.Type {
							case "pty-req", "window-change":
								r.Reply(true, nil)
							case "shell":
								r.Reply(true, nil)
								_, _ = ch.Write([]byte("HELLO\r\n"))
								_, _ = ch.Stderr().Write([]byte("ERR\r\n"))
								buf := make([]byte, 32)
								n, e := ch.Read(buf)
								if e == nil {
									_, _ = ch.Write(buf[:n])
								}
								_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{0}))
								return
							case "subsystem":
								r.Reply(true, nil)
								serv, err := sftp.NewServer(ch, sftp.WithServerWorkingDirectory(root))
								if err == nil {
									_ = serv.Serve()
									_ = serv.Close()
								}
								return
							default:
								r.Reply(false, nil)
							}
						}
					}()
				}
			}()
		}
	}()
	st := testStore(t)
	settings := defaultSettings()
	settings.LogEnabled = true
	settings.LogDirectory = t.TempDir()
	if e := st.UpdateSettings(settings); e != nil {
		t.Fatal(e)
	}
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	pi, _ := strconv.Atoi(port)
	profile := Profile{ID: "test", Name: "LocalTest", Host: host, Port: pi, Username: "tester", AuthType: "password"}
	if e := st.SetProfiles(nil, []Profile{profile}); e != nil {
		t.Fatal(e)
	}
	sec := &testSecrets{data: map[string]string{}}
	m := NewSSHManager(st, sec)
	defer m.CloseAll()
	m.hostPrompt = func(context.Context) hostKeyPrompt { return func(string, string) bool { return true } }
	type event struct{ kind, id, text string }
	events := make(chan event, 100)
	m.emit = func(_ context.Context, name string, data ...interface{}) {
		if len(data) == 0 {
			return
		}
		v := data[0].(map[string]string)
		text := v["data"]
		if name == "term:error" {
			text = v["error"]
		}
		if name == "term:output" {
			b, _ := base64.StdEncoding.DecodeString(text)
			text = string(b)
		}
		events <- event{name, v["id"], text}
	}
	if _, e := m.Connect(context.Background(), "test"); e == nil || !strings.Contains(e.Error(), "AUTH_REQUIRED") {
		t.Fatalf("missing secret: %v", e)
	}
	if _, e := m.ConnectWithSecret(context.Background(), "test", "wrong", false); e == nil || !strings.Contains(e.Error(), "AUTH_FAILED:") {
		t.Fatalf("wrong password: %v", e)
	}
	id, e := m.ConnectWithSecret(context.Background(), "test", "secret", false)
	if e != nil {
		t.Fatal(e)
	}
	if value, _ := sec.Get("test"); value != "" {
		t.Fatal("temporary password saved")
	}
	c, e := m.Client(id)
	if e != nil {
		t.Fatal(e)
	}
	cl, e := sftp.NewClient(c)
	if e != nil {
		t.Fatal(e)
	}
	f, e := cl.Open("sample.txt")
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(f)
	f.Close()
	cl.Close()
	if e != nil || string(b) != "sample" {
		t.Fatalf("SFTP %s %v", b, e)
	}
	items, e := SftpList(m, id, ".")
	if e != nil || len(items) != 1 || items[0].Name != "sample.txt" {
		t.Fatalf("list: %+v %v", items, e)
	}
	local := filepath.Join(t.TempDir(), "copy.txt")
	if e := SftpDownload(m, id, "sample.txt", local); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(local)
	if e != nil || string(data) != "sample" {
		t.Fatal(e, string(data))
	}
	if e := SftpUpload(m, id, local, "uploaded.txt"); e != nil {
		t.Fatal(e)
	}
	if e := SftpUpload(m, id, local, "uploaded.txt"); e == nil || !strings.Contains(e.Error(), "FILE_EXISTS") {
		t.Fatalf("overwrite not blocked: %v", e)
	}
	uploaded := filepath.Join(root, "uploaded.txt")
	if goruntime.GOOS != "windows" {
		if e := os.Chmod(uploaded, 0o751); e != nil {
			t.Fatal(e)
		}
	}
	beforeUpload, e := os.Stat(uploaded)
	if e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(local, []byte("replaced"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := SftpUploadChecked(m, id, local, "uploaded.txt", true); e != nil {
		t.Fatal(e)
	}
	if b, e := os.ReadFile(filepath.Join(root, "uploaded.txt")); e != nil || string(b) != "replaced" {
		t.Fatalf("confirmed overwrite: %s %v", b, e)
	}
	afterUpload, e := os.Stat(uploaded)
	if e != nil || afterUpload.Mode() != beforeUpload.Mode() {
		t.Fatalf("single overwrite permissions changed: before %v, after %v, error %v", beforeUpload, afterUpload, e)
	}
	if os.Symlink(uploaded, filepath.Join(root, "upload-link")) == nil {
		if e := SftpUploadChecked(m, id, local, "upload-link", true); e == nil || !strings.Contains(e.Error(), "DESTINATION_CONFLICT") {
			t.Fatalf("single overwrite accepted symlink: %v", e)
		}
		if fi, e := os.Lstat(filepath.Join(root, "upload-link")); e != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Fatal("link changed")
		}
		if e := os.Remove(filepath.Join(root, "upload-link")); e != nil {
			t.Fatal(e)
		}
	}
	if e := SftpRename(m, id, "uploaded.txt", "renamed.txt"); e != nil {
		t.Fatal(e)
	}
	if e := SftpChmod(m, id, "renamed.txt", "644"); e != nil {
		t.Fatal(e)
	}
	if e := SftpDelete(m, id, "renamed.txt"); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(root, "renamed.txt")); !os.IsNotExist(e) {
		t.Fatal("remote deletion did not work")
	}

	// Nonempty folders report a clear error without touching their contents.
	folderPath := filepath.Join(root, "delete-folder")
	if e := os.Mkdir(folderPath, 0700); e != nil {
		t.Fatal(e)
	}
	child := filepath.Join(folderPath, ".hidden")
	if e := os.WriteFile(child, []byte("keep me"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := SftpDelete(m, id, "delete-folder"); e == nil || !strings.Contains(e.Error(), "SFTP_DIRECTORY_NOT_EMPTY:") {
		t.Fatalf("nonempty directory error: %v", e)
	}
	if b, e := os.ReadFile(child); e != nil || string(b) != "keep me" {
		t.Fatalf("nonempty directory contents modified: %s %v", b, e)
	}
	if e := SftpDelete(m, id, "delete-folder/.hidden"); e != nil {
		t.Fatal(e)
	}
	if e := SftpDelete(m, id, "delete-folder"); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(folderPath); !os.IsNotExist(e) {
		t.Fatalf("empty folder deletion did not work: %v", e)
	}
	if e := SftpDelete(m, id, "delete-folder"); e == nil || strings.Contains(e.Error(), "SFTP_DIRECTORY_NOT_EMPTY:") {
		t.Fatalf("missing directory misclassified: %v", e)
	}

	exerciseFolderTransfers(t, m, id, root)
	exerciseBatchTransfers(t, m, id, root)

	// Disable recording while the SSH session is still connected, then
	// send terminal input and verify the echoed output never reaches disk.
	sess, e := m.get(id)
	if e != nil || sess.log == nil {
		t.Fatalf("missing active SSH log: %v", e)
	}
	sess.log.mu.Lock()
	sshLogPath := sess.log.file.Name()
	sess.log.mu.Unlock()
	// The initial server greeting is asynchronous; wait until actually logged.
	logDeadline := time.Now().Add(5 * time.Second)
	for {
		data, err := os.ReadFile(sshLogPath)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte("HELLO")) {
			break
		}
		if time.Now().After(logDeadline) {
			t.Fatal("missing initial logged server output")
		}
		time.Sleep(10 * time.Millisecond)
	}
	settings.LogEnabled = false
	if e := st.UpdateSettings(settings); e != nil {
		t.Fatal(e)
	}

	if e = m.Write(id, "echo"); e != nil {
		t.Fatal(e)
	}
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	var output strings.Builder
	for {
		select {
		case ev := <-events:
			if ev.id == id && ev.kind == "term:output" {
				output.WriteString(ev.text)
			}
			if ev.id == id && ev.kind == "term:closed" {
				goto closed
			}
		case <-timer.C:
			t.Fatal("session did not close")
		}
	}
closed:
	if !strings.Contains(output.String(), "HELLO") || !strings.Contains(output.String(), "ERR") || !strings.Contains(output.String(), "echo") {
		t.Fatal(output.String())
	}
	logged, e := os.ReadFile(sshLogPath)
	if e != nil || !bytes.Contains(logged, []byte("HELLO")) || bytes.Contains(logged, []byte("echo")) {
		t.Fatalf("disabled SSH log contains subsequent terminal output: %v %q", e, logged)
	}
	settings.LogEnabled = true
	if e := st.UpdateSettings(settings); e != nil {
		t.Fatal(e)
	}

	if _, e := m.Client(id); e == nil {
		t.Fatal("closed connection still usable")
	}
	if _, err := m.Reconnect(context.Background(), id); err == nil || !strings.Contains(err.Error(), "AUTH_REQUIRED") {
		t.Fatalf("unsaved password should be requested again: %v", err)
	}
	id2, e := m.ReconnectWithSecret(context.Background(), id, "secret", false)
	if e != nil || id2 == id {
		t.Fatalf("reconnect: %s %v", id2, e)
	}
	if e := m.Close(id2); e != nil {
		t.Fatal(e)
	}
	badLog := filepath.Join(root, "sample.txt") // a regular file, not a directory
	settings.LogDirectory = badLog
	if e := st.UpdateSettings(settings); e != nil {
		t.Fatal(e)
	}
	id3, e := m.ConnectWithSecret(context.Background(), "test", "secret", true)
	if e != nil {
		t.Fatalf("logging failure destroyed healthy SSH: %v", e)
	}
	if value, _ := sec.Get("test"); value != "secret" {
		t.Fatal("remembered credential absent")
	}
	deadline := time.After(5 * time.Second)
	for {
		select {
		case ev := <-events:
			if ev.id == id3 && ev.kind == "term:error" && strings.Contains(ev.text, "SESSION_LOG:") {
				goto warned
			}
		case <-deadline:
			t.Fatal("missing logging warning")
		}
	}
warned:
	if e := m.Close(id3); e != nil {
		t.Fatal(e)
	}
	settings.LogEnabled = false
	if e := st.UpdateSettings(settings); e != nil {
		t.Fatal(e)
	}
	id4, e := m.Connect(context.Background(), "test")
	if e != nil {
		t.Fatalf("remembered password connection: %v", e)
	}
	// A saved password is re-read, not retained in the session.
	if err := sec.Set("test", "wrong"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Reconnect(context.Background(), id4); err == nil || !strings.Contains(err.Error(), "AUTH_FAILED") {
		t.Fatalf("reconnect reused a stale password: %v", err)
	}
	if err := sec.Set("test", "secret"); err != nil {
		t.Fatal(err)
	}
	changed := profile
	changed.Username = "someoneElse"
	if e := st.SetProfiles(nil, []Profile{changed}); e != nil {
		t.Fatal(e)
	}
	if _, e := m.Reconnect(context.Background(), id4); e == nil || !strings.Contains(e.Error(), "PROFILE_CHANGED") {
		t.Fatalf("stale credentials reused: %v", e)
	}
	if e := m.Close(id4); e != nil {
		t.Fatal(e)
	}
}

// A server can authenticate normally but reject or never answer the PTY request.
func TestShellRefusalAndTimeout(t *testing.T) {
	for _, mode := range []string{"reject", "stall"} {
		t.Run(mode, func(t *testing.T) {
			cfg := &ssh.ServerConfig{NoClientAuth: true}
			cfg.AddHostKey(testSigner(t))
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			done := make(chan struct{})
			go func() {
				defer close(done)
				nc, e := ln.Accept()
				if e != nil {
					return
				}
				defer nc.Close()
				sc, chans, reqs, e := ssh.NewServerConn(nc, cfg)
				if e != nil {
					return
				}
				defer sc.Close()
				go ssh.DiscardRequests(reqs)
				for c := range chans {
					ch, requests, e := c.Accept()
					if e != nil {
						continue
					}
					go func() {
						defer ch.Close()
						for r := range requests {
							if mode == "reject" {
								_ = r.Reply(false, nil)
							}
						}
					}()
				}
			}()
			h, p, _ := net.SplitHostPort(ln.Addr().String())
			pi, _ := strconv.Atoi(p)
			prof := Profile{ID: "p", Name: "p", Host: h, Port: pi, Username: "tester", AuthType: "password"}
			client, e := dialSSH(prof, "password", filepath.Join(t.TempDir(), "known_hosts"), func(string, string) bool { return true })
			if e != nil {
				t.Fatal(e)
			}
			defer client.Close()
			began := time.Now()
			_, _, _, e = startShellTimed(client, 150*time.Millisecond)
			if e == nil {
				t.Fatal("terminal must not open")
			}
			if mode == "stall" && !strings.Contains(e.Error(), "timeout") {
				t.Fatal(e)
			}
			if mode == "reject" && !strings.Contains(e.Error(), "PTY") {
				t.Fatal(e)
			}
			if time.Since(began) > 2*time.Second {
				t.Fatal("terminal open did not time out")
			}
			client.Close()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("server did not stop")
			}
		})
	}
}
func TestConnectionErrorStages(t *testing.T) {
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	h, p, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(p)
	ln.Close()
	profile := Profile{ID: "p", Name: "p", Host: h, Port: port, Username: "tester", AuthType: "password"}
	if _, err := dialSSH(profile, "not-empty", filepath.Join(t.TempDir(), "known_hosts"), nil); err == nil || !strings.Contains(err.Error(), "NETWORK:") {
		t.Fatalf("network error: %v", err)
	}
	profile.AuthType = "key"
	profile.KeyPath = filepath.Join(t.TempDir(), "missing.key")
	if _, err := dialSSH(profile, "", filepath.Join(t.TempDir(), "known_hosts"), nil); err == nil || !strings.Contains(err.Error(), "PRIVATE_KEY:") {
		t.Fatalf("key error: %v", err)
	}
}

// Generate independent, disposable PPK fixtures; no real user's private key is used.
func ppkFixture(t *testing.T, key any, version int, password string) []byte {
	t.Helper()
	signer, e := ssh.NewSignerFromKey(key)
	if e != nil {
		t.Fatal(e)
	}
	pub := signer.PublicKey().Marshal()
	algorithm := signer.PublicKey().Type()
	var plain []byte
	switch k := key.(type) {
	case *rsa.PrivateKey:
		plain = ssh.Marshal(struct{ D, P, Q, Iq *big.Int }{k.D, k.Primes[0], k.Primes[1], new(big.Int).ModInverse(k.Primes[1], k.Primes[0])})
	case *ecdsa.PrivateKey:
		plain = ssh.Marshal(struct{ D *big.Int }{k.D})
	case ed25519.PrivateKey:
		plain = ssh.Marshal(struct{ D *big.Int }{new(big.Int).SetBytes(k.Seed())})
	default:
		t.Fatal("unsupported fixture")
	}
	encryption := "none"
	if password != "" {
		encryption = "aes256-cbc"
	}
	var kdf string
	var macKey, encKey, iv []byte
	var hf func() hash.Hash = sha256.New
	if version == 2 {
		hf = sha1.New
		h := sha1.Sum([]byte("putty-private-key-file-mac-key" + password))
		macKey = h[:]
		if password != "" {
			a := sha1.Sum(append([]byte{0, 0, 0, 0}, []byte(password)...))
			b := sha1.Sum(append([]byte{0, 0, 0, 1}, []byte(password)...))
			encKey = append(a[:], b[:12]...)
			iv = make([]byte, 16)
		}
	} else if password != "" {
		salt := []byte("fixture-salt-123")
		out := argon2.IDKey([]byte(password), salt, 2, 64, 1, 80)
		encKey, iv, macKey = out[:32], out[32:48], out[48:]
		kdf = fmt.Sprintf("Key-Derivation: Argon2id\nArgon2-Memory: 64\nArgon2-Passes: 2\nArgon2-Parallelism: 1\nArgon2-Salt: %x\n", salt)
	}
	if password != "" && len(plain)%16 != 0 {
		plain = append(plain, make([]byte, 16-len(plain)%16)...)
	}
	comment := "generated fixture"
	m := hmac.New(hf, macKey)
	m.Write(ssh.Marshal(struct {
		Algorithm, Encryption, Comment string
		Public, Private                []byte
	}{algorithm, encryption, comment, pub, plain}))
	encoded := append([]byte{}, plain...)
	if password != "" {
		block, e := aes.NewCipher(encKey)
		if e != nil {
			t.Fatal(e)
		}
		cipher.NewCBCEncrypter(block, iv).CryptBlocks(encoded, encoded)
	}
	b64lines := func(b []byte) (int, string) {
		v := base64.StdEncoding.EncodeToString(b)
		var lines []string
		for len(v) > 64 {
			lines = append(lines, v[:64])
			v = v[64:]
		}
		lines = append(lines, v)
		return len(lines), strings.Join(lines, "\n")
	}
	np, pl := b64lines(pub)
	ns, sl := b64lines(encoded)
	return []byte(fmt.Sprintf("PuTTY-User-Key-File-%d: %s\nEncryption: %s\nComment: %s\nPublic-Lines: %d\n%s\n%sPrivate-Lines: %d\n%s\nPrivate-MAC: %x\n", version, algorithm, encryption, comment, np, pl, kdf, ns, sl, m.Sum(nil)))
}
func TestPPKFormatsAndEncryption(t *testing.T) {
	rsaKey, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	_, edKey, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	ecKey, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []any{rsaKey, edKey, ecKey} {
		expected, _ := ssh.NewSignerFromKey(k)
		for _, v := range []int{2, 3} {
			for _, pass := range []string{"", "test-only-passphrase"} {
				t.Run(fmt.Sprintf("%s-v%d-encrypted-%t", expected.PublicKey().Type(), v, pass != ""), func(t *testing.T) {
					raw := ppkFixture(t, k, v, pass)
					path := filepath.Join(t.TempDir(), "key.ppk")
					if e := os.WriteFile(path, raw, 0600); e != nil {
						t.Fatal(e)
					}
					needs, e := (&App{}).PrivateKeyNeedsPassphrase(path)
					if e != nil || needs != (pass != "") {
						t.Fatalf("inspect: %t %v", needs, e)
					}
					if pass != "" {
						if _, e := loadSigner(path, ""); e == nil || e.Error() != "AUTH_REQUIRED" {
							t.Fatalf("missing pass: %v", e)
						}
						if _, e := loadSigner(path, "wrong"); e == nil || !strings.Contains(e.Error(), "incorrect passphrase") {
							t.Fatalf("wrong pass: %v", e)
						}
					}
					actual, e := loadSigner(path, pass)
					if e != nil {
						t.Fatal(e)
					}
					if ssh.FingerprintSHA256(actual.PublicKey()) != ssh.FingerprintSHA256(expected.PublicKey()) {
						t.Fatal("wrong key")
					}
					msg := []byte("fixture signature")
					sig, e := actual.Sign(rand.Reader, msg)
					if e != nil || expected.PublicKey().Verify(msg, sig) != nil {
						t.Fatalf("signature %v", e)
					}
					corrupt := strings.Replace(string(raw), "generated fixture", "changed comment", 1)
					if _, e := parsePPK([]byte(corrupt), pass); e == nil {
						t.Fatal("corrupted file accepted")
					}
				})
			}
		}
	}
}
func TestPPKImportAndRealSSHAuthentication(t *testing.T) {
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	signer, _ := ssh.NewSignerFromKey(key)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, "test.ppk")
	if e = os.WriteFile(path, ppkFixture(t, key, 3, ""), 0600); e != nil {
		t.Fatal(e)
	}
	cfg := &ssh.ServerConfig{PublicKeyCallback: func(m ssh.ConnMetadata, p ssh.PublicKey) (*ssh.Permissions, error) {
		if m.User() != "tester" || ssh.FingerprintSHA256(p) != ssh.FingerprintSHA256(signer.PublicKey()) {
			return nil, fmt.Errorf("invalid key")
		}
		return nil, nil
	}}
	cfg.AddHostKey(testSigner(t))
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	go func() {
		for {
			n, e := ln.Accept()
			if e != nil {
				return
			}
			go func() {
				defer n.Close()
				sc, chans, rs, e := ssh.NewServerConn(n, cfg)
				if e != nil {
					return
				}
				defer sc.Close()
				go ssh.DiscardRequests(rs)
				for c := range chans {
					ch, reqs, e := c.Accept()
					if e != nil {
						continue
					}
					go func() {
						defer ch.Close()
						for r := range reqs {
							switch r.Type {
							case "pty-req", "window-change":
								r.Reply(true, nil)
							case "shell":
								r.Reply(true, nil)
								ch.Write([]byte("PPK_LOGIN_OK\r\n"))
								return
							default:
								r.Reply(false, nil)
							}
						}
					}()
				}
			}()
		}
	}()
	data := fmt.Sprintf("[Bookmarks]\nSubRep=\nServer=#109#0%%127.0.0.1%%%d%%tester%%%%-1%%-1%%%%%%%%%%0%%-1%%0%%_ProfileDir_\\test.ppk%%%%-1%%0%%0%%0%%%%1080%%#MobaFont", port)
	b, _, e := ParseImportFile("fixture.mxtsessions", []byte(data))
	if e != nil || len(b.Profiles) != 1 {
		t.Fatalf("%+v %v", b, e)
	}
	p := b.Profiles[0]
	if p.AuthType != "key" || p.KeyPath != path {
		t.Fatalf("imported profile: %+v", p)
	}
	st := testStore(t)
	if e = st.SetProfiles(nil, []Profile{p}); e != nil {
		t.Fatal(e)
	}
	m := NewSSHManager(st, &testSecrets{data: map[string]string{}})
	defer m.CloseAll()
	m.hostPrompt = func(context.Context) hostKeyPrompt { return func(string, string) bool { return true } }
	output := make(chan string, 10)
	m.emit = func(_ context.Context, n string, a ...interface{}) {
		if n == "term:output" {
			v := a[0].(map[string]string)
			s, _ := base64.StdEncoding.DecodeString(v["data"])
			output <- string(s)
		}
	}
	id, e := m.Connect(context.Background(), p.ID)
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close(id)
	select {
	case s := <-output:
		if !strings.Contains(s, "PPK_LOGIN_OK") {
			t.Fatal(s)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("expected actual SSH output")
	}
}

func TestExitConfirmation(t *testing.T) {
	st := testStore(t)
	a := &App{store: st}
	for _, tt := range []struct {
		name, language, response string
		enabled, prevent         bool
		err                      error
	}{
		{"disabled", "ru", "", false, false, nil},
		{"yes", "ru", "Yes", true, false, nil},
		{"no", "ru", "No", true, true, nil},
		{"dismissed", "ru", "", true, true, nil},
		{"dialog error", "ru", "Yes", true, true, fmt.Errorf("dialog error")},
		{"english", "en", "Yes", true, false, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			settings := st.GetSnapshot().Settings
			settings.ConfirmExit, settings.Language = tt.enabled, tt.language
			if err := st.UpdateSettings(settings); err != nil {
				t.Fatal(err)
			}
			calls := 0
			got := a.preventExit(func(opt runtime.MessageDialogOptions) (string, error) {
				calls++
				if opt.Type != runtime.QuestionDialog || opt.DefaultButton != "No" || opt.Title != "NephilTerm" {
					t.Fatalf("unexpected dialog: %+v", opt)
				}
				if (tt.language == "en") != strings.HasPrefix(opt.Message, "Close") {
					t.Fatalf("wrong language: %q", opt.Message)
				}
				return tt.response, tt.err
			})
			if got != tt.prevent || (calls == 1) != tt.enabled {
				t.Fatalf("prevent=%v calls=%d", got, calls)
			}
		})
	}
}

func TestStyledExitConfirmation(t *testing.T) {
	st := testStore(t)
	a := &App{store: st}
	var emitted []uint64
	nativeCalls, quits := 0, 0
	emit := func(id uint64) { emitted = append(emitted, id) }
	ask := func(opt runtime.MessageDialogOptions) (string, error) {
		nativeCalls++
		return "No", nil
	}
	quit := func() {
		quits++
		if a.requestExit(emit, ask) {
			t.Fatal("approved exit was blocked again")
		}
	}
	if !a.requestExit(emit, ask) || nativeCalls != 1 {
		t.Fatal("startup must use native fallback")
	}
	a.EnableExitDialog()
	if !a.requestExit(emit, ask) || !a.requestExit(emit, ask) || len(emitted) != 2 || emitted[0] != emitted[1] {
		t.Fatal("repeated close must use one pending request")
	}
	id := emitted[0]
	a.resolveExitDialog(id, true, quit)
	if quits != 0 || !a.ExitDialogShown(id) {
		t.Fatal("unacknowledged request must not approve exit")
	}
	a.resolveExitDialog(id, false, quit)
	a.resolveExitDialog(id, true, quit)
	if quits != 0 || a.ExitDialogShown(id) {
		t.Fatal("cancelled/stale approval must not exit")
	}
	if !a.requestExit(emit, ask) {
		t.Fatal("new close must prompt")
	}
	next := emitted[len(emitted)-1]
	if next == id || !a.ExitDialogShown(next) {
		t.Fatal("new request not acknowledged")
	}
	a.resolveExitDialog(next, true, quit)
	a.resolveExitDialog(next, true, quit)
	if quits != 1 || nativeCalls != 1 {
		t.Fatal("approval must quit exactly once without a native dialog")
	}
	if !a.requestExit(emit, ask) {
		t.Fatal("next close must require confirmation")
	}
	a.exitRequestedAt = time.Now().Add(-4 * time.Second)
	if !a.requestExit(emit, ask) || nativeCalls != 2 {
		t.Fatal("unresponsive WebView must allow native fallback")
	}
	settings := st.GetSnapshot().Settings
	settings.ConfirmExit = false
	if err := st.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	if a.requestExit(emit, ask) || nativeCalls != 2 {
		t.Fatal("disabled confirmation must allow immediate exit")
	}
}

func TestReadableSessionLog(t *testing.T) {
	// Representative shell output, including split escapes and Cyrillic. No VPS data.
	raw := "\x1b[?2004h\x1b]0;test@server: /opt\auser@lab:/opt$ lll\b \b\r\n" +
		"\x1b[?2004l\rtotal 28\r\ndrwxr-xr-x 2 user group 4096 дек 25 22:42 \x1b[01;34mfolder\x1b[0m/\r\n" +
		"\x1b]8;;https://example.invalid\x1b\\name\x1b]8;;\x1b\\\r\n" +
		"\x1bPignored payload\x1b\\progress 10%\rprogress 100%\x1b[K\r\n" +
		"abcdef\x1b[3DXYZ\r\n" +
		"\x1b[?1049h\x1b[Hscreen noise\r\n\x1b[?1049l" +
		"user@lab:/opt$ "
	want := "user@lab:/opt$ ll \r\ntotal 28\r\ndrwxr-xr-x 2 user group 4096 дек 25 22:42 folder/\r\nname\r\nprogress 100%\r\nabcXYZ\r\nuser@lab:/opt$ \r\n"
	for _, chunkSize := range []int{1, 2, 3, 5, 64, len(raw)} {
		t.Run(strconv.Itoa(chunkSize), func(t *testing.T) {
			log, err := OpenSessionLog(t.TempDir(), "Test")
			if err != nil {
				t.Fatal(err)
			}
			path := log.file.Name()
			for i := 0; i < len(raw); i += chunkSize {
				if err := log.Write([]byte(raw[i:min(len(raw), i+chunkSize)])); err != nil {
					t.Fatal(err)
				}
			}
			if err := log.Close(); err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			got := strings.SplitN(string(b), "\r\n", 2)[1]
			if got != want {
				t.Fatalf("got %q\nwant %q", got, want)
			}
		})
	}
}
func TestLogLineEditing(t *testing.T) {
	var p terminalLogText
	var out bytes.Buffer
	p.feed([]byte("abcd\x1b[2D\x1b[PZ\x1b[K\r\n"), &out)
	p.feed([]byte("progress 100%\rshort\x1b[K\r\n"), &out)
	p.feed([]byte("one\tend\r\n"), &out)
	p.feed([]byte("live prompt"), &out)
	if got := out.String(); got != "abZ\r\nshort\r\none     end\r\n" {
		t.Fatalf("before close: %q", got)
	}
	p.finish(&out)
	if got := out.String(); !strings.HasSuffix(got, "live prompt\r\n") {
		t.Fatal(got)
	}
}

func TestGlobalKeepAliveNewConnectionsOnly(t *testing.T) {
	cfg := &ssh.ServerConfig{PasswordCallback: func(m ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) { return nil, nil }}
	cfg.AddHostKey(testSigner(t))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	requests := make(chan int, 32)
	go func() {
		for i := 1; ; i++ {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			id := i
			go func() {
				defer nc.Close()
				sc, chans, reqs, err := ssh.NewServerConn(nc, cfg)
				if err != nil {
					return
				}
				defer sc.Close()
				go func() {
					for req := range reqs {
						if req.Type == "keepalive@openssh.com" {
							requests <- id
						}
						req.Reply(true, nil)
					}
				}()
				for ch := range chans {
					c, rs, err := ch.Accept()
					if err != nil {
						continue
					}
					go func() {
						defer c.Close()
						for req := range rs {
							req.Reply(true, nil)
							if req.Type == "shell" {
								_, _ = io.Copy(io.Discard, c)
								return
							}
						}
					}()
				}
			}()
		}
	}()
	st := testStore(t)
	settings := defaultSettings()
	settings.DefaultKeepAlive = 0
	if err := st.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	pi, _ := strconv.Atoi(port)
	if err := st.SetProfiles(nil, []Profile{{ID: "test", Name: "Test", Host: host, Port: pi, Username: "tester", AuthType: "password"}}); err != nil {
		t.Fatal(err)
	}
	m := NewSSHManager(st, &testSecrets{data: map[string]string{}})
	defer m.CloseAll()
	m.hostPrompt = func(context.Context) hostKeyPrompt { return func(string, string) bool { return true } }
	m.emit = func(context.Context, string, ...interface{}) {}
	id, err := m.ConnectWithSecret(context.Background(), "test", "secret", true)
	if err != nil {
		t.Fatal(err)
	}
	noRequest := func() {
		t.Helper()
		select {
		case num := <-requests:
			t.Fatalf("unexpected keepalive from connection %d", num)
		case <-time.After(1200 * time.Millisecond):
		}
	}
	yesRequest := func(want int) {
		t.Helper()
		select {
		case num := <-requests:
			if num != want {
				t.Fatalf("got connection %d, want %d", num, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("missing keepalive")
		}
	}
	noRequest()
	settings.DefaultKeepAlive = 1
	if err := st.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	noRequest() // previously opened session stays disabled
	id, err = m.Reconnect(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	yesRequest(2)
	settings.DefaultKeepAlive = 0
	if err := st.UpdateSettings(settings); err != nil {
		t.Fatal(err)
	}
	yesRequest(2) // previously opened session retains interval
	id, err = m.Reconnect(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	noRequest() // new connection adopts zero without creating a ticker
	if err := m.Close(id); err != nil {
		t.Fatal(err)
	}
}

func TestSaveTerminalOutput(t *testing.T) {
	file := filepath.Join(t.TempDir(), "terminal.txt")
	a := NewApp()
	want := "user@server$ ls\r\nпапка.txt\r\n"
	if err := a.SaveTerminalOutput(file, want); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(file)
	if err != nil || string(got) != want {
		t.Fatalf("save failed: %q %v", got, err)
	}
	if err := a.SaveTerminalOutput("", want); err == nil {
		t.Fatal("empty filename accepted")
	}
}

func TestInteractiveAuthenticationExplicitAnswer(t *testing.T) {
	received := make(chan string, 16)
	cfg := &ssh.ServerConfig{KeyboardInteractiveCallback: func(m ssh.ConnMetadata, challenge ssh.KeyboardInteractiveChallenge) (*ssh.Permissions, error) {
		answers, err := challenge("Login", "The server is asking a hidden question:", []string{"Enter server password:"}, []bool{false})
		if err != nil {
			return nil, err
		}
		if len(answers) != 1 {
			return nil, fmt.Errorf("wrong answer count")
		}
		received <- m.User() + ":" + answers[0]
		want := "connection-password"
		if m.User() == "manual" {
			want = "different-answer"
		}
		if answers[0] != want {
			return nil, fmt.Errorf("bad answer")
		}
		if m.User() == "multi" {
			_, err = challenge("Login", "", []string{"Another question:"}, []bool{false})
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("second question should not be answered")
		}
		return nil, nil
	}}
	cfg.AddHostKey(testSigner(t))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer nc.Close()
				sc, chans, reqs, err := ssh.NewServerConn(nc, cfg)
				if err != nil {
					return
				}
				defer sc.Close()
				go ssh.DiscardRequests(reqs)
				for nc := range chans {
					ch, rs, err := nc.Accept()
					if err != nil {
						continue
					}
					go func() {
						defer ch.Close()
						for r := range rs {
							r.Reply(true, nil)
							if r.Type == "shell" {
								_, _ = io.Copy(io.Discard, ch)
								return
							}
						}
					}()
				}
			}()
		}
	}()
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	pi, _ := strconv.Atoi(port)
	st := testStore(t)
	var profiles []Profile
	for _, name := range []string{"use", "manual", "cancel", "multi"} {
		profiles = append(profiles, Profile{ID: name, Name: name, Host: host, Port: pi, Username: name, AuthType: "password"})
	}
	if err := st.SetProfiles(nil, profiles); err != nil {
		t.Fatal(err)
	}
	sec := &testSecrets{data: map[string]string{}}
	m := NewSSHManager(st, sec)
	defer m.CloseAll()
	m.hostPrompt = func(context.Context) hostKeyPrompt { return func(string, string) bool { return true } }
	questions := make(chan sshQuestion, 8)
	m.emit = func(ctx context.Context, name string, data ...interface{}) {
		if name == "auth:question" {
			questions <- data[0].(sshQuestion)
		}
	}
	type result struct {
		id  string
		err error
	}
	connect := func(name string, use, cancel bool, answer string) result {
		t.Helper()
		done := make(chan result, 1)
		go func() {
			id, err := m.ConnectWithSecret(context.Background(), name, "connection-password", true)
			done <- result{id, err}
		}()
		var q sshQuestion
		select {
		case q = <-questions:
		case <-time.After(4 * time.Second):
			t.Fatal("server question not shown")
		}
		if !q.CanUsePassword || q.ProfileID != name || !strings.Contains(q.Question, "Enter server password:") {
			t.Fatalf("question: %+v", q)
		}
		select {
		case r := <-received:
			t.Fatalf("password sent without explicit answer: %q", r)
		case <-time.After(80 * time.Millisecond):
		}
		if err := m.AnswerQuestion(q.ID, answer, use, cancel); err != nil {
			t.Fatal(err)
		}
		if err := m.AnswerQuestion(q.ID, "second answer", false, false); err == nil {
			t.Fatal("duplicate response accepted")
		}
		select {
		case res := <-done:
			return res
		case <-time.After(4 * time.Second):
			t.Fatal("connection not resolved")
			return result{}
		}
	}
	res := connect("use", true, false, "")
	if res.err != nil {
		t.Fatal(res.err)
	}
	if got := <-received; got != "use:connection-password" {
		t.Fatal(got)
	}
	if value, _ := sec.Get("use"); value != "connection-password" {
		t.Fatal("explicitly used password not saved")
	}
	_ = m.Close(res.id)
	res = connect("manual", false, false, "different-answer")
	if res.err != nil {
		t.Fatal(res.err)
	}
	if got := <-received; got != "manual:different-answer" {
		t.Fatal(got)
	}
	if value, _ := sec.Get("manual"); value != "" {
		t.Fatal("interactive response or unrelated original password was saved")
	}
	_ = m.Close(res.id)
	res = connect("cancel", false, true, "")
	if res.err == nil || !strings.Contains(res.err.Error(), "INTERACTIVE_CANCELLED") {
		t.Fatalf("cancel: %v", res.err)
	}
	res = connect("multi", true, false, "")
	if res.err == nil || !strings.Contains(res.err.Error(), "INTERACTIVE_UNSUPPORTED") {
		t.Fatalf("second prompt: %v", res.err)
	}
	if got := <-received; got != "multi:connection-password" {
		t.Fatal(got)
	}
	select {
	case q := <-questions:
		t.Fatalf("unexpected second question after first response: %+v", q)
	default:
	}
}

func TestDPAPIStoreOnDemand(t *testing.T) {
	if goruntime.GOOS != "windows" {
		t.Skip("requires native Windows DPAPI")
	}
	dir := t.TempDir()
	a, err := NewSecretStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.Set("p", "sample-password-one"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "secrets.dat"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte("sample-password-one")) {
		t.Fatal("plaintext password on disk")
	}
	other, err := NewSecretStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = other.Set("p", "sample-password-two"); err != nil {
		t.Fatal(err)
	}
	if got, err := a.Get("p"); err != nil || got != "sample-password-two" {
		t.Fatalf("old store held a stale decrypted cache: %v", err)
	}
	if err = os.WriteFile(filepath.Join(dir, "secrets.dat"), []byte("invalid cipher"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = a.Get("p"); err == nil {
		t.Fatal("credential read failure ignored")
	}
}

func exerciseFolderTransfers(t *testing.T, m *SSHManager, sid, remoteRoot string) {
	t.Helper()
	local := filepath.Join(t.TempDir(), "album")
	if err := os.MkdirAll(filepath.Join(local, "nested", "empty"), 0700); err != nil {
		t.Fatal(err)
	}
	payload := bytes.Repeat([]byte("folder-transfer-data\n"), 12000)
	if err := os.WriteFile(filepath.Join(local, "nested", "файл.txt"), payload, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, "zero"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("outside"), 0600); err != nil {
		t.Fatal(err)
	}
	links := os.Symlink(outside, filepath.Join(local, "local-link")) == nil
	var progress []FolderTransferProgress
	r, err := SftpUploadFolder(m, sid, local, ".", false, func(p FolderTransferProgress) { progress = append(progress, p) })
	if err != nil {
		t.Fatal(err)
	}
	if r.Files != 2 || r.Directories != 3 || r.Bytes != int64(len(payload)) || links && r.Skipped != 1 {
		t.Fatalf("upload: %+v", r)
	}
	if len(progress) < 2 || progress[0].Phase != "scan" || progress[len(progress)-1].Phase != "done" || progress[len(progress)-1].Bytes != int64(len(payload)) {
		t.Fatalf("progress: %+v", progress)
	}
	// Keep fixture filesystem paths and SFTP protocol paths separate. The
	// server's RealPath result is slash-absolute on every OS (including /C:/...
	// on Windows), while filepath.ToSlash on a Windows path omits that prefix.
	remoteBase, err := SftpListDirectory(m, sid, ".")
	if err != nil {
		t.Fatal(err)
	}
	if !path.IsAbs(remoteBase.Path) {
		t.Fatalf("SFTP server returned a non-absolute path: %q", remoteBase.Path)
	}
	remoteAlbum := path.Join(remoteBase.Path, "album")
	remoteFolder := filepath.Join(remoteRoot, "album")
	if got, err := os.ReadFile(filepath.Join(remoteFolder, "nested", "файл.txt")); err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("uploaded data: %v", err)
	}
	if _, err := os.Stat(filepath.Join(remoteFolder, "nested", "empty")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(remoteFolder, "local-link")); !os.IsNotExist(err) {
		t.Fatal("source symlink was followed")
	}
	if err := os.WriteFile(filepath.Join(remoteFolder, "keep.txt"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	// Linux permissions on the existing server objects must survive merging.
	originalModes := map[string]os.FileMode{}
	for name, mode := range map[string]os.FileMode{".": 0o750, "nested": 0o710, filepath.Join("nested", "файл.txt"): 0o751, "zero": 0o600} {
		full := filepath.Join(remoteFolder, name)
		if goruntime.GOOS != "windows" {
			if err := os.Chmod(full, mode); err != nil {
				t.Fatal(err)
			}
		}
		info, err := os.Stat(full)
		if err != nil {
			t.Fatal(err)
		}
		originalModes[name] = info.Mode()
	}
	if err := os.WriteFile(filepath.Join(local, "nested", "файл.txt"), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := SftpUploadFolder(m, sid, local, ".", false, nil); err == nil || !strings.Contains(err.Error(), "FOLDER_EXISTS") {
		t.Fatalf("upload overwrite not blocked: %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(remoteFolder, "nested", "файл.txt")); !bytes.Equal(got, payload) {
		t.Fatal("changed before confirmation")
	}
	if _, err := SftpUploadFolder(m, sid, local, ".", true, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(remoteFolder, "nested", "файл.txt")); string(got) != "new" {
		t.Fatal("upload overwrite failed")
	}
	if got, _ := os.ReadFile(filepath.Join(remoteFolder, "keep.txt")); string(got) != "keep" {
		t.Fatal("unrelated file deleted")
	}
	for name, want := range originalModes {
		info, err := os.Stat(filepath.Join(remoteFolder, name))
		if err != nil || info.Mode() != want {
			t.Fatalf("folder merge changed %s mode (want %v): %v %v", name, want, info, err)
		}
	}
	remoteLink := os.Symlink(outside, filepath.Join(remoteFolder, "remote-link")) == nil
	dest := t.TempDir()
	progress = nil
	r, err = SftpDownloadFolder(m, sid, remoteAlbum, dest, false, func(p FolderTransferProgress) { progress = append(progress, p) })
	if err != nil {
		t.Fatal(err)
	}
	if r.Files != 3 || r.Directories != 3 || r.Bytes != 7 || remoteLink && r.Skipped != 1 {
		t.Fatalf("download: %+v", r)
	}
	downloaded := filepath.Join(dest, "album")
	if got, _ := os.ReadFile(filepath.Join(downloaded, "nested", "файл.txt")); string(got) != "new" {
		t.Fatal("download wrong content")
	}
	if _, err := os.Stat(filepath.Join(downloaded, "nested", "empty")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(downloaded, "remote-link")); !os.IsNotExist(err) {
		t.Fatal("remote symlink followed")
	}
	if err := os.WriteFile(filepath.Join(downloaded, "local-only.txt"), []byte("local"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(remoteFolder, "nested", "файл.txt"), []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := SftpDownloadFolder(m, sid, remoteAlbum, dest, false, nil); err == nil || !strings.Contains(err.Error(), "FOLDER_EXISTS") {
		t.Fatalf("download overwrite not blocked: %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(downloaded, "nested", "файл.txt")); string(got) != "new" {
		t.Fatal("download changed before confirmation")
	}
	if _, err := SftpDownloadFolder(m, sid, remoteAlbum, dest, true, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(downloaded, "nested", "файл.txt")); string(got) != "replacement" {
		t.Fatal("download overwrite failed")
	}
	if got, _ := os.ReadFile(filepath.Join(downloaded, "local-only.txt")); string(got) != "local" {
		t.Fatal("local unrelated file lost")
	}
	if goruntime.GOOS != "windows" {
		bad := filepath.Join(remoteRoot, "bad")
		if err := os.Mkdir(bad, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bad, "bad:name"), []byte("bad"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := SftpDownloadFolder(m, sid, path.Join(remoteBase.Path, "bad"), dest, false, nil); err == nil || !strings.Contains(err.Error(), "WINDOWS_NAME") {
			t.Fatalf("illegal name accepted: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dest, "bad")); !os.IsNotExist(err) {
			t.Fatal("invalid source partially created destination")
		}
		caseDir := filepath.Join(remoteRoot, "case-collision")
		if err := os.Mkdir(caseDir, 0700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"Case", "case"} {
			if err := os.WriteFile(filepath.Join(caseDir, name), []byte(name), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := SftpDownloadFolder(m, sid, path.Join(remoteBase.Path, "case-collision"), dest, false, nil); err == nil || !strings.Contains(err.Error(), "WINDOWS_NAME_COLLISION") {
			t.Fatalf("case collision accepted: %v", err)
		}
	}
	if links {
		conflict := filepath.Join(t.TempDir(), "target")
		if err := os.MkdirAll(filepath.Join(conflict, "album"), 0700); err != nil {
			t.Fatal(err)
		}
		externalDir := t.TempDir()
		if err := os.Symlink(externalDir, filepath.Join(conflict, "album", "nested")); err != nil {
			t.Fatal(err)
		}
		if _, err := SftpDownloadFolder(m, sid, remoteAlbum, conflict, true, nil); err == nil || !strings.Contains(err.Error(), "DESTINATION_CONFLICT") {
			t.Fatalf("symlink destination accepted: %v", err)
		}
		if entries, _ := os.ReadDir(externalDir); len(entries) != 0 {
			t.Fatal("wrote outside destination")
		}
	}
}
func TestWindowsSftpFolderNames(t *testing.T) {
	for _, name := range []string{"", ".", "..", "a/b", "a\\b", "C:evil", "bad.", "bad ", "NUL.txt", "COM1", "LPT9.txt", "CONIN$", "a\x01b"} {
		if windowsFolderComponent(name) {
			t.Fatalf("unsafe name accepted: %q", name)
		}
	}
	for _, name := range []string{"файл.txt", ".env", "COM10.txt", "normal-name", "hello world"} {
		if !windowsFolderComponent(name) {
			t.Fatalf("valid name rejected: %q", name)
		}
	}
}

// Simulate SFTP metadata responses to exercise refusal and ignored SETSTAT,
// as an unprivileged test server cannot create files owned by arbitrary users.
type remoteUploadTestInfo struct{ stat sftp.FileStat }

func (i remoteUploadTestInfo) Name() string       { return "file" }
func (i remoteUploadTestInfo) Size() int64        { return int64(i.stat.Size) }
func (i remoteUploadTestInfo) Mode() os.FileMode  { return i.stat.FileMode() }
func (i remoteUploadTestInfo) ModTime() time.Time { return i.stat.ModTime() }
func (i remoteUploadTestInfo) IsDir() bool        { return i.Mode().IsDir() }
func (i remoteUploadTestInfo) Sys() any           { return &i.stat }

type uploadTestClient struct {
	files                                        map[string]sftp.FileStat
	denyOwner, denyMode, ignoreOwner, ignoreMode bool
	renames                                      int
	operations                                   []string
}

func (c *uploadTestClient) Lstat(name string) (os.FileInfo, error) {
	s, ok := c.files[name]
	if !ok {
		return nil, os.ErrNotExist
	}
	return remoteUploadTestInfo{s}, nil
}
func (c *uploadTestClient) HasExtension(name string) (string, bool) {
	return "1", name == "posix-rename@openssh.com"
}
func (c *uploadTestClient) Chown(name string, uid, gid int) error {
	c.operations = append(c.operations, "chown")
	if c.denyOwner {
		return os.ErrPermission
	}
	if !c.ignoreOwner {
		s := c.files[name]
		s.UID = uint32(uid)
		s.GID = uint32(gid)
		s.Mode &^= 0o6000
		c.files[name] = s
	}
	return nil
}
func (c *uploadTestClient) Chmod(name string, mode os.FileMode) error {
	c.operations = append(c.operations, "chmod")
	if c.denyMode {
		return os.ErrPermission
	}
	if !c.ignoreMode {
		s := c.files[name]
		s.Mode = 0o100000 | uint32(mode.Perm())
		if mode&os.ModeSetuid != 0 {
			s.Mode |= 0o4000
		}
		if mode&os.ModeSetgid != 0 {
			s.Mode |= 0o2000
		}
		if mode&os.ModeSticky != 0 {
			s.Mode |= 0o1000
		}
		c.files[name] = s
	}
	return nil
}
func (c *uploadTestClient) Rename(tmp, dest string) error {
	c.operations = append(c.operations, "rename")
	c.files[dest] = c.files[tmp]
	delete(c.files, tmp)
	c.renames++
	return nil
}
func (c *uploadTestClient) PosixRename(tmp, dest string) error { return c.Rename(tmp, dest) }
func TestRemoteUploadPreservesMetadata(t *testing.T) {
	old := sftp.FileStat{Mode: 0o106751, UID: 42, GID: 77, Size: 13, Mtime: 123}
	tmp := sftp.FileStat{Mode: 0o100600, UID: 1000, GID: 1000, Size: 99, Mtime: 321}
	for _, tc := range []struct {
		name  string
		setup func(*uploadTestClient)
		fail  bool
	}{
		{"owner group and mode", func(c *uploadTestClient) {}, false},
		{"owner refused", func(c *uploadTestClient) { c.denyOwner = true }, true},
		{"owner ignored", func(c *uploadTestClient) { c.ignoreOwner = true }, true},
		{"mode refused", func(c *uploadTestClient) { c.denyMode = true }, true},
		{"mode ignored", func(c *uploadTestClient) { c.ignoreMode = true }, true},
		{"destination changed", func(c *uploadTestClient) { s := c.files["dest"]; s.Mode = 0o100644; c.files["dest"] = s }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &uploadTestClient{files: map[string]sftp.FileStat{"dest": old, "tmp": tmp}}
			existing, err := remoteUploadDestination(c, "dest", true)
			if err != nil {
				t.Fatal(err)
			}
			tc.setup(c)
			before := c.files["dest"]
			err = finishRemoteUpload(c, "tmp", "dest", existing)
			if tc.fail {
				if err == nil || c.renames != 0 {
					t.Fatalf("unsafe replacement: %v", err)
				}
				got := c.files["dest"]
				if got.Mode != before.Mode || got.UID != before.UID || got.GID != before.GID || got.Size != before.Size {
					t.Fatal("original changed after failure")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := c.files["dest"]
			if got.Mode != old.Mode || got.UID != old.UID || got.GID != old.GID || got.Size != tmp.Size || got.Mtime != tmp.Mtime || c.renames != 1 {
				t.Fatalf("metadata mismatch: %+v", got)
			}
			if strings.Join(c.operations, ",") != "chown,chmod,rename" {
				t.Fatalf("wrong operation order %v", c.operations)
			}
		})
	}
	t.Run("new file defaults", func(t *testing.T) {
		c := &uploadTestClient{files: map[string]sftp.FileStat{"tmp": tmp}}
		existing, err := remoteUploadDestination(c, "dest", false)
		if err != nil || existing != nil {
			t.Fatalf("new destination %v", err)
		}
		if err = finishRemoteUpload(c, "tmp", "dest", existing); err != nil {
			t.Fatal(err)
		}
		if strings.Join(c.operations, ",") != "rename" {
			t.Fatal(c.operations)
		}
	})
}

// The About dialog, executable metadata, and distribution artifacts must stay
// in sync when the public release version changes.
func TestReleaseMetadataAndLicenses(t *testing.T) {
	info := NewApp().GetAppInfo()
	config, err := os.ReadFile("wails.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Author struct {
			Name  string
			Email string
		}
		Info struct {
			ProductVersion string
			Copyright      string
			Comments       string
		}
	}
	if err := json.Unmarshal(config, &cfg); err != nil {
		t.Fatal(err)
	}
	if info.Version != cfg.Info.ProductVersion || info.Copyright != cfg.Info.Copyright ||
		cfg.Author.Name != "Hyacinth55" || cfg.Author.Email != "" ||
		!strings.Contains(cfg.Info.Comments, info.RepositoryURL) {
		t.Fatalf("release metadata differs: %+v", info)
	}
	for _, name := range []string{"LICENSE", "THIRD_PARTY_NOTICES.txt"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if len(b) == 0 || !strings.Contains(NewApp().GetLicenseNotices(), string(b)) {
			t.Fatalf("license not embedded: %s", name)
		}
	}
	installer, err := os.ReadFile("installer/nephilterm.iss")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(installer), `#define MyAppVersion "`+info.Version+`"`) ||
		!strings.Contains(string(installer), info.RepositoryURL) ||
		!strings.Contains(string(installer), info.Copyright) {
		t.Fatal("installer metadata differs")
	}
	build, err := os.ReadFile("build.cmd")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"LICENSE", "THIRD_PARTY_NOTICES.txt"} {
		if !strings.Contains(string(installer), name) || !strings.Contains(string(build), name) {
			t.Fatalf("license absent from distribution: %s", name)
		}
	}
}

func exerciseBatchTransfers(t *testing.T, m *SSHManager, id, remoteRoot string) {
	t.Helper()
	local := t.TempDir()
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name string, expected []byte) {
		t.Helper()
		got, err := os.ReadFile(name)
		if err != nil || !bytes.Equal(got, expected) {
			t.Fatalf("file %s: len=%d, error %v", name, len(got), err)
		}
	}
	expectDir := func(name string) {
		t.Helper()
		info, err := os.Stat(name)
		if err != nil || !info.IsDir() {
			t.Fatalf("directory %s: %v", name, err)
		}
	}
	file := filepath.Join(local, "batch-single.txt")
	folder := filepath.Join(local, "batch-folder")
	newFile := filepath.Join(folder, "nested", "new.txt")
	keepFile := filepath.Join(folder, "nested", "keep.txt")
	payload := bytes.Repeat([]byte("batch payload"), 150000)
	write(file, payload)
	write(newFile, []byte("new"))
	write(keepFile, []byte("not replacing"))
	if err := os.MkdirAll(filepath.Join(folder, "empty"), 0755); err != nil {
		t.Fatal(err)
	}
	remoteFile := filepath.Join(remoteRoot, "batch-single.txt")
	remoteFolder := filepath.Join(remoteRoot, "batch-folder")
	remoteKeep := filepath.Join(remoteFolder, "nested", "keep.txt")
	write(remoteFile, []byte("old"))
	write(remoteKeep, []byte("keep original"))
	write(filepath.Join(remoteFolder, "unrelated.txt"), []byte("unrelated"))
	if goruntime.GOOS != "windows" {
		if err := os.Chmod(remoteFile, 0751); err != nil {
			t.Fatal(err)
		}
	}
	oldInfo, err := os.Stat(remoteFile)
	if err != nil {
		t.Fatal(err)
	}
	listed, err := SftpListDirectory(m, id, ".")
	if err != nil {
		t.Fatal(err)
	}
	sources := []string{file, folder}
	preview, err := SftpPreviewTransfer(m, id, "upload", sources, listed.Path, false)
	if err != nil || len(preview.Conflicts) != 2 || preview.TotalFiles != 3 || preview.TotalBytes != int64(len(payload)+len("new")+len("not replacing")) {
		t.Fatalf("upload preview %+v: %v", preview, err)
	}
	if preview.Conflicts[0].Source.Path != file || preview.Conflicts[0].Destination.Path != path.Join(listed.Path, "batch-single.txt") || preview.Conflicts[0].Destination.Size != 3 || preview.Conflicts[0].Source.Size != int64(len(payload)) {
		t.Fatalf("incorrect comparison %+v", preview.Conflicts[0])
	}
	check(remoteFile, []byte("old"))
	check(remoteKeep, []byte("keep original"))
	// A change after preview must reject the entire batch before copying anything.
	write(remoteFile, []byte("changed on remote"))
	if _, err = SftpBatchTransfer(m, id, "upload", sources, listed.Path, false, preview.Token, []string{preview.Conflicts[0].Destination.Path}, nil); err == nil || !strings.Contains(err.Error(), "TRANSFER_CHANGED") {
		t.Fatalf("stale upload preview: %v", err)
	}
	check(remoteFile, []byte("changed on remote"))
	if _, err = os.Stat(filepath.Join(remoteFolder, "nested", "new.txt")); !os.IsNotExist(err) {
		t.Fatal("stale preview created new file")
	}
	preview, err = SftpPreviewTransfer(m, id, "upload", sources, listed.Path, false)
	if err != nil {
		t.Fatal(err)
	}
	var progress []FolderTransferProgress
	result, err := SftpBatchTransfer(m, id, "upload", sources, listed.Path, false, preview.Token, []string{preview.Conflicts[0].Destination.Path}, func(p FolderTransferProgress) { progress = append(progress, p) })
	if err != nil || result.Files != 2 || result.SkippedConflicts != 1 || result.Bytes != int64(len(payload)+3) {
		t.Fatalf("upload %+v: %v", result, err)
	}
	last := progress[len(progress)-1]
	if last.Phase != "done" || last.Files != 2 || last.TotalFiles != 2 || last.Bytes != result.Bytes || last.TotalBytes != result.Bytes {
		t.Fatalf("upload progress %+v", progress)
	}
	check(remoteFile, payload)
	check(remoteKeep, []byte("keep original"))
	check(filepath.Join(remoteFolder, "nested", "new.txt"), []byte("new"))
	check(filepath.Join(remoteFolder, "unrelated.txt"), []byte("unrelated"))
	expectDir(filepath.Join(remoteFolder, "empty"))
	after, err := os.Stat(remoteFile)
	if err != nil || after.Mode() != oldInfo.Mode() {
		t.Fatalf("replacement mode: %v / %v", after, err)
	}
	// Mixed download, replace an existing file, skip another; unrelated files remain.
	download := t.TempDir()
	downloadFile := filepath.Join(download, "batch-single.txt")
	downloadKeep := filepath.Join(download, "batch-folder", "nested", "keep.txt")
	write(downloadFile, []byte("old download"))
	write(downloadKeep, []byte("local unchanged"))
	remoteSources := []string{path.Join(listed.Path, "batch-single.txt"), path.Join(listed.Path, "batch-folder")}
	preview, err = SftpPreviewTransfer(m, id, "download", remoteSources, download, false)
	if err != nil || len(preview.Conflicts) != 2 || preview.TotalFiles != 4 {
		t.Fatalf("download preview %+v: %v", preview, err)
	}
	progress = nil
	result, err = SftpBatchTransfer(m, id, "download", remoteSources, download, false, preview.Token, []string{preview.Conflicts[0].Destination.Path}, func(p FolderTransferProgress) { progress = append(progress, p) })
	if err != nil || result.Files != 3 || result.SkippedConflicts != 1 {
		t.Fatalf("download %+v: %v", result, err)
	}
	last = progress[len(progress)-1]
	if last.Phase != "done" || last.TotalFiles != 3 || last.Files != 3 || last.Bytes != result.Bytes || last.TotalBytes != result.Bytes {
		t.Fatalf("download progress %+v", progress)
	}
	check(downloadFile, payload)
	check(downloadKeep, []byte("local unchanged"))
	check(filepath.Join(download, "batch-folder", "nested", "new.txt"), []byte("new"))
	expectDir(filepath.Join(download, "batch-folder", "empty"))
	// Preserve the single-file Save As workflow with an independent destination filename.
	saveAs := filepath.Join(download, "renamed.txt")
	preview, err = SftpPreviewTransfer(m, id, "download", remoteSources[:1], saveAs, true)
	if err != nil {
		t.Fatal(err)
	}
	result, err = SftpBatchTransfer(m, id, "download", remoteSources[:1], saveAs, true, preview.Token, nil, nil)
	if err != nil || result.Files != 1 || result.Bytes != int64(len(payload)) {
		t.Fatalf("save as %+v %v", result, err)
	}
	check(saveAs, payload)
}

func TestTerminalWorkingDirectoryResponse(t *testing.T) {
	for _, path := range []string{"/", "/tmp/with spaces", "/tmp/фото\n"} {
		raw := []byte("shell startup\n" + terminalCwdMarker + path + "\x00")
		got, err := parseTerminalWorkingDir(raw)
		if err != nil || got != path {
			t.Fatalf("path %q: got %q, err=%v", path, got, err)
		}
	}
	for _, raw := range []string{
		"/tmp\x00", terminalCwdMarker + "\x00",
		terminalCwdMarker + "relative\x00", terminalCwdMarker + "/tmp",
		terminalCwdMarker + "/tmp\x00extra", terminalCwdMarker + "/x\x00/y\x00",
		terminalCwdMarker + "/\xff\x00",
	} {
		if _, err := parseTerminalWorkingDir([]byte(raw)); err == nil {
			t.Fatalf("accepted malformed working directory response %q", raw)
		}
	}
	var output cwdOutput
	if n, err := output.Write(make([]byte, 65536)); err != nil || n != 65536 {
		t.Fatalf("initial output: n=%d err=%v", n, err)
	}
	if _, err := output.Write([]byte("x")); err == nil {
		t.Fatal("terminal directory output limit not enforced")
	}
}
