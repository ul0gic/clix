package oauth

import (
	"net/url"
	"testing"
)

func TestParamStringSortsByEncodedKeyThenValue(t *testing.T) {
	params := []param{
		{"b", "2"},
		{"a", "1"},
		{"a", "0"},
		{"c", "x y"},
	}
	want := "a=0&a=1&b=2&c=x%20y"
	if got := paramString(params); got != want {
		t.Errorf("paramString = %q, want %q", got, want)
	}
}

func TestSigningKey(t *testing.T) {
	got := signingKey("con sumer", "to&ken")
	want := "con%20sumer&to%26ken"
	if got != want {
		t.Errorf("signingKey = %q, want %q", got, want)
	}
	if got := signingKey("secret", ""); got != "secret&" {
		t.Errorf("signingKey with empty token secret = %q, want %q", got, "secret&")
	}
}

func TestBaseString(t *testing.T) {
	got := baseString("post", "https://api.example.com/x", "a=1&b=2")
	want := "POST&https%3A%2F%2Fapi.example.com%2Fx&a%3D1%26b%3D2"
	if got != want {
		t.Errorf("baseString = %q, want %q", got, want)
	}
}

func TestBaseURI(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			"strips query", "https://api.twitter.com/1.1/statuses/update.json?include_entities=true",
			"https://api.twitter.com/1.1/statuses/update.json",
		},
		{
			"lowercases scheme and host", "HTTPS://API.Example.COM/Path",
			"https://api.example.com/Path",
		},
		{"drops default https port", "https://api.example.com:443/x", "https://api.example.com/x"},
		{"keeps non-default port", "https://api.example.com:8443/x", "https://api.example.com:8443/x"},
		{"drops default http port", "http://api.example.com:80/x", "http://api.example.com/x"},
		{"strips fragment", "https://api.example.com/x#frag", "https://api.example.com/x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := url.Parse(tt.raw)
			if err != nil {
				t.Fatalf("url.Parse(%q): %v", tt.raw, err)
			}
			if got := baseURI(u); got != tt.want {
				t.Errorf("baseURI(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}
