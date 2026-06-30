package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type noopSigner struct{}

func (noopSigner) Sign(*http.Request) error { return nil }

type stub struct {
	status  int
	body    string
	headers map[string]string
}

type recorder struct {
	reqs    []*http.Request
	bodies  []string
	queue   []stub
	calls   int
	failNow bool
	t       *testing.T
}

func (rec *recorder) RoundTrip(r *http.Request) (*http.Response, error) {
	if rec.failNow {
		rec.t.Fatalf("transport called during dry-run: %s %s", r.Method, r.URL)
	}
	body := ""
	if r.Body != nil {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
	}
	rec.reqs = append(rec.reqs, r)
	rec.bodies = append(rec.bodies, body)
	s := rec.queue[min(rec.calls, len(rec.queue)-1)]
	rec.calls++
	h := http.Header{}
	for k, v := range s.headers {
		h.Set(k, v)
	}
	return &http.Response{
		StatusCode: s.status,
		Body:       io.NopCloser(strings.NewReader(s.body)),
		Header:     h,
	}, nil
}

func newClient(t *testing.T, responses ...stub) (*client, *recorder) {
	t.Helper()
	rec := &recorder{queue: responses, t: t}
	return New(&http.Client{Transport: rec}, noopSigner{}, Options{}), rec
}

func ok(body string) stub { return stub{status: http.StatusOK, body: body} }

func TestPostTweet(t *testing.T) {
	c, rec := newClient(t, stub{status: http.StatusCreated, body: `{"data":{"id":"42","text":"hi"}}`})
	tw, raw, err := c.PostTweet(context.Background(), "hi", TweetOpts{ReplyToID: "7", MediaIDs: []string{"9"}})
	if err != nil {
		t.Fatalf("PostTweet: %v", err)
	}
	if tw.ID != "42" || tw.Text != "hi" {
		t.Fatalf("got tweet %+v", tw)
	}
	if len(raw) == 0 {
		t.Fatal("raw empty")
	}
	r := rec.reqs[0]
	if r.Method != http.MethodPost || r.URL.String() != baseV2+"/tweets" {
		t.Fatalf("got %s %s", r.Method, r.URL)
	}
	for _, want := range []string{`"text":"hi"`, `"in_reply_to_tweet_id":"7"`, `"media_ids":["9"]`} {
		if !strings.Contains(rec.bodies[0], want) {
			t.Errorf("body missing %s: %s", want, rec.bodies[0])
		}
	}
}

func TestPostTweetInvalidIDs(t *testing.T) {
	c, _ := newClient(t)
	_, _, err := c.PostTweet(context.Background(), "x", TweetOpts{ReplyToID: "abc"})
	if !errors.Is(err, ErrInvalidID) {
		t.Fatalf("reply: want ErrInvalidID, got %v", err)
	}
	_, _, err = c.PostTweet(context.Background(), "x", TweetOpts{MediaIDs: []string{"1; rm"}})
	if !errors.Is(err, ErrInvalidID) {
		t.Fatalf("media: want ErrInvalidID, got %v", err)
	}
}

func TestDeleteTweet(t *testing.T) {
	c, rec := newClient(t, ok(`{"data":{"deleted":true}}`))
	if _, err := c.DeleteTweet(context.Background(), "123"); err != nil {
		t.Fatalf("DeleteTweet: %v", err)
	}
	r := rec.reqs[0]
	if r.Method != http.MethodDelete || r.URL.String() != baseV2+"/tweets/123" {
		t.Fatalf("got %s %s", r.Method, r.URL)
	}
	if _, err := c.DeleteTweet(context.Background(), "../evil"); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("want ErrInvalidID, got %v", err)
	}
}

func TestMe(t *testing.T) {
	c, rec := newClient(t, ok(`{"data":{"id":"5","name":"Ada","username":"ada"}}`))
	u, _, err := c.Me(context.Background())
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if u.ID != "5" || u.Username != "ada" || u.Name != "Ada" {
		t.Fatalf("got %+v", u)
	}
	if rec.reqs[0].URL.String() != baseV2+"/users/me" {
		t.Fatalf("got %s", rec.reqs[0].URL)
	}
}

func TestLikeResolvesAndCachesUser(t *testing.T) {
	c, rec := newClient(
		t,
		ok(`{"data":{"id":"77","name":"n","username":"u"}}`),
		ok(`{"data":{"liked":true}}`),
		ok(`{"data":{"liked":true}}`),
	)
	if _, err := c.Like(context.Background(), "100"); err != nil {
		t.Fatalf("Like: %v", err)
	}
	if _, err := c.Like(context.Background(), "200"); err != nil {
		t.Fatalf("Like 2: %v", err)
	}
	if rec.calls != 3 {
		t.Fatalf("want 3 calls (1 Me + 2 likes), got %d", rec.calls)
	}
	like := rec.reqs[1]
	if like.Method != http.MethodPost || like.URL.String() != baseV2+"/users/77/likes" {
		t.Fatalf("got %s %s", like.Method, like.URL)
	}
	if !strings.Contains(rec.bodies[1], `"tweet_id":"100"`) {
		t.Fatalf("like body: %s", rec.bodies[1])
	}
}

func TestUnlikeUnretweetPaths(t *testing.T) {
	c, rec := newClient(
		t,
		ok(`{"data":{"id":"77","name":"n","username":"u"}}`),
		ok(`{}`),
		ok(`{}`),
	)
	if _, err := c.Unlike(context.Background(), "100"); err != nil {
		t.Fatalf("Unlike: %v", err)
	}
	if _, err := c.Unretweet(context.Background(), "100"); err != nil {
		t.Fatalf("Unretweet: %v", err)
	}
	if got := rec.reqs[1].URL.String(); got != baseV2+"/users/77/likes/100" {
		t.Fatalf("unlike url %s", got)
	}
	if got := rec.reqs[2].URL.String(); got != baseV2+"/users/77/retweets/100" {
		t.Fatalf("unretweet url %s", got)
	}
	for _, r := range rec.reqs[1:] {
		if r.Method != http.MethodDelete {
			t.Fatalf("want DELETE, got %s", r.Method)
		}
	}
}

func TestSetProfile(t *testing.T) {
	c, rec := newClient(t, ok(`{"name":"N"}`))
	bio, name := "new bio", "New"
	if _, err := c.SetProfile(context.Background(), ProfileUpdate{Bio: &bio, Name: &name}); err != nil {
		t.Fatalf("SetProfile: %v", err)
	}
	if rec.reqs[0].URL.String() != profileURL {
		t.Fatalf("url %s", rec.reqs[0].URL)
	}
	body := rec.bodies[0]
	if !strings.Contains(body, "description=new+bio") || !strings.Contains(body, "name=New") {
		t.Fatalf("form body: %s", body)
	}
}

func TestSetProfileNoChanges(t *testing.T) {
	c, _ := newClient(t)
	if _, err := c.SetProfile(context.Background(), ProfileUpdate{}); !errors.Is(err, ErrNoChanges) {
		t.Fatalf("want ErrNoChanges, got %v", err)
	}
}

func TestGetProfile(t *testing.T) {
	body := `{"name":"Ada","description":"hi","url":"http://x","location":"NYC"}`
	c, rec := newClient(t, ok(body))
	p, _, err := c.GetProfile(context.Background())
	if err != nil {
		t.Fatalf("GetProfile: %v", err)
	}
	if p.Bio != "hi" || p.Name != "Ada" || p.Location != "NYC" {
		t.Fatalf("got %+v", p)
	}
	if rec.reqs[0].Method != http.MethodPost {
		t.Fatalf("want POST, got %s", rec.reqs[0].Method)
	}
}

func TestErrorMapping(t *testing.T) {
	body := `{"title":"Forbidden","detail":"not allowed"}`
	c, _ := newClient(t, stub{status: http.StatusForbidden, body: body})
	_, _, err := c.Me(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T", err)
	}
	if apiErr.Status != http.StatusForbidden || apiErr.Title != "Forbidden" || apiErr.Detail != "not allowed" {
		t.Fatalf("got %+v", apiErr)
	}
	if !bytes.Equal(apiErr.Raw, []byte(body)) {
		t.Fatalf("raw mismatch: %s", apiErr.Raw)
	}
}

func TestErrorMappingV1Array(t *testing.T) {
	c, _ := newClient(t, stub{status: http.StatusBadRequest, body: `{"errors":[{"message":"bad"}]}`})
	_, err := c.DeleteTweet(context.Background(), "1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Title != "bad" {
		t.Fatalf("got %v", err)
	}
}

func TestRateLimitReset(t *testing.T) {
	reset := time.Now().Add(15 * time.Minute).Unix()
	c, _ := newClient(t, stub{
		status:  http.StatusTooManyRequests,
		body:    `{"title":"Too Many Requests"}`,
		headers: map[string]string{"x-rate-limit-reset": strconv.FormatInt(reset, 10)},
	})
	_, _, err := c.Me(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %v", err)
	}
	if apiErr.RateReset.Unix() != reset {
		t.Fatalf("RateReset %v want unix %d", apiErr.RateReset, reset)
	}
}

func TestDryRunSendsNothing(t *testing.T) {
	var out bytes.Buffer
	rec := &recorder{failNow: true, t: t}
	c := New(&http.Client{Transport: rec}, noopSigner{}, Options{DryRun: true, DryRunOut: &out})

	_, _, err := c.PostTweet(context.Background(), "secret text", TweetOpts{ReplyToID: "7"})
	if !errors.Is(err, ErrDryRun) {
		t.Fatalf("want ErrDryRun, got %v", err)
	}
	if _, err := c.Like(context.Background(), "100"); !errors.Is(err, ErrDryRun) {
		t.Fatalf("Like dry-run: want ErrDryRun, got %v", err)
	}
	if rec.calls != 0 {
		t.Fatalf("transport called %d times in dry-run", rec.calls)
	}
	s := out.String()
	if !strings.Contains(s, "POST "+baseV2+"/tweets") {
		t.Fatalf("dry-run missing method+url: %s", s)
	}
	if !strings.Contains(s, "secret text") {
		t.Fatalf("dry-run should show body: %s", s)
	}
	if strings.Contains(strings.ToLower(s), "authorization") || strings.Contains(s, "OAuth") {
		t.Fatalf("dry-run leaked auth header: %s", s)
	}
	if !strings.Contains(s, "/users/me/likes") {
		t.Fatalf("dry-run like should use placeholder user: %s", s)
	}
}

func TestUploadMediaSimple(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pic.png")
	png := []byte("\x89PNG\r\n\x1a\nrest-of-image")
	if err := os.WriteFile(path, png, 0o600); err != nil {
		t.Fatal(err)
	}
	c, rec := newClient(t, ok(`{"media_id_string":"abc123"}`))
	id, _, err := c.UploadMedia(context.Background(), path)
	if err != nil {
		t.Fatalf("UploadMedia: %v", err)
	}
	if id != "abc123" {
		t.Fatalf("media id %q", id)
	}
	r := rec.reqs[0]
	if r.Method != http.MethodPost || r.URL.String() != mediaUploadURL {
		t.Fatalf("got %s %s", r.Method, r.URL)
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		t.Fatalf("content-type %s", r.Header.Get("Content-Type"))
	}
}

func TestUploadMediaChunked(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "clip.mp4")
	big := bytes.Repeat([]byte("v"), (chunkSize*2)+10)
	if err := os.WriteFile(path, big, 0o600); err != nil {
		t.Fatal(err)
	}
	c, rec := newClient(
		t,
		ok(`{"media_id_string":"vid9"}`),
		ok(``),
		ok(``),
		ok(``),
		ok(`{"media_id_string":"vid9","processing_info":{"state":"succeeded"}}`),
	)
	id, _, err := c.UploadMedia(context.Background(), path)
	if err != nil {
		t.Fatalf("UploadMedia chunked: %v", err)
	}
	if id != "vid9" {
		t.Fatalf("media id %q", id)
	}
	if !strings.Contains(rec.bodies[0], "command=INIT") {
		t.Fatalf("first call not INIT: %s", rec.bodies[0])
	}
	if rec.calls != 5 {
		t.Fatalf("want 5 calls (INIT+3 APPEND+FINALIZE), got %d", rec.calls)
	}
}

func TestUploadMediaUnsupported(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.txt")
	if err := os.WriteFile(path, []byte("plain text file contents"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, _ := newClient(t)
	if _, _, err := c.UploadMedia(context.Background(), path); !errors.Is(err, ErrUnsupportedMedia) {
		t.Fatalf("want ErrUnsupportedMedia, got %v", err)
	}
}

func TestUploadMediaSymlinkRejected(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.png")
	if err := os.WriteFile(target, []byte("\x89PNG"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.png")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	c, _ := newClient(t)
	if _, _, err := c.UploadMedia(context.Background(), link); !errors.Is(err, ErrInvalidMedia) {
		t.Fatalf("want ErrInvalidMedia, got %v", err)
	}
}

func TestValidID(t *testing.T) {
	cases := map[string]bool{
		"123":                   true,
		"":                      false,
		"12a":                   false,
		"../x":                  false,
		"123456789012345678901": false,
	}
	for in, want := range cases {
		if got := validID(in); got != want {
			t.Errorf("validID(%q)=%v want %v", in, got, want)
		}
	}
}

func TestMediaCategory(t *testing.T) {
	cases := map[string]string{
		"image/png":  "tweet_image",
		"image/gif":  "tweet_gif",
		"video/mp4":  "tweet_video",
		"text/plain": "",
	}
	for in, want := range cases {
		if got := mediaCategory(in); got != want {
			t.Errorf("mediaCategory(%q)=%q want %q", in, got, want)
		}
	}
}
