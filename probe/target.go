package probe

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"unicode"
)

// DefaultPort is used when a target has no explicit port.
const DefaultPort = "443"

// Normalize turns host, host:port, or a URL into a host and port.
// The scheme and path are stripped and the port defaults to 443.
// IPv6 literals such as [::1]:443 are accepted.
func Normalize(raw string) (string, string, error) {
	target := strings.TrimSpace(raw)
	if target == "" {
		return "", "", fmt.Errorf("empty target")
	}
	if i := strings.Index(target, "://"); i >= 0 {
		target = target[i+3:]
	}
	if i := strings.IndexAny(target, "/?#"); i >= 0 {
		target = target[:i]
	}
	if i := strings.LastIndex(target, "@"); i >= 0 {
		target = target[i+1:]
	}
	if target == "" {
		return "", "", fmt.Errorf("no host in target %q", raw)
	}

	host, port, err := splitHostPort(target)
	if err != nil {
		return "", "", fmt.Errorf("invalid target %q: %w", raw, err)
	}
	if host == "" {
		return "", "", fmt.Errorf("no host in target %q", raw)
	}
	if port == "" {
		port = DefaultPort
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return "", "", fmt.Errorf("invalid port %q in target %q", port, raw)
	}
	host, err = ToASCII(strings.TrimSuffix(host, "."))
	if err != nil {
		return "", "", fmt.Errorf("invalid host in target %q: %w", raw, err)
	}
	return host, strconv.Itoa(portNumber), nil
}

func splitHostPort(s string) (string, string, error) {
	if strings.HasPrefix(s, "[") {
		if strings.HasSuffix(s, "]") { // [::1]
			return s[1 : len(s)-1], "", nil
		}
		return net.SplitHostPort(s) // [::1]:443
	}
	switch strings.Count(s, ":") {
	case 0:
		return s, "", nil
	case 1:
		return net.SplitHostPort(s)
	default: // bare IPv6 literal
		if net.ParseIP(s) == nil {
			return "", "", fmt.Errorf("bad IPv6 literal")
		}
		return s, "", nil
	}
}

// SplitTargets splits s on commas and whitespace, so "a.com, b.com c.com"
// gives three targets. Empty fields are dropped.
func SplitTargets(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
}

// JoinHostPort is net.JoinHostPort, kept here so callers use one place.
func JoinHostPort(host, port string) string {
	return net.JoinHostPort(host, port)
}
