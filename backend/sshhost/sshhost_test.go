package sshhost_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"radiant/rac/backend/sshhost"
)

func signer(t *testing.T) ssh.Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// server is a minimal SSH server: it accepts client, answers every exec with
// the next status, and keeps going until the test ends.
type server struct {
	addr    string
	hostKey ssh.Signer
	execs   atomic.Int32
}

func startServer(t *testing.T, client ssh.PublicKey, statuses ...uint32) *server {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	s := &server{addr: ln.Addr().String(), hostKey: signer(t)}
	cfg := &ssh.ServerConfig{PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
		if string(key.Marshal()) != string(client.Marshal()) {
			return nil, errors.New("unknown key")
		}
		return &ssh.Permissions{}, nil
	}}
	cfg.AddHostKey(s.hostKey)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(conn, cfg, statuses)
		}
	}()
	return s
}

func (s *server) serve(conn net.Conn, cfg *ssh.ServerConfig, statuses []uint32) {
	_, chans, reqs, err := ssh.NewServerConn(conn, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for ch := range chans {
		c, requests, err := ch.Accept()
		if err != nil {
			return
		}
		go func() {
			for r := range requests {
				if r.Type != "exec" {
					_ = r.Reply(false, nil)
					continue
				}
				_ = r.Reply(true, nil)
				i := int(s.execs.Add(1)) - 1
				code := uint32(0)
				if i < len(statuses) {
					code = statuses[i]
				}
				_, _ = c.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{code}))
				_ = c.Close()
			}
		}()
	}
}

func target(s *server, key ssh.Signer, pinned string) sshhost.Target {
	return sshhost.Target{Addr: s.addr, User: "root", Signer: key, Pinned: pinned,
		Timeout: 5 * time.Second, Interval: 10 * time.Millisecond}
}

func authorized(s ssh.Signer) string {
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(s.PublicKey())))
}

func TestFirstContactReturnsHostKey(t *testing.T) {
	key := signer(t)
	s := startServer(t, key.PublicKey())
	got, err := sshhost.Wait(context.Background(), target(s, key, ""))
	if err != nil {
		t.Fatal(err)
	}
	if got != authorized(s.hostKey) {
		t.Errorf("host key = %q, want %q", got, authorized(s.hostKey))
	}
}

func TestPinnedKeyMatches(t *testing.T) {
	key := signer(t)
	s := startServer(t, key.PublicKey())
	if _, err := sshhost.Wait(context.Background(), target(s, key, authorized(s.hostKey))); err != nil {
		t.Fatal(err)
	}
}

func TestChangedKeyIsRefusedWithoutRetry(t *testing.T) {
	key := signer(t)
	s := startServer(t, key.PublicKey())
	start := time.Now()
	_, err := sshhost.Wait(context.Background(), target(s, key, authorized(signer(t))))
	if !errors.Is(err, sshhost.ErrHostKeyChanged) {
		t.Fatalf("got %v", err)
	}
	if time.Since(start) > 3*time.Second {
		t.Error("a changed host key must fail at once, not retry until the timeout")
	}
	if s.execs.Load() != 0 {
		t.Error("nothing may run on a host with a changed key")
	}
}

func TestRetriesUntilCloudInitFinishes(t *testing.T) {
	key := signer(t)
	s := startServer(t, key.PublicKey(), 1, 1, 0)
	if _, err := sshhost.Wait(context.Background(), target(s, key, "")); err != nil {
		t.Fatal(err)
	}
	if s.execs.Load() != 3 {
		t.Errorf("attempts = %d, want 3", s.execs.Load())
	}
}

func TestWrongDeployKeyTimesOut(t *testing.T) {
	s := startServer(t, signer(t).PublicKey())
	tg := target(s, signer(t), "")
	tg.Timeout = 200 * time.Millisecond
	if _, err := sshhost.Wait(context.Background(), tg); err == nil || !strings.Contains(err.Error(), "not ready") {
		t.Fatalf("got %v", err)
	}
}

func TestConnectRunsCommandsAndNeedsAPin(t *testing.T) {
	key := signer(t)
	s := startServer(t, key.PublicKey(), 0, 3)
	ctx := context.Background()
	if _, err := sshhost.Connect(ctx, target(s, key, "")); err == nil {
		t.Fatal("connecting without a pinned key must be refused")
	}
	if _, err := sshhost.Connect(ctx, target(s, key, authorized(signer(t)))); !errors.Is(err, sshhost.ErrHostKeyChanged) {
		t.Fatalf("wrong pin: %v", err)
	}
	c, err := sshhost.Connect(ctx, target(s, key, authorized(s.hostKey)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if err := c.Run(ctx, "true"); err != nil {
		t.Errorf("first command: %v", err)
	}
	if err := c.Run(ctx, "false"); err == nil {
		t.Error("a non-zero exit must be an error")
	}
}
