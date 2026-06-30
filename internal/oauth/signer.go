package oauth

import "net/http"

type Signer interface {
	Sign(req *http.Request) error
}

func NewSigner(consumerKey, consumerSecret, token, tokenSecret string) Signer {
	return nil
}
