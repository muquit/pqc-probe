package probe

import (
	"strings"
	"testing"
)

// Expected values come from Python's idna codec.
func TestToASCII(t *testing.T) {
	tests := []struct {
		in, want string
		wantErr  bool
	}{
		{"example.com", "example.com", false},
		{"EXAMPLE.Com", "example.com", false},
		{"münchen.de", "xn--mnchen-3ya.de", false},
		{"MÜNCHEN.DE", "xn--mnchen-3ya.de", false},
		{"bücher.example", "xn--bcher-kva.example", false},
		{"bücher-ü.example", "xn--bcher--3yaf.example", false},
		{"日本語.jp", "xn--wgv71a119e.jp", false},
		{"españa.es", "xn--espaa-rta.es", false},
		{"правда.ru", "xn--80aafi6cg.ru", false},
		{"пример.испытание", "xn--e1afmkfd.xn--80akhbyknj4f", false},
		{"中文.com", "xn--fiq228c.com", false},
		{"测试.cn", "xn--0zwm56d.cn", false},
		{"ドメイン.テスト", "xn--eckwd4c7c.xn--zckzah", false},
		{"δοκιμή.gr", "xn--jxalpdlp.gr", false},
		{"موقع.example", "xn--4gbrim.example", false},
		{"☃.net", "xn--n3h.net", false},
		{"ñ.es", "xn--ida.es", false},
		{"www.münchen.de", "www.xn--mnchen-3ya.de", false},
		// ideographic full stop separates labels
		{"日本語。jp", "xn--wgv71a119e.jp", false},
		// already-encoded names pass through unchanged
		{"xn--mnchen-3ya.de", "xn--mnchen-3ya.de", false},
		// errors
		{"a..b", "", true},
		{".com", "", true},
		{strings.Repeat("a", 64) + ".com", "", true},
		{strings.Repeat("ü", 60) + ".com", "", true},
		{strings.Repeat("abcdefgh.", 30) + "com", "", true},
		{"a\xffb.com", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ToASCII(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
