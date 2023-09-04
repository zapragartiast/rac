// Package sshhost waits for a freshly created host: SSH answers with the
// deploy key, cloud-init has finished, and the host key is known.
package sshhost

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// ErrHostKeyChanged means the host presented a key other than the pinned one.
// It is never retried: it may mean someone else is answering at that address.
var ErrHostKeyChanged = errors.New("host key changed")

// Target says how to reach a host.
type Target struct {
	// Addr is host:port.
	Addr   string
	User   string
	Signer ssh.Signer
	// Pinned is the expected host key in authorized_keys format. When empty,
	// the first key seen is accepted and returned to be pinned.
	Pinned string
	// Timeout bounds the whole wait; Interval is the pause between attempts.
	Timeout  time.Duration
	Interval time.Duration
}

// waitScript waits for cloud-init where it exists. Status 2 means it finished
// with recoverable errors, which does not stop a deployment.
const waitScript = `if command -v cloud-init >/dev/null 2>&1; then
  cloud-init status --wait >/dev/null
  rc=$?
  if [ "$rc" -eq 2 ]; then exit 0; fi
  exit "$rc"
fi`

// Wait retries until the host is ready and returns its host key.
func Wait(ctx context.Context, t Target) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, t.Timeout)
	defer cancel()
	var last error
	for {
		key, err := attempt(ctx, t)
		if err == nil {
			return key, nil
		}
		if errors.Is(err, ErrHostKeyChanged) {
			return "", err
		}
		last = err
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("host %s not ready after %s: %w", t.Addr, t.Timeout, last)
		case <-time.After(t.Interval):
		}
	}
}

func attempt(ctx context.Context, t Target) (string, error) {
	client, seen, err := dial(ctx, t)
	if err != nil {
		return "", err
	}
	defer func() { _ = client.Close() }()

	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer func() { _ = session.Close() }()
	var stderr bytes.Buffer
	session.Stderr = &stderr
	if err := session.Run(waitScript); err != nil {
		return "", fmt.Errorf("cloud-init: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return seen, nil
}

// Conn is an open connection to a host, for running read-only checks.
type Conn struct {
	client *ssh.Client
}

// Connect opens a connection. Pinned must be set: unlike Wait, nothing here
// may trust a key it has not seen before.
func Connect(ctx context.Context, t Target) (*Conn, error) {
	if t.Pinned == "" {
		return nil, errors.New("connecting needs a pinned host key")
	}
	client, _, err := dial(ctx, t)
	if err != nil {
		return nil, err
	}
	return &Conn{client: client}, nil
}

// Run runs a command and reports a non-zero exit as an error.
func (c *Conn) Run(ctx context.Context, cmd string) error {
	session, err := c.client.NewSession()
	if err != nil {
		return err
	}
	defer func() { _ = session.Close() }()
	done := make(chan error, 1)
	go func() { done <- session.Run(cmd) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close closes the connection.
func (c *Conn) Close() error { return c.client.Close() }

// dial opens an authenticated client and returns the host key it saw.
func dial(ctx context.Context, t Target) (*ssh.Client, string, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", t.Addr)
	if err != nil {
		return nil, "", err
	}
	// Only the handshake is bound by the context's deadline.
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	seen := ""
	var keyErr error
	cfg := &ssh.ClientConfig{
		User:    t.User,
		Auth:    []ssh.AuthMethod{ssh.PublicKeys(t.Signer)},
		Timeout: 10 * time.Second,
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			seen = strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key)))
			if t.Pinned != "" && seen != t.Pinned {
				keyErr = fmt.Errorf("%w: %s presented %s, pinned %s", ErrHostKeyChanged, t.Addr, ssh.FingerprintSHA256(key), fingerprint(t.Pinned))
				return keyErr
			}
			return nil
		},
	}
	c, chans, reqs, err := ssh.NewClientConn(conn, t.Addr, cfg)
	if err != nil {
		_ = conn.Close()
		if keyErr != nil {
			return nil, "", keyErr
		}
		return nil, "", err
	}
	_ = conn.SetDeadline(time.Time{})
	return ssh.NewClient(c, chans, reqs), seen, nil
}

func fingerprint(authorized string) string {
	key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(authorized))
	if err != nil {
		return "(unreadable)"
	}
	return ssh.FingerprintSHA256(key)
}
