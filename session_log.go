package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

type SessionLogger struct {
	owner  *Store // immutable for logs created by Store.openSessionLog
	mu     sync.Mutex
	file   *os.File
	failed error
	plain  terminalLogText
}

func OpenSessionLog(logDir, serverName string) (*SessionLogger, error) {
	logDir = ResolveLogDirectory(logDir)
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		return nil, err
	}
	name := sanitizeFileName(serverName)
	if name == "" {
		name = "session"
	}
	prefix := fmt.Sprintf("%s_%s", name, time.Now().Format("2006-01-02_15-04-05"))
	for i := 1; ; i++ {
		base := prefix
		if i > 1 {
			base += fmt.Sprintf("_%d", i)
		}
		f, err := os.OpenFile(filepath.Join(logDir, base+".log"), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if _, err = fmt.Fprintf(f, "# NephilTerm %s — %s (UTF-8)\r\n", strings.NewReplacer("\r", " ", "\n", " ").Replace(serverName), time.Now().Format("2006-01-02 15:04:05")); err != nil {
			f.Close()
			return nil, err
		}
		return &SessionLogger{file: f}, nil
	}
}

// Opening/registering a session log and disabling logging are serialized by
// the store mutex. The existing session may keep its logger pointer; a
// closed SessionLogger ignores subsequent writes and cannot be reopened.
func (s *Store) openSessionLog(title string) (*SessionLogger, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.store.Settings.LogEnabled {
		return nil, nil
	}
	l, err := OpenSessionLog(s.store.Settings.LogDirectory, title)
	if err != nil {
		return nil, err
	}
	if s.activeLogs == nil {
		s.activeLogs = make(map[*SessionLogger]struct{})
	}
	l.owner = s
	s.activeLogs[l] = struct{}{}
	return l, nil
}

func (l *SessionLogger) Write(p []byte) error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil || l.failed != nil {
		return nil
	}
	var cleaned bytes.Buffer
	l.plain.feed(p, &cleaned)
	if cleaned.Len() == 0 {
		return nil
	}
	_, err := l.file.Write(cleaned.Bytes())
	if err != nil {
		l.failed = err
	}
	return err
}
func (l *SessionLogger) Close() error {
	if l == nil {
		return nil
	}
	if l.owner != nil {
		l.owner.mu.Lock()
		defer l.owner.mu.Unlock()
		delete(l.owner.activeLogs, l)
	}
	return l.closeFile()
}

func (l *SessionLogger) closeFile() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	f := l.file
	l.file = nil
	var writeErr error
	if l.failed == nil {
		var tail bytes.Buffer
		l.plain.finish(&tail)
		if tail.Len() > 0 {
			_, writeErr = f.Write(tail.Bytes())
		}
	}
	return errors.Join(writeErr, f.Close())
}
func sanitizeFileName(s string) string {
	var out []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			out = append(out, r)
		} else if r == ' ' || r == '.' {
			out = append(out, '_')
		}
		if len(out) == 80 {
			break
		}
	}
	return string(out)
}

func DefaultLogDirectory() string {
	exe, err := os.Executable()
	if err != nil {
		return filepath.Join(os.TempDir(), appDirName, "logs")
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		exe, _ = os.Executable()
	}
	dir := filepath.Dir(exe)
	// Installed under Program Files: the standard user cannot write next to the executable.
	for _, root := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		if root != "" {
			rel, err := filepath.Rel(root, dir)
			if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
				if cfg, err := os.UserConfigDir(); err == nil {
					return filepath.Join(cfg, appDirName, "logs")
				}
			}
		}
	}
	return filepath.Join(dir, "logs")
}

func ResolveLogDirectory(configured string) string {
	if configured != "" {
		return configured
	}
	return DefaultLogDirectory()
}

// A plain-text terminal transcript. Keep the current editable line across reads:
// a PTY can split an escape sequence, a UTF-8 character or an edited command
// across any number of chunks. Only completed lines are appended to disk.
type logParseState uint8

const (
	logText logParseState = iota
	logEscape
	logEscapeIntermediate
	logCSI
	logOSC
	logString
	logStringEscape
)
const maxLogLine = 1 << 20 // bound memory and cursor positions for remote output
const maxLogCSI = 256

type terminalLogText struct {
	state       logParseState
	stringState logParseState
	csi         []byte
	csiOverflow bool
	pendingUTF8 []byte
	line        []rune
	column      int
	alternate   bool
}

func (p *terminalLogText) flushLine(out *bytes.Buffer, newline bool) {
	if !p.alternate {
		out.WriteString(string(p.line))
		if newline {
			out.WriteString("\r\n")
		}
	}
	p.line = p.line[:0]
	p.column = 0
}

func (p *terminalLogText) put(r rune, out *bytes.Buffer) {
	if p.alternate {
		return
	}
	if p.column >= maxLogLine {
		p.flushLine(out, false)
	}
	for len(p.line) <= p.column {
		p.line = append(p.line, ' ')
	}
	p.line[p.column] = r
	p.column++
}

func (p *terminalLogText) decodeByte(b byte, out *bytes.Buffer) {
	if len(p.pendingUTF8) == 0 && b < utf8.RuneSelf {
		p.put(rune(b), out)
		return
	}
	p.pendingUTF8 = append(p.pendingUTF8, b)
	for utf8.FullRune(p.pendingUTF8) {
		r, n := utf8.DecodeRune(p.pendingUTF8)
		if r == utf8.RuneError && n == 1 {
			p.pendingUTF8 = p.pendingUTF8[n:]
			continue
		}
		if !unicode.IsControl(r) {
			p.put(r, out)
		}
		p.pendingUTF8 = p.pendingUTF8[n:]
	}
	if len(p.pendingUTF8) == 0 {
		p.pendingUTF8 = p.pendingUTF8[:0]
	}
}

func (p *terminalLogText) feed(data []byte, out *bytes.Buffer) {
	for _, b := range data {
		switch p.state {
		case logText:
			switch b {
			case 0x1b:
				p.pendingUTF8 = p.pendingUTF8[:0]
				p.state = logEscape
			case '\r':
				p.pendingUTF8 = p.pendingUTF8[:0]
				p.column = 0
			case '\n':
				p.pendingUTF8 = p.pendingUTF8[:0]
				p.flushLine(out, true)
			case '\b':
				if p.column > 0 {
					p.column--
				}
			case '\t':
				if !p.alternate {
					p.column = min(maxLogLine, (p.column/8+1)*8)
				}
			default:
				if b >= 0x20 && b != 0x7f {
					p.decodeByte(b, out)
				}
			}
		case logEscape:
			switch b {
			case '[':
				p.csi = p.csi[:0]
				p.csiOverflow = false
				p.state = logCSI
			case ']':
				p.state = logOSC
			case 'P', 'X', '^', '_':
				p.state = logString
			case 0x1b:
				// a fresh escape replaces the incomplete one
			default:
				if b >= 0x20 && b <= 0x2f {
					p.state = logEscapeIntermediate
				} else {
					p.state = logText
				}
			}
		case logEscapeIntermediate:
			if b == 0x1b {
				p.state = logEscape
			} else if b >= 0x30 && b <= 0x7e {
				p.state = logText
			}
		case logCSI:
			switch {
			case b == 0x1b:
				p.state = logEscape
			case b == 0x18 || b == 0x1a:
				p.state = logText
			case b >= 0x40 && b <= 0x7e:
				if !p.csiOverflow {
					p.applyCSI(b, string(p.csi), out)
				}
				p.state = logText
			default:
				if len(p.csi) < maxLogCSI {
					p.csi = append(p.csi, b)
				} else {
					p.csiOverflow = true
				}
			}
		case logOSC, logString:
			if b == 0x1b {
				p.stringState = p.state
				p.state = logStringEscape
			} else if (p.state == logOSC && b == 7) || b == 0x18 || b == 0x1a {
				p.state = logText
			}
		case logStringEscape:
			if b == '\\' || b == 0x18 || b == 0x1a || (p.stringState == logOSC && b == 7) {
				p.state = logText
			} else if b != 0x1b {
				p.state = p.stringState
			}
		}
	}
}

// Support the horizontal editing used by shells/readline, including CR,
// backspace, cursor movements and erases. Full-screen alternate buffers are not
// a line-oriented transcript; omit those redraws rather than logging screen noise.
func (p *terminalLogText) applyCSI(final byte, params string, out *bytes.Buffer) {
	if strings.HasPrefix(params, "?") && (final == 'h' || final == 'l') {
		for _, mode := range strings.Split(params[1:], ";") {
			if mode == "47" || mode == "1047" || mode == "1049" {
				next := final == 'h'
				if next != p.alternate {
					if !p.alternate && len(p.line) > 0 {
						p.flushLine(out, true)
					}
					p.line = p.line[:0]
					p.column = 0
					p.alternate = next
				}
			}
		}
		return
	}
	if p.alternate || strings.ContainsAny(params, "?><! ") {
		return
	}
	parts := strings.Split(params, ";")
	num := func(i, fallback int) int {
		if i >= len(parts) || parts[i] == "" {
			return fallback
		}
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return fallback
		}
		return min(n, maxLogLine)
	}
	n := max(1, num(0, 1))
	switch final {
	case 'C', 'a':
		p.column = min(maxLogLine, p.column+n)
	case 'D':
		p.column = max(0, p.column-n)
	case 'G', '`':
		p.column = max(0, n-1)
	case 'H', 'f':
		p.column = max(0, num(1, 1)-1)
	case 'K':
		switch num(0, 0) {
		case 0:
			if p.column < len(p.line) {
				p.line = p.line[:p.column]
			}
		case 1:
			for i := 0; i < min(p.column+1, len(p.line)); i++ {
				p.line[i] = ' '
			}
		case 2:
			p.line = p.line[:0]
		}
	case 'P':
		if p.column < len(p.line) {
			p.line = append(p.line[:p.column], p.line[min(len(p.line), p.column+n):]...)
		}
	case '@':
		if p.column < len(p.line) {
			n = min(n, maxLogLine-len(p.line))
			old := len(p.line)
			p.line = append(p.line, make([]rune, n)...)
			copy(p.line[p.column+n:], p.line[p.column:old])
			for i := p.column; i < p.column+n; i++ {
				p.line[i] = ' '
			}
		}
	case 'X':
		for i := p.column; i < min(p.column+n, len(p.line)); i++ {
			p.line[i] = ' '
		}
	}
}
func (p *terminalLogText) finish(out *bytes.Buffer) {
	if len(p.line) > 0 {
		p.flushLine(out, true)
	}
}
