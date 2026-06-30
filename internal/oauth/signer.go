package oauth

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // RFC 5849 mandates HMAC-SHA1 as the OAuth 1.0a signature method
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Signer interface {
	Sign(req *http.Request) error
}

type signer struct {
	consumerKey    string
	consumerSecret string
	token          string
	tokenSecret    string
	nonce          func() (string, error)
	now            func() int64
}

func NewSigner(consumerKey, consumerSecret, token, tokenSecret string) Signer {
	return &signer{
		consumerKey:    consumerKey,
		consumerSecret: consumerSecret,
		token:          token,
		tokenSecret:    tokenSecret,
		nonce:          cryptoNonce,
		now:            func() int64 { return time.Now().Unix() },
	}
}

func (s *signer) Sign(req *http.Request) error {
	nonce, err := s.nonce()
	if err != nil {
		return fmt.Errorf("oauth: generating nonce: %w", err)
	}

	oauth := map[string]string{
		"oauth_consumer_key":     s.consumerKey,
		"oauth_nonce":            nonce,
		"oauth_signature_method": "HMAC-SHA1",
		"oauth_timestamp":        strconv.FormatInt(s.now(), 10),
		"oauth_version":          "1.0",
	}
	if s.token != "" {
		oauth["oauth_token"] = s.token
	}

	params := make([]param, 0, len(oauth))
	for k, v := range oauth {
		params = append(params, param{k, v})
	}
	params = append(params, valuesParams(req.URL.Query())...)

	body, err := bodyFormParams(req)
	if err != nil {
		return err
	}
	params = append(params, body...)

	oauth["oauth_signature"] = s.sign(req.Method, baseURI(req.URL), params)
	req.Header.Set("Authorization", authorizationHeader(oauth))
	return nil
}

func (s *signer) sign(method, uri string, params []param) string {
	base := baseString(method, uri, paramString(params))
	mac := hmac.New(sha1.New, []byte(signingKey(s.consumerSecret, s.tokenSecret))) //nolint:gosec // see import
	mac.Write([]byte(base))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func bodyFormParams(req *http.Request) ([]param, error) {
	if req.Body == nil || !isFormEncoded(req.Header.Get("Content-Type")) {
		return nil, nil
	}
	raw, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, fmt.Errorf("oauth: reading request body: %w", err)
	}
	_ = req.Body.Close() //nolint:errcheck // body already fully drained; nothing recoverable to report
	// ReadAll drained req.Body; restore it (and GetBody/ContentLength) or the signed request sends no body
	req.Body = io.NopCloser(bytes.NewReader(raw))
	req.ContentLength = int64(len(raw))
	req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(raw)), nil }

	values, err := url.ParseQuery(string(raw))
	if err != nil {
		return nil, fmt.Errorf("oauth: parsing form body: %w", err)
	}
	return valuesParams(values), nil
}

func isFormEncoded(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == "application/x-www-form-urlencoded"
}

func authorizationHeader(oauth map[string]string) string {
	keys := make([]string, 0, len(oauth))
	for k := range oauth {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, percentEncode(k)+`="`+percentEncode(oauth[k])+`"`)
	}
	return "OAuth " + strings.Join(parts, ", ")
}

func cryptoNonce() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("oauth: reading random bytes: %w", err)
	}
	return hex.EncodeToString(buf[:]), nil
}
