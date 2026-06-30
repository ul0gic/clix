package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/ul0gic/clix/internal/oauth"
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

var ErrDryRun = errors.New("dry-run: request not sent")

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
}

func New(hc *http.Client, signer oauth.Signer, opts Options) *client {
	return &client{hc: hc, signer: signer, opts: opts}
}

func (c *client) PostTweet(ctx context.Context, text string, opts TweetOpts) (*Tweet, []byte, error) {
	return nil, nil, ErrDryRun
}

func (c *client) DeleteTweet(ctx context.Context, id string) ([]byte, error) {
	return nil, ErrDryRun
}

func (c *client) Like(ctx context.Context, tweetID string) ([]byte, error) {
	return nil, ErrDryRun
}

func (c *client) Unlike(ctx context.Context, tweetID string) ([]byte, error) {
	return nil, ErrDryRun
}

func (c *client) Retweet(ctx context.Context, tweetID string) ([]byte, error) {
	return nil, ErrDryRun
}

func (c *client) Unretweet(ctx context.Context, tweetID string) ([]byte, error) {
	return nil, ErrDryRun
}

func (c *client) Me(ctx context.Context) (*User, []byte, error) {
	return nil, nil, ErrDryRun
}

func (c *client) GetProfile(ctx context.Context) (*Profile, []byte, error) {
	return nil, nil, ErrDryRun
}

func (c *client) SetProfile(ctx context.Context, p ProfileUpdate) ([]byte, error) {
	return nil, ErrDryRun
}

func (c *client) UploadMedia(ctx context.Context, path string) (string, []byte, error) {
	return "", nil, ErrDryRun
}
