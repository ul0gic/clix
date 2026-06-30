package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/ul0gic/clix/internal/oauth"
)

const (
	baseV2    = "https://api.twitter.com/2"
	baseV1    = "https://api.twitter.com/1.1"
	userAgent = "clix"

	dryRunUserID = "me"
)

type Options struct {
	DryRun    bool
	DryRunOut io.Writer
}

type TweetOpts struct {
	ReplyToID string
	MediaIDs  []string
}

type Tweet struct {
	ID   string
	Text string
}

type User struct {
	ID       string
	Username string
	Name     string
}

type Profile struct {
	Name     string
	Bio      string
	URL      string
	Location string
}

type ProfileUpdate struct {
	Bio      *string
	URL      *string
	Name     *string
	Location *string
}

type APIError struct {
	Status    int
	Title     string
	Detail    string
	Raw       []byte
	RateReset time.Time
}

func (e *APIError) Error() string {
	return e.Title
}

var (
	ErrDryRun           = errors.New("dry-run: request not sent")
	ErrInvalidID        = errors.New("invalid id: expected a numeric tweet or user id")
	ErrNoChanges        = errors.New("no profile fields to update")
	ErrInvalidMedia     = errors.New("invalid media file")
	ErrUnsupportedMedia = errors.New("unsupported media type")
	ErrMediaProcessing  = errors.New("media processing failed")
)

type Client interface {
	PostTweet(ctx context.Context, text string, opts TweetOpts) (*Tweet, []byte, error)
	DeleteTweet(ctx context.Context, id string) ([]byte, error)
	Like(ctx context.Context, tweetID string) ([]byte, error)
	Unlike(ctx context.Context, tweetID string) ([]byte, error)
	Retweet(ctx context.Context, tweetID string) ([]byte, error)
	Unretweet(ctx context.Context, tweetID string) ([]byte, error)
	Me(ctx context.Context) (*User, []byte, error)
	GetProfile(ctx context.Context) (*Profile, []byte, error)
	SetProfile(ctx context.Context, p ProfileUpdate) ([]byte, error)
	UploadMedia(ctx context.Context, path string) (string, []byte, error)
}

type client struct {
	hc     *http.Client
	signer oauth.Signer
	opts   Options
	mu     sync.Mutex
	userID string
}

func New(hc *http.Client, signer oauth.Signer, opts Options) *client {
	return &client{hc: hc, signer: signer, opts: opts}
}

func validID(s string) bool {
	if s == "" || len(s) > 20 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
