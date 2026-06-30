package oauth

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestSignCryptoCoreRFC5849Vectors(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		uri            string
		consumerSecret string
		tokenSecret    string
		params         []param
		want           string
	}{
		{
			name:           "temporary credentials request",
			method:         "POST",
			uri:            "https://photos.example.net/initiate",
			consumerSecret: "kd94hf93k423kf44",
			tokenSecret:    "",
			params: []param{
				{"oauth_callback", "http://printer.example.com/ready"},
				{"oauth_consumer_key", "dpf43f3p2l4k3l03"},
				{"oauth_nonce", "wIjqoS"},
				{"oauth_signature_method", "HMAC-SHA1"},
				{"oauth_timestamp", "137131200"},
			},
			want: "74KNZJeDHnMBp0EMJ9ZHt/XKycU=",
		},
		{
			name:           "token credentials request",
			method:         "POST",
			uri:            "https://photos.example.net/token",
			consumerSecret: "kd94hf93k423kf44",
			tokenSecret:    "hdhd0244k9j7ao03",
			params: []param{
				{"oauth_consumer_key", "dpf43f3p2l4k3l03"},
				{"oauth_token", "hh5s93j4hdidpola"},
				{"oauth_nonce", "walatlh"},
				{"oauth_signature_method", "HMAC-SHA1"},
				{"oauth_timestamp", "137131201"},
				{"oauth_verifier", "hfdp7dh39dks9884"},
			},
			want: "gKgrFCywp7rO0OXSjdot/IHF7IU=",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &signer{consumerSecret: tt.consumerSecret, tokenSecret: tt.tokenSecret}
			if got := s.sign(tt.method, tt.uri, tt.params); got != tt.want {
				t.Errorf("sign() = %q, want %q", got, tt.want)
			}
		})
	}
}

const twitterBaseString = "POST&https%3A%2F%2Fapi.twitter.com%2F1.1%2Fstatuses%2Fupdate.json&" +
	"include_entities%3Dtrue%26oauth_consumer_key%3Dxvz1evFS4wEEPTGEFPHBog%26" +
	"oauth_nonce%3DkYjzVBB8Y0ZFabxSWbWovY3uYSQ2pTgmZeNu2VS4cg%26" +
	"oauth_signature_method%3DHMAC-SHA1%26oauth_timestamp%3D1318622958%26" +
	"oauth_token%3D370773112-GmHxMAgYyLbNEtIKZeRNFsMKPR9EyMZeS9weJAEb%26" +
	"oauth_version%3D1.0%26status%3DHello%2520Ladies%2520%252B%2520Gentlemen%252C" +
	"%2520a%2520signed%2520OAuth%2520request%2521"

func twitterSigner() *signer {
	return &signer{
		consumerKey:    "xvz1evFS4wEEPTGEFPHBog",
		consumerSecret: "kAcSOqF21Fu85e7zjz7ZN2U4ZRhfV3WpwPAoE3Y7zP9j9R",
		token:          "370773112-GmHxMAgYyLbNEtIKZeRNFsMKPR9EyMZeS9weJAEb",
		tokenSecret:    "LswwdoUaIVS8ltyTt5jkRh4J50vUPVVHtR2YPi5kE",
		nonce:          func() (string, error) { return "kYjzVBB8Y0ZFabxSWbWovY3uYSQ2pTgmZeNu2VS4cg", nil },
		now:            func() int64 { return 1318622958 },
	}
}

func twitterRequest(t *testing.T) *http.Request {
	t.Helper()
	body := strings.NewReader("status=Hello%20Ladies%20%2B%20Gentlemen%2C%20a%20signed%20OAuth%20request%21")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
		"https://api.twitter.com/1.1/statuses/update.json?include_entities=true", body)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

func TestSignTwitterWorkedExampleBaseString(t *testing.T) {
	s := twitterSigner()
	req := twitterRequest(t)

	params := []param{
		{"oauth_consumer_key", s.consumerKey},
		{"oauth_nonce", "kYjzVBB8Y0ZFabxSWbWovY3uYSQ2pTgmZeNu2VS4cg"},
		{"oauth_signature_method", "HMAC-SHA1"},
		{"oauth_timestamp", "1318622958"},
		{"oauth_token", s.token},
		{"oauth_version", "1.0"},
	}
	params = append(params, valuesParams(req.URL.Query())...)
	body, err := bodyFormParams(req)
	if err != nil {
		t.Fatalf("bodyFormParams: %v", err)
	}
	params = append(params, body...)

	got := baseString(req.Method, baseURI(req.URL), paramString(params))
	if got != twitterBaseString {
		t.Errorf("base string mismatch:\n got: %s\nwant: %s", got, twitterBaseString)
	}
}

func TestSignTwitterWorkedExampleHeader(t *testing.T) {
	s := twitterSigner()
	req := twitterRequest(t)

	if err := s.Sign(req); err != nil {
		t.Fatalf("Sign: %v", err)
	}

	want := "7fl2IXlXNLzuyOiVtp1uPO5cQRE="
	if got := headerParam(req.Header.Get("Authorization"), "oauth_signature"); got != want {
		t.Errorf("oauth_signature = %q, want %q", got, want)
	}
	if got := headerParam(req.Header.Get("Authorization"), "oauth_consumer_key"); got != s.consumerKey {
		t.Errorf("oauth_consumer_key = %q, want %q", got, s.consumerKey)
	}
	if got := headerParam(req.Header.Get("Authorization"), "oauth_signature_method"); got != "HMAC-SHA1" {
		t.Errorf("oauth_signature_method = %q, want HMAC-SHA1", got)
	}
}

func TestSignRestoresBody(t *testing.T) {
	s := twitterSigner()
	req := twitterRequest(t)
	const wantBody = "status=Hello%20Ladies%20%2B%20Gentlemen%2C%20a%20signed%20OAuth%20request%21"

	if err := s.Sign(req); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	got, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("ReadAll body: %v", err)
	}
	if string(got) != wantBody {
		t.Errorf("body after Sign = %q, want %q", got, wantBody)
	}
	if req.ContentLength != int64(len(wantBody)) {
		t.Errorf("ContentLength = %d, want %d", req.ContentLength, len(wantBody))
	}
}

func TestSignOmitsTokenWhenEmpty(t *testing.T) {
	s := NewSigner("ck", "cs", "", "")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.example.com/x", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if err := s.Sign(req); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if strings.Contains(req.Header.Get("Authorization"), "oauth_token") {
		t.Error("Authorization header contains oauth_token for empty token")
	}
}

func TestSignIgnoresNonFormBody(t *testing.T) {
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://api.twitter.com/2/tweets",
		strings.NewReader(`{"text":"hi"}`))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	params, err := bodyFormParams(req)
	if err != nil {
		t.Fatalf("bodyFormParams: %v", err)
	}
	if len(params) != 0 {
		t.Errorf("bodyFormParams for JSON body = %v, want none", params)
	}
}

func TestSignNonceIsRandomAndDeterministicTimestamp(t *testing.T) {
	s := NewSigner("ck", "cs", "tok", "tsec")
	first := signedNonce(t, s)
	second := signedNonce(t, s)

	if first == second {
		t.Error("nonce repeated across signatures; expected CSPRNG-unique values")
	}
	if len(first) != 64 {
		t.Errorf("nonce length = %d, want 64 hex chars", len(first))
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.example.com/x", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if err := s.Sign(req); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	ts := headerParam(req.Header.Get("Authorization"), "oauth_timestamp")
	if _, err := strconv.ParseInt(ts, 10, 64); err != nil {
		t.Errorf("oauth_timestamp %q not a unix integer: %v", ts, err)
	}
}

func TestSignPropagatesNonceError(t *testing.T) {
	sentinel := errors.New("rng failure")
	s := &signer{nonce: func() (string, error) { return "", sentinel }, now: func() int64 { return 0 }}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.example.com/x", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if err := s.Sign(req); !errors.Is(err, sentinel) {
		t.Errorf("Sign error = %v, want wrapped %v", err, sentinel)
	}
}

func signedNonce(t *testing.T, s Signer) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.example.com/x", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if err := s.Sign(req); err != nil {
		t.Fatalf("Sign: %v", err)
	}
	return headerParam(req.Header.Get("Authorization"), "oauth_nonce")
}

func headerParam(header, key string) string {
	for _, part := range strings.Split(strings.TrimPrefix(header, "OAuth "), ", ") {
		k, v, ok := strings.Cut(part, "=")
		if !ok || k != key {
			continue
		}
		decoded, err := url.QueryUnescape(strings.Trim(v, `"`))
		if err != nil {
			return strings.Trim(v, `"`)
		}
		return decoded
	}
	return ""
}
