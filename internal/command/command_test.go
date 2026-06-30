package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ul0gic/clix/internal/api"
	"github.com/ul0gic/clix/internal/output"
)

type postCall struct {
	text string
	opts api.TweetOpts
}

type fakeClient struct {
	posts      []postCall
	deleteID   string
	likeID     string
	unlikeID   string
	rtID       string
	unrtID     string
	uploadPath string
	setProfile api.ProfileUpdate
	meCalls    int
	getCalls   int

	err     error
	user    *api.User
	profile *api.Profile
	mediaID string
}

func (f *fakeClient) PostTweet(_ context.Context, text string, opts api.TweetOpts) (*api.Tweet, []byte, error) {
	f.posts = append(f.posts, postCall{text, opts})
	if f.err != nil {
		return nil, nil, f.err
	}
	id := fmt.Sprintf("id%d", len(f.posts))
	return &api.Tweet{ID: id, Text: text}, []byte(`{"data":{"id":"` + id + `"}}`), nil
}

func (f *fakeClient) DeleteTweet(_ context.Context, id string) ([]byte, error) {
	f.deleteID = id
	return f.raw(), f.err
}

func (f *fakeClient) Like(_ context.Context, id string) ([]byte, error) {
	f.likeID = id
	return f.raw(), f.err
}

func (f *fakeClient) Unlike(_ context.Context, id string) ([]byte, error) {
	f.unlikeID = id
	return f.raw(), f.err
}

func (f *fakeClient) Retweet(_ context.Context, id string) ([]byte, error) {
	f.rtID = id
	return f.raw(), f.err
}

func (f *fakeClient) Unretweet(_ context.Context, id string) ([]byte, error) {
	f.unrtID = id
	return f.raw(), f.err
}

func (f *fakeClient) Me(_ context.Context) (*api.User, []byte, error) {
	f.meCalls++
	if f.err != nil {
		return nil, nil, f.err
	}
	return f.user, []byte(`{"data":{"id":"7"}}`), nil
}

func (f *fakeClient) GetProfile(_ context.Context) (*api.Profile, []byte, error) {
	f.getCalls++
	if f.err != nil {
		return nil, nil, f.err
	}
	return f.profile, []byte(`{"profile":true}`), nil
}

func (f *fakeClient) SetProfile(_ context.Context, p api.ProfileUpdate) ([]byte, error) {
	f.setProfile = p
	return f.raw(), f.err
}

func (f *fakeClient) UploadMedia(_ context.Context, path string) (string, []byte, error) {
	f.uploadPath = path
	if f.err != nil {
		return "", nil, f.err
	}
	return f.mediaID, []byte(`{"media_id_string":"` + f.mediaID + `"}`), nil
}

func (f *fakeClient) raw() []byte {
	if f.err != nil {
		return nil
	}
	return []byte(`{"ok":true}`)
}

type fakeRenderer struct {
	results int
	line    string
	raw     []byte
	errs    []error
}

func (r *fakeRenderer) Result(line string, raw []byte) error {
	r.results++
	r.line = line
	r.raw = raw
	return nil
}

func (r *fakeRenderer) Error(err error) { r.errs = append(r.errs, err) }

func deps(c api.Client, r output.Renderer, assumeYes bool) Deps {
	return Deps{Client: c, Render: r, AssumeYes: assumeYes}
}

func TestPost(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantErr   error
		wantText  string
		wantMedia []string
		wantLine  string
		noCall    bool
	}{
		{name: "simple", args: []string{"hello"}, wantText: "hello", wantLine: "posted: " + tweetURLBase + "id1"},
		{name: "with media", args: []string{"--media", "12,34", "hi"}, wantText: "hi", wantMedia: []string{"12", "34"}},
		{name: "missing text", args: nil, wantErr: errMissingArg, noCall: true},
		{name: "empty text", args: []string{"   "}, wantErr: errEmptyText, noCall: true},
		{name: "too many args", args: []string{"a", "b"}, wantErr: errTooManyArgs, noCall: true},
		{name: "bad media id", args: []string{"--media", "12,xx", "hi"}, wantErr: errInvalidMediaID, noCall: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &fakeClient{}
			r := &fakeRenderer{}
			err := Post(context.Background(), deps(c, r, false), tt.args)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				if tt.noCall && len(c.posts) != 0 {
					t.Fatalf("client called on invalid input")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if len(c.posts) != 1 || c.posts[0].text != tt.wantText {
				t.Fatalf("posts = %+v, want text %q", c.posts, tt.wantText)
			}
			if !slicesEqual(c.posts[0].opts.MediaIDs, tt.wantMedia) {
				t.Fatalf("media = %v, want %v", c.posts[0].opts.MediaIDs, tt.wantMedia)
			}
			if tt.wantLine != "" && r.line != tt.wantLine {
				t.Fatalf("line = %q, want %q", r.line, tt.wantLine)
			}
			if !bytes.Equal(r.raw, []byte(`{"data":{"id":"id1"}}`)) {
				t.Fatalf("raw passthrough = %s", r.raw)
			}
		})
	}
}

func TestReplyValidatesID(t *testing.T) {
	c := &fakeClient{}
	r := &fakeRenderer{}
	err := Reply(context.Background(), deps(c, r, false), []string{"notanid", "hi"})
	if !errors.Is(err, errInvalidTweetID) {
		t.Fatalf("err = %v, want errInvalidTweetID", err)
	}
	if len(c.posts) != 0 {
		t.Fatal("client called with invalid id")
	}
}

func TestReplySetsReplyTo(t *testing.T) {
	c := &fakeClient{}
	r := &fakeRenderer{}
	if err := Reply(context.Background(), deps(c, r, false), []string{"123", "hi"}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if c.posts[0].opts.ReplyToID != "123" {
		t.Fatalf("ReplyToID = %q, want 123", c.posts[0].opts.ReplyToID)
	}
}

func TestThreadChains(t *testing.T) {
	c := &fakeClient{}
	r := &fakeRenderer{}
	err := Thread(context.Background(), deps(c, r, false), []string{"one", "two", "three"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(c.posts) != 3 {
		t.Fatalf("posts = %d, want 3", len(c.posts))
	}
	wantReplyTo := []string{"", "id1", "id2"}
	for i, want := range wantReplyTo {
		if c.posts[i].opts.ReplyToID != want {
			t.Fatalf("posts[%d].ReplyToID = %q, want %q", i, c.posts[i].opts.ReplyToID, want)
		}
	}
	if !bytes.HasPrefix(r.raw, []byte("[")) || !bytes.HasSuffix(r.raw, []byte("]")) {
		t.Fatalf("thread json not an array: %s", r.raw)
	}
}

func TestThreadEmpty(t *testing.T) {
	c := &fakeClient{}
	err := Thread(context.Background(), deps(c, &fakeRenderer{}, false), nil)
	if !errors.Is(err, errMissingArg) {
		t.Fatalf("err = %v, want errMissingArg", err)
	}
}

func TestDestructiveGating(t *testing.T) {
	tests := []struct {
		name string
		run  func(Deps) error
		hit  func(*fakeClient) string
	}{
		{
			"delete",
			func(d Deps) error { return Delete(context.Background(), d, []string{"123"}) },
			func(c *fakeClient) string { return c.deleteID },
		},
		{
			"unlike",
			func(d Deps) error { return Unlike(context.Background(), d, []string{"123"}) },
			func(c *fakeClient) string { return c.unlikeID },
		},
		{
			"unrt",
			func(d Deps) error { return Unretweet(context.Background(), d, []string{"123"}) },
			func(c *fakeClient) string { return c.unrtID },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name+" aborts without yes", func(t *testing.T) {
			c := &fakeClient{}
			err := tt.run(deps(c, &fakeRenderer{}, false))
			if !errors.Is(err, errAborted) {
				t.Fatalf("err = %v, want errAborted", err)
			}
			if tt.hit(c) != "" {
				t.Fatalf("destructive call fired without confirmation")
			}
		})
		t.Run(tt.name+" proceeds with yes", func(t *testing.T) {
			c := &fakeClient{}
			r := &fakeRenderer{}
			if err := tt.run(deps(c, r, true)); err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if tt.hit(c) != "123" {
				t.Fatalf("destructive call not fired with --yes")
			}
			if r.results != 1 {
				t.Fatalf("results = %d, want 1", r.results)
			}
		})
	}
}

func TestLikeAndRetweetNoConfirm(t *testing.T) {
	c := &fakeClient{}
	r := &fakeRenderer{}
	if err := Like(context.Background(), deps(c, r, false), []string{"55"}); err != nil {
		t.Fatalf("like err: %v", err)
	}
	if c.likeID != "55" {
		t.Fatalf("likeID = %q", c.likeID)
	}
	if err := Retweet(context.Background(), deps(c, r, false), []string{"66"}); err != nil {
		t.Fatalf("rt err: %v", err)
	}
	if c.rtID != "66" {
		t.Fatalf("rtID = %q", c.rtID)
	}
}

func TestDryRunPropagates(t *testing.T) {
	c := &fakeClient{err: api.ErrDryRun}
	r := &fakeRenderer{}
	err := Post(context.Background(), deps(c, r, false), []string{"hi"})
	if !errors.Is(err, api.ErrDryRun) {
		t.Fatalf("err = %v, want ErrDryRun", err)
	}
	if r.results != 0 {
		t.Fatalf("rendered %d results on dry-run, want 0", r.results)
	}
}

func TestAPIErrorPropagates(t *testing.T) {
	apiErr := &api.APIError{Status: 401, Title: "Unauthorized"}
	c := &fakeClient{err: apiErr}
	r := &fakeRenderer{}
	err := Whoami(context.Background(), deps(c, r, false), nil)
	var got *api.APIError
	if !errors.As(err, &got) {
		t.Fatalf("err = %v, want *api.APIError", err)
	}
	if r.results != 0 {
		t.Fatalf("rendered on error, want 0")
	}
}

func TestProfileSetOnlyVisited(t *testing.T) {
	c := &fakeClient{}
	r := &fakeRenderer{}
	err := ProfileSet(context.Background(), deps(c, r, false), []string{"--bio", "new bio"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if c.setProfile.Bio == nil || *c.setProfile.Bio != "new bio" {
		t.Fatalf("bio = %v, want pointer to 'new bio'", c.setProfile.Bio)
	}
	if c.setProfile.Name != nil || c.setProfile.URL != nil || c.setProfile.Location != nil {
		t.Fatalf("unset fields must stay nil: %+v", c.setProfile)
	}
}

func TestProfileSetRequiresField(t *testing.T) {
	c := &fakeClient{}
	err := ProfileSet(context.Background(), deps(c, &fakeRenderer{}, false), nil)
	if !errors.Is(err, errNoProfileField) {
		t.Fatalf("err = %v, want errNoProfileField", err)
	}
}

func TestProfileGet(t *testing.T) {
	c := &fakeClient{profile: &api.Profile{Name: "Ada", Bio: "hi", URL: "u", Location: "l"}}
	r := &fakeRenderer{}
	if err := ProfileGet(context.Background(), deps(c, r, false), nil); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !bytes.Contains([]byte(r.line), []byte("name: Ada")) {
		t.Fatalf("line = %q", r.line)
	}
}

func TestAuthVerify(t *testing.T) {
	c := &fakeClient{user: &api.User{ID: "7", Username: "ada", Name: "Ada"}}
	r := &fakeRenderer{}
	if err := AuthVerify(context.Background(), deps(c, r, false), nil); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if r.line != "authenticated as @ada (id 7)" {
		t.Fatalf("line = %q", r.line)
	}
}

func TestMediaUpload(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "img.png")
	if err := os.WriteFile(file, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := &fakeClient{mediaID: "987"}
	r := &fakeRenderer{}
	if err := MediaUpload(context.Background(), deps(c, r, false), []string{file}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if c.uploadPath != file {
		t.Fatalf("uploadPath = %q", c.uploadPath)
	}
	if r.line != "media_id: 987" {
		t.Fatalf("line = %q", r.line)
	}
}

func TestMediaUploadRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.png")
	link := filepath.Join(dir, "link.png")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	c := &fakeClient{}
	err := MediaUpload(context.Background(), deps(c, &fakeRenderer{}, false), []string{link})
	if !errors.Is(err, errSymlinkPath) {
		t.Fatalf("err = %v, want errSymlinkPath", err)
	}
	if c.uploadPath != "" {
		t.Fatal("client called on symlink path")
	}
}

func TestMediaUploadMissingFile(t *testing.T) {
	c := &fakeClient{}
	missing := filepath.Join(t.TempDir(), "nope.png")
	err := MediaUpload(context.Background(), deps(c, &fakeRenderer{}, false), []string{missing})
	if err == nil {
		t.Fatal("want error for missing file")
	}
	if c.uploadPath != "" {
		t.Fatal("client called on missing file")
	}
}

func TestHelpShowsUsageAndExitsClean(t *testing.T) {
	var buf bytes.Buffer
	orig := usageOut
	usageOut = &buf
	defer func() { usageOut = orig }()

	c := &fakeClient{}
	r := &fakeRenderer{}
	if err := Post(context.Background(), deps(c, r, false), []string{"-h"}); err != nil {
		t.Fatalf("help err = %v, want nil", err)
	}
	if len(c.posts) != 0 || r.results != 0 {
		t.Fatal("help path touched client or renderer")
	}
	if !bytes.Contains(buf.Bytes(), []byte("usage: clix post")) {
		t.Fatalf("usage not written: %q", buf.String())
	}
}

func TestUnknownFlagIsError(t *testing.T) {
	c := &fakeClient{}
	err := Post(context.Background(), deps(c, &fakeRenderer{}, false), []string{"--nope", "x"})
	if err == nil {
		t.Fatal("want error for unknown flag")
	}
	if len(c.posts) != 0 {
		t.Fatal("client called despite parse error")
	}
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
