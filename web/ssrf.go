package web

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// ErrBlocked is returned when a target resolves to an address the server
// refuses to connect to. It deliberately does not say which address.
var ErrBlocked = errors.New("target resolves to a private, loopback, link-local or otherwise reserved address, which this server does not probe (the operator can allow internal hosts with -allow-private)")

// ErrPortNotAllowed is returned for ports outside the allow list.
var ErrPortNotAllowed = errors.New("port is not allowed")

// blockedPrefixes are ranges that netip's helper methods do not cover.
// Loopback, RFC1918, ULA, link-local, multicast and unspecified are handled
// by the helpers in IsBlockedIP.
var blockedPrefixes = mustPrefixes(
	"0.0.0.0/8",          // "this network"
	"100.64.0.0/10",      // CGNAT
	"192.0.0.0/24",       // IETF protocol assignments
	"198.18.0.0/15",      // benchmarking
	"240.0.0.0/4",        // reserved, includes broadcast
	"::/96",              // deprecated IPv4-compatible
	"64:ff9b::/96",       // NAT64, can embed an internal IPv4
	"100::/64",           // discard-only
	"2002::/16",          // 6to4, can embed an internal IPv4
	"fec0::/10",          // deprecated site-local
	"169.254.169.254/32", // cloud metadata (also link-local)
	"192.0.0.192/32",     // Oracle cloud metadata
	"fd00:ec2::254/128",  // AWS IPv6 metadata (also ULA)
)

func mustPrefixes(ss ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(ss))
	for i, s := range ss {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

// IsBlockedIP reports whether the server must not connect to ip.
func IsBlockedIP(ip netip.Addr) bool {
	ip = ip.Unmap().WithZone("")
	if !ip.IsValid() ||
		ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified() {
		return true
	}
	for _, p := range blockedPrefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// IsBlockedUnlessInternal is the filter used with -allow-private. It lets
// loopback, private, ULA, link-local and CGNAT addresses through so a LAN
// instance can check internal hosts, but still refuses cloud metadata,
// multicast, unspecified and other non-routable ranges.
func IsBlockedUnlessInternal(ip netip.Addr) bool {
	ip = ip.Unmap().WithZone("")
	if !ip.IsValid() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	for _, p := range metadataPrefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

var metadataPrefixes = mustPrefixes(
	"169.254.169.254/32",
	"192.0.0.192/32",
	"fd00:ec2::254/128",
)

// AnyPort is the -allow-ports value that permits every port. It turns the
// server into a port scanner for anything it can reach, so main only accepts
// it together with -allow-private.
const AnyPort = "*"

// PortAllowed reports whether port is in the allow list, or the list is "*".
func PortAllowed(allowed map[string]bool, port string) bool {
	return allowed[AnyPort] || allowed[port]
}

// ParsePorts parses a comma separated port list such as "443,8443", or the
// single value "*" for every port.
func ParsePorts(list string) (map[string]bool, error) {
	ports := make(map[string]bool)
	for field := range strings.SplitSeq(list, ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		if field == AnyPort {
			ports[AnyPort] = true
			continue
		}
		port, err := strconv.Atoi(field)
		if err != nil || port < 1 || port > 65535 {
			return nil, fmt.Errorf("invalid port %q", field)
		}
		ports[strconv.Itoa(port)] = true
	}
	if len(ports) == 0 {
		return nil, errors.New("no ports given")
	}
	if ports[AnyPort] && len(ports) > 1 {
		return nil, fmt.Errorf("%q cannot be combined with other ports", AnyPort)
	}
	return ports, nil
}

type resolver interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

// Guard is the SSRF-safe dialer. It resolves the name itself, rejects the
// target if any address is blocked, and then dials the exact IP it checked,
// so a DNS rebind between check and connect cannot swap in another address.
type Guard struct {
	AllowedPorts map[string]bool

	// AllowPrivate permits internal addresses. See IsBlockedUnlessInternal.
	AllowPrivate bool

	resolver resolver
	dial     func(ctx context.Context, network, addr string) (net.Conn, error)
}

// NewGuard returns a Guard that uses the system resolver.
func NewGuard(allowedPorts map[string]bool) *Guard {
	return &Guard{
		AllowedPorts: allowedPorts,
		resolver:     net.DefaultResolver,
		dial:         (&net.Dialer{}).DialContext,
	}
}

// DialContext matches probe.DialFunc.
func (g *Guard) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("split address: %w", err)
	}
	if !PortAllowed(g.AllowedPorts, port) {
		return nil, ErrPortNotAllowed
	}
	ips, err := g.resolve(ctx, host)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for _, ip := range ips {
		conn, err := g.dial(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("dial: %w", lastErr)
}

// resolve returns the addresses for host after checking every one of them.
func (g *Guard) resolve(ctx context.Context, host string) ([]netip.Addr, error) {
	var ips []netip.Addr
	if ip, err := netip.ParseAddr(host); err == nil {
		ips = []netip.Addr{ip}
	} else {
		ips, err = g.resolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, fmt.Errorf("resolve %s: %w", host, err)
		}
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("resolve %s: no addresses", host)
	}
	blocked := IsBlockedIP
	if g.AllowPrivate {
		blocked = IsBlockedUnlessInternal
	}
	if slices.ContainsFunc(ips, blocked) {
		return nil, ErrBlocked
	}
	return ips, nil
}
