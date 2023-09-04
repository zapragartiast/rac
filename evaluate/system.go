package evaluate

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"time"

	"radiant/rac/backend/sshhost"
)

// System is the real Prober: SSH for the host, this machine's network for
// what users would see.
type System struct {
	Conn *sshhost.Conn
}

// remoteTimeout bounds one command, so a host that stopped answering fails the
// check instead of hanging the evaluation.
const remoteTimeout = 30 * time.Second

// Remote implements Prober.
func (s System) Remote(ctx context.Context, cmd string) error {
	ctx, cancel := context.WithTimeout(ctx, remoteTimeout)
	defer cancel()
	return s.Conn.Run(ctx, cmd)
}

// LookupHost implements Prober.
func (System) LookupHost(ctx context.Context, host string) ([]string, error) {
	return net.DefaultResolver.LookupHost(ctx, host)
}

// TLSExpiry implements Prober.
func (System) TLSExpiry(ctx context.Context, host string) (time.Time, error) {
	d := tls.Dialer{Config: &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, "443"))
	if err != nil {
		return time.Time{}, err
	}
	defer func() { _ = conn.Close() }()
	tc, ok := conn.(*tls.Conn)
	if !ok {
		return time.Time{}, errors.New("not a TLS connection")
	}
	certs := tc.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return time.Time{}, errors.New("no certificate presented")
	}
	return certs[0].NotAfter, nil
}

// HTTPStatus implements Prober.
func (System) HTTPStatus(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}
