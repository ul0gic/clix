package oauth

import "testing"

func TestPercentEncode(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"unreserved alpha", "abcABC", "abcABC"},
		{"unreserved digits", "0123456789", "0123456789"},
		{"unreserved marks", "-._~", "-._~"},
		{"space", "a b", "a%20b"},
		{"plus", "a+b", "a%2Bb"},
		{"ampersand", "a&b", "a%26b"},
		{"equals", "a=b", "a%3Db"},
		{"slash", "a/b", "a%2Fb"},
		{"reserved set", "!*'()", "%21%2A%27%28%29"},
		{"percent", "100%", "100%25"},
		{"utf8 multibyte", "é", "%C3%A9"},
		{"empty", "", ""},
		{
			"twitter status", "Hello Ladies + Gentlemen, a signed OAuth request!",
			"Hello%20Ladies%20%2B%20Gentlemen%2C%20a%20signed%20OAuth%20request%21",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := percentEncode(tt.in); got != tt.want {
				t.Errorf("percentEncode(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestIsUnreserved(t *testing.T) {
	reserved := []byte{' ', '+', '&', '=', '/', '%', '!', ':', '@', '\n', 0x00, 0xFF}
	for _, c := range reserved {
		if isUnreserved(c) {
			t.Errorf("isUnreserved(%q) = true, want false", c)
		}
	}
	for c := byte('A'); c <= 'Z'; c++ {
		if !isUnreserved(c) {
			t.Errorf("isUnreserved(%q) = false, want true", c)
		}
	}
}
