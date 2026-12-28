package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

type hostKeyPrompt func(hostname, fingerprint string) bool

var knownHostsMu sync.Mutex

// Unknown keys must be explicitly trusted; changed keys are never accepted.
func hostKeyCallback(path string, confirm hostKeyPrompt) ssh.HostKeyCallback {
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		knownHostsMu.Lock()
		defer knownHostsMu.Unlock()
		if path == "" {
			return fmt.Errorf("known_hosts path missing")
		}
		raw, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		// Normalize entries written by 0.1.0, which used host:port instead of OpenSSH notation.
		if err == nil {
			var normalized []string
			changed := false
			for _, line := range strings.Split(string(raw), "\n") {
				f := strings.Fields(line)
				if len(f) == 3 && !strings.HasPrefix(f[0], "#") && !strings.ContainsAny(f[0], ",*?!|@") {
					if _, _, e := net.SplitHostPort(f[0]); e == nil {
						h := knownhosts.Normalize(f[0])
						if h != f[0] {
							line = h + " " + f[1] + " " + f[2]
							changed = true
						}
					}
				}
				normalized = append(normalized, line)
			}
			if changed {
				if err := atomicWrite(path, []byte(strings.Join(normalized, "\n"))); err != nil {
					return err
				}
			}
		} else if err := atomicWrite(path, nil); err != nil {
			return err
		}
		cb, err := knownhosts.New(path)
		if err != nil {
			return fmt.Errorf("known_hosts: %w", err)
		}
		if err = cb(hostname, remote, key); err == nil {
			return nil
		}
		var ke *knownhosts.KeyError
		if !errors.As(err, &ke) {
			return err
		}
		if len(ke.Want) > 0 {
			return fmt.Errorf("HOST_KEY_CHANGED: %s (%s)", hostname, ssh.FingerprintSHA256(key))
		}
		if confirm == nil || !confirm(hostname, ssh.FingerprintSHA256(key)) {
			return fmt.Errorf("HOST_KEY_NOT_TRUSTED: %s", hostname)
		}
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString(knownhosts.Line([]string{hostname}, key) + "\n")
		if err != nil {
			return err
		}
		return f.Sync()
	}
}
