// Package probe checks whether a TLS endpoint negotiates post-quantum
// (hybrid ML-KEM) key exchange.
package probe

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"time"
)

// DialFunc dials a network address. The web package supplies one that
// enforces the SSRF guard. The CLI uses the default.
type DialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

// Options controls a probe.
type Options struct {
	Timeout time.Duration // dial plus handshake limit per handshake
	SNI     string        // override the server name; default is the host
	All     bool          // per-group enumeration
	Dial    DialFunc      // optional custom dialer
}

type handshakeResult struct {
	state tls.ConnectionState
	took  time.Duration
}

// Check probes one target string (host, host:port, or URL).
func Check(ctx context.Context, target string, opts Options) *Result {
	res := &Result{Verdict: VerdictError, CheckedAt: time.Now().UTC()}
	host, port, err := Normalize(target)
	if err != nil {
		res.Domain = target
		res.Error = err.Error()
		return res
	}
	res.Domain, res.Port = host, port

	if opts.Timeout <= 0 {
		opts.Timeout = 10 * time.Second
	}
	sni := host
	if opts.SNI != "" {
		sni, err = ToASCII(opts.SNI)
		if err != nil {
			res.Error = fmt.Sprintf("invalid SNI %q: %v", opts.SNI, err)
			return res
		}
	}

	// Check which group a client negotiates with the default settings.
	defaultHandshake, err := handshake(ctx, opts, host, port, sni, nil, tls.VersionTLS12)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	fillDefault(res, defaultHandshake)
	verifyChain(res, defaultHandshake.state, sni)

	if defaultHandshake.state.Version < tls.VersionTLS13 {
		res.Verdict = VerdictNoPQ
		res.Note = "server negotiated " + res.TLSVersion + "; PQ key exchange needs TLS 1.3"
	} else {
		// Offer only PQ groups to determine whether the server supports PQ.
		_, err = handshake(ctx, opts, host, port, sni, curveIDs(PQGroups), tls.VersionTLS13)
		switch {
		case err == nil:
			res.Verdict, res.PQ = VerdictPQ, true
		case isAlert(err):
			res.Verdict = VerdictNoPQ
		default:
			res.Error = err.Error()
			return res
		}
	}

	if opts.All {
		res.Groups = probeGroups(ctx, opts, host, port, sni, defaultHandshake.state.Version)
	}
	return res
}

func fillDefault(res *Result, h *handshakeResult) {
	res.KeyExchange = GroupName(h.state.CurveID)
	res.TLSVersion = tls.VersionName(h.state.Version)
	res.CipherSuite = tls.CipherSuiteName(h.state.CipherSuite)
	res.TookMS = h.took.Milliseconds()
}

func probeGroups(ctx context.Context, opts Options, host, port, sni string, defaultVersion uint16) []GroupResult {
	var out []GroupResult
	for _, group := range AllGroups() {
		minVersion := uint16(tls.VersionTLS12)
		if group.PQ {
			minVersion = tls.VersionTLS13
		}
		groupResult := GroupResult{Group: group.Name, PQ: group.PQ}
		result, err := handshake(ctx, opts, host, port, sni, []tls.CurveID{group.ID}, minVersion)
		switch {
		case err == nil:
			groupResult.Supported = result.state.CurveID == group.ID
		case isAlert(err):
		case group.PQ && defaultVersion < tls.VersionTLS13 && isProtocolVersionAlert(err):
			// A TLS 1.2 server can reject the TLS 1.3 version of a PQ probe.
		default:
			groupResult.Error = err.Error()
		}
		out = append(out, groupResult)
	}
	return out
}

func isProtocolVersionAlert(err error) bool {
	var opErr *net.OpError
	return errors.As(err, &opErr) && opErr.Op == "remote error" &&
		opErr.Err.Error() == "tls: protocol version not supported"
}

// handshake performs one TLS handshake with verification off. The chain is
// verified separately so a bad certificate never hides the PQ result.
func handshake(ctx context.Context, opts Options, host, port, sni string, curves []tls.CurveID, minVer uint16) (*handshakeResult, error) {
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	dial := opts.Dial
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	conn, err := dial(ctx, "tcp", JoinHostPort(host, port))
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	defer conn.Close()

	cfg := &tls.Config{
		ServerName:         sni,
		MinVersion:         minVer,
		CurvePreferences:   curves,
		InsecureSkipVerify: true, // chain is verified separately in verifyChain
	}
	tlsConn := tls.Client(conn, cfg)
	start := time.Now()
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		return nil, fmt.Errorf("handshake: %w", err)
	}
	return &handshakeResult{state: tlsConn.ConnectionState(), took: time.Since(start)}, nil
}

func verifyChain(res *Result, st tls.ConnectionState, sni string) {
	valid := false
	res.CertValid = &valid
	if len(st.PeerCertificates) == 0 {
		res.CertError = "no peer certificates"
		return
	}
	intermediates := x509.NewCertPool()
	for _, cert := range st.PeerCertificates[1:] {
		intermediates.AddCert(cert)
	}
	chains, err := st.PeerCertificates[0].Verify(x509.VerifyOptions{
		DNSName:       sni,
		Intermediates: intermediates,
	})
	if err != nil {
		res.CertError = err.Error()
		setChain(res, describeChain(presentedPath(st.PeerCertificates), st.PeerCertificates), false)
		return
	}
	valid = true
	setChain(res, describeChain(chains[0], st.PeerCertificates), true)
}

// KeyECDSAP256 is the CertInfo.Key value for an ECDSA P-256 key.
const KeyECDSAP256 = "ECDSA P-256"

// setChain records the chain, the server (leaf) key, and the names of any CA
// certificates that use ECDSA P-256. The leaf is not a CA, so it is skipped.
// Chrome's rule covers roots, intermediates and cross-certificates, but only
// on chains that lead to a trusted root, so an unverified chain is not
// checked.
func setChain(res *Result, chain []CertInfo, verified bool) {
	res.Chain = chain
	if len(chain) == 0 {
		return
	}
	res.ServerKey = chain[0].Key
	if !verified {
		return
	}
	for _, c := range chain[1:] {
		if c.Key == KeyECDSAP256 {
			res.P256CAs = append(res.P256CAs, c.Subject)
		}
	}
}

// presentedPath returns the path from the leaf up through the certificates
// the server sent, following issuer signatures, for a chain that did not
// verify. Servers often send extras, repeats or unrelated CAs, which are
// left out so the chain reads as one path. It stops at a self-signed
// certificate or when no sent certificate signed the current one.
func presentedPath(presented []*x509.Certificate) []*x509.Certificate {
	if len(presented) == 0 {
		return nil
	}
	path := []*x509.Certificate{presented[0]}
	for {
		cur := path[len(path)-1]
		if bytes.Equal(cur.RawSubject, cur.RawIssuer) {
			return path
		}
		next := slices.IndexFunc(presented, func(c *x509.Certificate) bool {
			return !slices.ContainsFunc(path, c.Equal) && cur.CheckSignatureFrom(c) == nil
		})
		if next < 0 {
			return path
		}
		path = append(path, presented[next])
	}
}

// describeChain summarizes chain. A certificate counts as sent when the
// server presented it, so a trust anchor taken from the local root store is
// reported with Sent false.
func describeChain(chain, presented []*x509.Certificate) []CertInfo {
	out := make([]CertInfo, 0, len(chain))
	for _, cert := range chain {
		out = append(out, CertInfo{
			Subject: certName(cert),
			Key:     keyDescription(cert),
			Sent:    slices.ContainsFunc(presented, cert.Equal),
			Root:    bytes.Equal(cert.RawSubject, cert.RawIssuer),
		})
	}
	return out
}

func certName(cert *x509.Certificate) string {
	switch {
	case cert.Subject.CommonName != "":
		return cert.Subject.CommonName
	case len(cert.Subject.Organization) > 0:
		return cert.Subject.Organization[0]
	default:
		return cert.Subject.String()
	}
}

func keyDescription(cert *x509.Certificate) string {
	switch pub := cert.PublicKey.(type) {
	case *rsa.PublicKey:
		return fmt.Sprintf("RSA %d", pub.N.BitLen())
	case *ecdsa.PublicKey:
		return "ECDSA " + pub.Curve.Params().Name
	case ed25519.PublicKey:
		return "Ed25519"
	default:
		return cert.PublicKeyAlgorithm.String()
	}
}

// refusalAlerts are the alerts a server sends when it has no group in common
// with the client. Any other alert (internal_error, unrecognized_name,
// decode_error and so on) says nothing about PQ support, so it is reported as
// an error. The names are the ones crypto/tls prints for a remote alert.
var refusalAlerts = []string{
	"remote error: tls: handshake failure",
	"remote error: tls: insufficient security",
	"remote error: tls: illegal parameter",
}

// isAlert reports whether err is the server refusing what we offered, as
// opposed to a network error, DNS failure, timeout, or an unrelated alert.
func isAlert(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return false
	}
	msg := err.Error()
	for _, alert := range refusalAlerts {
		if strings.Contains(msg, alert) {
			return true
		}
	}
	return false
}
