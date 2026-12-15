package probe

import "testing"

func TestSplitTargets(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"a.com", []string{"a.com"}},
		{"a.com b.com", []string{"a.com", "b.com"}},
		{"a.com,b.com", []string{"a.com", "b.com"}},
		{"a.com, b.com ,, c.com\td.com\ne.com", []string{"a.com", "b.com", "c.com", "d.com", "e.com"}},
		{"https://a.com/x, [::1]:443", []string{"https://a.com/x", "[::1]:443"}},
		{"  ,  ", nil},
		{"", nil},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got := SplitTargets(tt.in)
			if len(got) != len(tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("got %q, want %q", got, tt.want)
				}
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		in, host, port string
		wantErr        bool
	}{
		{"example.com", "example.com", "443", false},
		{"example.com:0443", "example.com", "443", false},
		{"https://[::1]:08443/path", "::1", "8443", false},
		{"example.com:8443", "example.com", "8443", false},
		{"https://example.com/path?q=1", "example.com", "443", false},
		{"https://Example.com:8443/x", "example.com", "8443", false},
		{"  example.com.  ", "example.com", "443", false},
		{"[::1]:443", "::1", "443", false},
		{"[::1]", "::1", "443", false},
		{"::1", "::1", "443", false},
		{"https://[2001:db8::1]:8443/", "2001:db8::1", "8443", false},
		{"https://user@example.com/", "example.com", "443", false},
		{"münchen.de", "xn--mnchen-3ya.de", "443", false},
		{"https://BÜCHER.example:8443/x", "xn--bcher-kva.example", "8443", false},
		{"日本語.jp", "xn--wgv71a119e.jp", "443", false},
		{"example..com", "", "", true},
		{"", "", "", true},
		{"https:///path", "", "", true},
		{"example.com:0", "", "", true},
		{"example.com:99999", "", "", true},
		{"example.com:abc", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			h, p, err := Normalize(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if h != tt.host || p != tt.port {
				t.Errorf("got %q %q, want %q %q", h, p, tt.host, tt.port)
			}
		})
	}
}
