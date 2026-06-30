package oauth

import (
	"net/url"
	"sort"
	"strings"
)

type param struct {
	key   string
	value string
}

func paramString(params []param) string {
	encoded := make([]param, len(params))
	for i, p := range params {
		encoded[i] = param{percentEncode(p.key), percentEncode(p.value)}
	}
	sort.Slice(encoded, func(i, j int) bool {
		if encoded[i].key != encoded[j].key {
			return encoded[i].key < encoded[j].key
		}
		return encoded[i].value < encoded[j].value
	})
	var b strings.Builder
	for i, p := range encoded {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(p.key)
		b.WriteByte('=')
		b.WriteString(p.value)
	}
	return b.String()
}

func baseString(method, uri, params string) string {
	return strings.ToUpper(method) + "&" + percentEncode(uri) + "&" + percentEncode(params)
}

func signingKey(consumerSecret, tokenSecret string) string {
	return percentEncode(consumerSecret) + "&" + percentEncode(tokenSecret)
}

func baseURI(u *url.URL) string {
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	if port := u.Port(); port != "" && !isDefaultPort(scheme, port) {
		host += ":" + port
	}
	return scheme + "://" + host + u.EscapedPath()
}

func isDefaultPort(scheme, port string) bool {
	return (scheme == "https" && port == "443") || (scheme == "http" && port == "80")
}

func valuesParams(values url.Values) []param {
	out := make([]param, 0, len(values))
	for key, vs := range values {
		for _, v := range vs {
			out = append(out, param{key, v})
		}
	}
	return out
}
