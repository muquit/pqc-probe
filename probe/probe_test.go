package probe

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"syscall"
	"testing"
	"time"
)

func startServer(t *testing.T, curves []tls.CurveID) (host, port string) {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS13, CurvePreferences: curves}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	h, p, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return h, p
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name    string
		curves  []tls.CurveID
		verdict string
		kex     string
	}{
		{"pq", []tls.CurveID{tls.X25519MLKEM768, tls.X25519}, VerdictPQ, "X25519MLKEM768"},
		{"classical only", []tls.CurveID{tls.X25519}, VerdictNoPQ, "X25519"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, p := startServer(t, tt.curves)
			r := Check(context.Background(), net.JoinHostPort(h, p), Options{Timeout: 5 * time.Second, All: true})
			if r.Verdict != tt.verdict {
				t.Fatalf("verdict = %q (%s), want %q", r.Verdict, r.Error, tt.verdict)
			}
			if r.KeyExchange != tt.kex {
				t.Errorf("key exchange = %q, want %q", r.KeyExchange, tt.kex)
			}
			if r.CertValid == nil || *r.CertValid {
				t.Errorf("self-signed cert should be reported as not valid")
			}
			if len(r.Chain) != 1 || r.Chain[0].Key == "" || !r.Chain[0].Sent || !r.Chain[0].Root {
				t.Errorf("chain = %+v, want one sent self-signed certificate", r.Chain)
			}
			if len(r.Groups) != len(AllGroups()) {
				t.Errorf("got %d group results", len(r.Groups))
			}
		})
	}
}

func TestCheckTLS12Groups(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.TLS = &tls.Config{
		MinVersion:       tls.VersionTLS12,
		MaxVersion:       tls.VersionTLS12,
		CurvePreferences: []tls.CurveID{tls.CurveP256},
	}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	result := Check(context.Background(), srv.Listener.Addr().String(), Options{All: true})
	if result.Verdict != VerdictNoPQ || result.TLSVersion != "TLS 1.2" || result.Note == "" {
		t.Fatalf("unexpected TLS 1.2 result: %+v", result)
	}
	groups := AllGroups()
	if len(result.Groups) != len(groups) {
		t.Fatalf("got %d group results, want %d", len(result.Groups), len(groups))
	}
	for i, group := range result.Groups {
		wantSupported := groups[i].ID == tls.CurveP256
		if group.Group != groups[i].Name || group.Supported != wantSupported || group.Error != "" {
			t.Errorf("group result = %+v, want %s with supported=%v and no error", group, groups[i].Name, wantSupported)
		}
	}
}

func TestIsAlert(t *testing.T) {
	remote := func(text string) error {
		return fmt.Errorf("handshake: %w", &net.OpError{Op: "remote error", Err: errors.New("tls: " + text)})
	}
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"handshake failure", remote("handshake failure"), true},
		{"insufficient security", remote("insufficient security"), true},
		{"illegal parameter", remote("illegal parameter"), true},
		{"internal error", remote("internal error"), false},
		{"unrecognized name", remote("unrecognized name"), false},
		{"decode error", remote("decode error"), false},
		{"connection reset", fmt.Errorf("handshake: %w", syscall.ECONNRESET), false},
		{"eof", fmt.Errorf("handshake: %w", io.EOF), false},
		{"dns", fmt.Errorf("connect: %w", &net.DNSError{Err: "no such host", Name: "x.invalid"}), false},
		{"timeout", fmt.Errorf("handshake: %w", context.DeadlineExceeded), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isAlert(tt.err); got != tt.want {
				t.Errorf("isAlert(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestCheckConnectError(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	r := Check(context.Background(), addr, Options{Timeout: 2 * time.Second})
	if r.Verdict != VerdictError {
		t.Errorf("verdict = %q, want error", r.Verdict)
	}
}

func TestDescribeChainRootNotSent(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	cert := srv.Certificate()

	// A root that came from the local store was not among the presented certs.
	got := describeChain([]*x509.Certificate{cert}, nil)
	if len(got) != 1 || got[0].Sent || !got[0].Root {
		t.Errorf("chain = %+v, want one root that was not sent", got)
	}
	if got[0].Subject == "" {
		t.Error("subject is empty")
	}
}

func TestSetChainP256CAs(t *testing.T) {
	tests := []struct {
		name  string
		chain []CertInfo
		want  []string
	}{
		{"leaf p256 only", []CertInfo{{Subject: "leaf", Key: KeyECDSAP256}}, nil},
		{"p256 intermediate", []CertInfo{
			{Subject: "leaf", Key: KeyECDSAP256},
			{Subject: "WE2", Key: KeyECDSAP256},
			{Subject: "GTS Root R4", Key: "ECDSA P-384"},
		}, []string{"WE2"}},
		{"rsa chain", []CertInfo{{Subject: "a", Key: "RSA 2048"}, {Subject: "b", Key: "RSA 4096"}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := &Result{}
			setChain(res, tt.chain, true)
			if res.ServerKey != tt.chain[0].Key {
				t.Errorf("server key = %q", res.ServerKey)
			}
			if !slices.Equal(res.P256CAs, tt.want) {
				t.Errorf("P256CAs = %v, want %v", res.P256CAs, tt.want)
			}
		})
	}
}

func TestSetChainUnverifiedSkipsP256(t *testing.T) {
	res := &Result{}
	setChain(res, []CertInfo{
		{Subject: "leaf", Key: "RSA 2048"},
		{Subject: "Private CA", Key: KeyECDSAP256},
	}, false)
	if len(res.P256CAs) != 0 {
		t.Errorf("P256CAs = %v, want none for an unverified chain", res.P256CAs)
	}
	if len(res.Chain) != 2 || res.ServerKey != "RSA 2048" {
		t.Errorf("chain and server key should still be recorded: %+v", res)
	}
}

func TestPresentedPath(t *testing.T) {
	mk := func(name string, parent *x509.Certificate, parentKey *ecdsa.PrivateKey) (*x509.Certificate, *ecdsa.PrivateKey) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		tmpl := &x509.Certificate{
			SerialNumber:          big.NewInt(int64(len(name))),
			Subject:               pkix.Name{CommonName: name},
			NotBefore:             time.Now().Add(-time.Hour),
			NotAfter:              time.Now().Add(time.Hour),
			IsCA:                  name != "leaf",
			BasicConstraintsValid: true,
			KeyUsage:              x509.KeyUsageCertSign,
		}
		signer, signerKey := tmpl, key
		if parent != nil {
			signer, signerKey = parent, parentKey
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, signer, &key.PublicKey, signerKey)
		if err != nil {
			t.Fatal(err)
		}
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		return cert, key
	}
	root, rootKey := mk("root", nil, nil)
	inter, interKey := mk("intermediate", root, rootKey)
	leaf, _ := mk("leaf", inter, interKey)
	other, _ := mk("unrelated code signing", root, rootKey)

	names := func(chain []*x509.Certificate) []string {
		var out []string
		for _, c := range chain {
			out = append(out, c.Subject.CommonName)
		}
		return out
	}
	tests := []struct {
		name      string
		presented []*x509.Certificate
		want      []string
	}{
		{"in order", []*x509.Certificate{leaf, inter, root}, []string{"leaf", "intermediate", "root"}},
		{"messy, repeated and unrelated", []*x509.Certificate{leaf, root, other, inter, leaf, inter, root},
			[]string{"leaf", "intermediate", "root"}},
		{"issuer not sent", []*x509.Certificate{leaf, other}, []string{"leaf"}},
		{"leaf only", []*x509.Certificate{leaf}, []string{"leaf"}},
		{"none", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := names(presentedPath(tt.presented))
			if !slices.Equal(got, tt.want) {
				t.Errorf("path = %v, want %v", got, tt.want)
			}
		})
	}
}
