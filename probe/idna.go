package probe

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// This file converts internationalized domain names to the ASCII form that
// DNS, SNI and certificates use (xn--...), with the standard library only.
//
// It lowercases each label and encodes non-ASCII labels with Punycode
// (RFC 3492). It does not do Unicode normalization: names are expected in
// the precomposed form that keyboards and browsers produce. A name typed in
// decomposed form will not match its precomposed twin.

const (
	maxLabelLen  = 63
	maxDomainLen = 253

	acePrefix = "xn--"

	// Punycode parameters from RFC 3492, section 5.
	pcBase        = 36
	pcTMin        = 1
	pcTMax        = 26
	pcSkew        = 38
	pcDamp        = 700
	pcInitialBias = 72
	pcInitialN    = 128
)

// ToASCII converts a domain name to its ASCII form. ASCII names are only
// lowercased. Each non-ASCII label becomes "xn--" plus its Punycode.
func ToASCII(name string) (string, error) {
	// Check before strings.Map, which would turn bad bytes into U+FFFD.
	if !utf8.ValidString(name) {
		return "", errors.New("name is not valid UTF-8")
	}
	// UTS 46 treats these as label separators.
	name = strings.Map(func(r rune) rune {
		switch r {
		case '。', '．', '｡':
			return '.'
		}
		return r
	}, name)

	labels := strings.Split(name, ".")
	for i, label := range labels {
		if label == "" {
			return "", errors.New("empty label")
		}
		asciiLabel, err := labelToASCII(label)
		if err != nil {
			return "", err
		}
		if len(asciiLabel) > maxLabelLen {
			return "", fmt.Errorf("label %q is longer than %d bytes", asciiLabel, maxLabelLen)
		}
		labels[i] = asciiLabel
	}
	out := strings.Join(labels, ".")
	if len(out) > maxDomainLen {
		return "", fmt.Errorf("name is longer than %d bytes", maxDomainLen)
	}
	return out, nil
}

func labelToASCII(label string) (string, error) {
	label = strings.ToLower(label)
	if isASCII(label) {
		return label, nil
	}
	for _, r := range label {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return "", errors.New("name contains a space or control character")
		}
	}
	enc, err := punyEncode(label)
	if err != nil {
		return "", err
	}
	return acePrefix + enc, nil
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// punyEncode is the encoder from RFC 3492, section 6.3.
func punyEncode(s string) (string, error) {
	runes := []rune(s)
	if len(runes) > maxDomainLen {
		return "", errors.New("label is too long")
	}

	var out []byte
	for _, r := range runes {
		if r < pcInitialN {
			out = append(out, byte(r))
		}
	}
	basic := len(out)
	handled := basic
	if basic > 0 {
		out = append(out, '-')
	}

	n, delta, bias := pcInitialN, 0, pcInitialBias
	for handled < len(runes) {
		// The next code point to insert is the smallest one not yet handled.
		next := int(^uint32(0) >> 1)
		for _, r := range runes {
			if int(r) >= n && int(r) < next {
				next = int(r)
			}
		}
		delta += (next - n) * (handled + 1)
		n = next

		for _, r := range runes {
			if int(r) < n {
				delta++
			}
			if int(r) != n {
				continue
			}
			q := delta
			for k := pcBase; ; k += pcBase {
				t := min(max(k-bias, pcTMin), pcTMax)
				if q < t {
					break
				}
				out = append(out, punyDigit(t+(q-t)%(pcBase-t)))
				q = (q - t) / (pcBase - t)
			}
			out = append(out, punyDigit(q))
			bias = punyAdapt(delta, handled+1, handled == basic)
			delta = 0
			handled++
		}
		delta++
		n++
	}
	return string(out), nil
}

func punyDigit(d int) byte {
	if d < 26 {
		return byte('a' + d)
	}
	return byte('0' + d - 26)
}

func punyAdapt(delta, numPoints int, first bool) int {
	if first {
		delta /= pcDamp
	} else {
		delta /= 2
	}
	delta += delta / numPoints
	k := 0
	for delta > ((pcBase-pcTMin)*pcTMax)/2 {
		delta /= pcBase - pcTMin
		k += pcBase
	}
	return k + (pcBase-pcTMin+1)*delta/(delta+pcSkew)
}
