package web

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
)

func TestIsBlockedIP(t *testing.T) {
	tests := []struct {
		ip      string
		blocked bool
	}{
		// loopback
		{"127.0.0.1", true},
		{"127.255.255.254", true},
		{"::1", true},
		// RFC1918
		{"10.0.0.1", true},
		{"172.16.0.1", true},
		{"172.31.255.255", true},
		{"192.168.1.1", true},
		// ULA
		{"fc00::1", true},
		{"fd12:3456::1", true},
		// link-local
		{"169.254.1.1", true},
		{"fe80::1", true},
		{"fe80::1%eth0", true},
		// CGNAT
		{"100.64.0.1", true},
		{"100.127.255.254", true},
		// multicast
		{"224.0.0.1", true},
		{"239.255.255.250", true},
		{"ff02::1", true},
		// unspecified and "this network"
		{"0.0.0.0", true},
		{"0.1.2.3", true},
		{"::", true},
		// cloud metadata
		{"169.254.169.254", true},
		{"100.100.100.200", true},
		{"192.0.0.192", true},
		{"fd00:ec2::254", true},
		// other reserved
		{"198.18.0.1", true},
		{"240.0.0.1", true},
		{"255.255.255.255", true},
		{"64:ff9b::7f00:1", true},
		{"2002:7f00:1::1", true},
		// IPv4 mapped into IPv6 must be judged as IPv4
		{"::ffff:127.0.0.1", true},
		{"::ffff:10.0.0.1", true},
		{"::ffff:8.8.8.8", false},
		// public
		{"8.8.8.8", false},
		{"1.1.1.1", false},
		{"172.15.255.255", false},
		{"172.32.0.1", false},
		{"100.63.255.255", false},
		{"100.128.0.1", false},
		{"93.184.216.34", false},
		{"2606:4700:4700::1111", false},
		{"2001:4860:4860::8888", false},
	}
	for _, tt := range tests {
		t.Run(tt.ip, func(t *testing.T) {
			ip, err := netip.ParseAddr(tt.ip)
			if err != nil {
				t.Fatal(err)
			}
			if got := IsBlockedIP(ip); got != tt.blocked {
				t.Errorf("IsBlockedIP(%s) = %v, want %v", tt.ip, got, tt.blocked)
			}
		})
	}
}

func TestIsBlockedIPInvalid(t *testing.T) {
	if !IsBlockedIP(netip.Addr{}) {
		t.Error("the zero Addr must be blocked")
	}
}

func TestParsePorts(t *testing.T) {
	tests := []struct {
		in      string
		want    []string
		wantErr bool
	}{
		{"443,8443", []string{"443", "8443"}, false},
		{" 443 , 8443 ,", []string{"443", "8443"}, false},
		{"0443", []string{"443"}, false},
		{"*", []string{"*"}, false},
		{"443,*", nil, true},
		{"", nil, true},
		{"abc", nil, true},
		{"0", nil, true},
		{"70000", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParsePorts(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for _, p := range tt.want {
				if !got[p] {
					t.Errorf("missing port %s in %v", p, got)
				}
			}
		})
	}
}

type fakeResolver map[string][]netip.Addr

func (f fakeResolver) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	ips, ok := f[host]
	if !ok {
		return nil, errors.New("no such host")
	}
	return ips, nil
}

func newTestGuard(r resolver, dialed *[]string) *Guard {
	return &Guard{
		AllowedPorts: map[string]bool{"443": true},
		resolver:     r,
		dial: func(_ context.Context, _, addr string) (net.Conn, error) {
			*dialed = append(*dialed, addr)
			return nil, errors.New("test dial")
		},
	}
}

func TestGuardDial(t *testing.T) {
	r := fakeResolver{
		"public.example":   {netip.MustParseAddr("93.184.216.34")},
		"internal.example": {netip.MustParseAddr("10.1.2.3")},
		"mixed.example":    {netip.MustParseAddr("93.184.216.34"), netip.MustParseAddr("127.0.0.1")},
		"metadata.example": {netip.MustParseAddr("169.254.169.254")},
		"v6.example":       {netip.MustParseAddr("2606:4700:4700::1111")},
	}
	tests := []struct {
		name      string
		addr      string
		wantErr   error
		wantDials []string
	}{
		{"public name", "public.example:443", nil, []string{"93.184.216.34:443"}},
		{"public ipv6", "v6.example:443", nil, []string{"[2606:4700:4700::1111]:443"}},
		{"public literal", "93.184.216.34:443", nil, []string{"93.184.216.34:443"}},
		{"internal name", "internal.example:443", ErrBlocked, nil},
		{"any blocked address blocks the name", "mixed.example:443", ErrBlocked, nil},
		{"metadata name", "metadata.example:443", ErrBlocked, nil},
		{"loopback literal", "127.0.0.1:443", ErrBlocked, nil},
		{"ipv6 loopback literal", "[::1]:443", ErrBlocked, nil},
		{"mapped loopback literal", "[::ffff:127.0.0.1]:443", ErrBlocked, nil},
		{"port not allowed", "public.example:22", ErrPortNotAllowed, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var dialed []string
			g := newTestGuard(r, &dialed)
			_, err := g.DialContext(context.Background(), "tcp", tt.addr)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
			} else if err == nil || errors.Is(err, ErrBlocked) || errors.Is(err, ErrPortNotAllowed) {
				// the fake dialer always fails, but not with a guard error
				t.Fatalf("err = %v, want the dial error", err)
			}
			if len(dialed) != len(tt.wantDials) {
				t.Fatalf("dialed %v, want %v", dialed, tt.wantDials)
			}
			for i := range dialed {
				if dialed[i] != tt.wantDials[i] {
					t.Errorf("dialed %v, want %v", dialed, tt.wantDials)
				}
			}
		})
	}
}

// The guard must dial the IP it checked, never the name, so a second DNS
// answer cannot redirect the connection.
func TestGuardDialsCheckedIP(t *testing.T) {
	calls := 0
	r := resolverFunc(func(host string) []netip.Addr {
		calls++
		if calls == 1 {
			return []netip.Addr{netip.MustParseAddr("93.184.216.34")}
		}
		return []netip.Addr{netip.MustParseAddr("127.0.0.1")} // the rebind
	})
	var dialed []string
	g := newTestGuard(r, &dialed)
	_, _ = g.DialContext(context.Background(), "tcp", "rebind.example:443")
	if len(dialed) != 1 || dialed[0] != "93.184.216.34:443" {
		t.Fatalf("dialed %v, want the checked IP only", dialed)
	}
	if calls != 1 {
		t.Errorf("resolved %d times, want 1", calls)
	}
}

type resolverFunc func(host string) []netip.Addr

func (f resolverFunc) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	return f(host), nil
}

func TestIsBlockedUnlessInternal(t *testing.T) {
	tests := []struct {
		ip   string
		want bool
	}{
		{"192.168.200.129", false},
		{"10.0.0.1", false},
		{"127.0.0.1", false},
		{"::1", false},
		{"fd12::1", false},
		{"93.184.216.34", false},
		{"169.254.169.254", true},
		{"fd00:ec2::254", true},
		{"224.0.0.1", true},
		{"0.0.0.0", true},
	}
	for _, tt := range tests {
		t.Run(tt.ip, func(t *testing.T) {
			if got := IsBlockedUnlessInternal(netip.MustParseAddr(tt.ip)); got != tt.want {
				t.Errorf("IsBlockedUnlessInternal(%s) = %v, want %v", tt.ip, got, tt.want)
			}
		})
	}
}
