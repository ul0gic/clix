package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const (
	formContentType = "application/x-www-form-urlencoded"
	profileURL      = baseV1 + "/account/update_profile.json"
)

func (c *client) PostTweet(ctx context.Context, text string, opts TweetOpts) (*Tweet, []byte, error) {
	body := map[string]any{"text": text}
	if opts.ReplyToID != "" {
		if !validID(opts.ReplyToID) {
			return nil, nil, fmt.Errorf("reply id %q: %w", opts.ReplyToID, ErrInvalidID)
		}
		body["reply"] = map[string]string{"in_reply_to_tweet_id": opts.ReplyToID}
	}
	if len(opts.MediaIDs) > 0 {
		for _, m := range opts.MediaIDs {
			if !validID(m) {
				return nil, nil, fmt.Errorf("media id %q: %w", m, ErrInvalidID)
			}
		}
		body["media"] = map[string][]string{"media_ids": opts.MediaIDs}
	}
	raw, err := c.postJSON(ctx, baseV2+"/tweets", body)
	if err != nil {
		return nil, raw, err
	}
	var out struct {
		Data struct {
			ID   string `json:"id"`
			Text string `json:"text"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, raw, fmt.Errorf("decoding tweet: %w", err)
	}
	return &Tweet{ID: out.Data.ID, Text: out.Data.Text}, raw, nil
}

func (c *client) DeleteTweet(ctx context.Context, id string) ([]byte, error) {
	if !validID(id) {
		return nil, fmt.Errorf("tweet id %q: %w", id, ErrInvalidID)
	}
	return c.doJSON(ctx, http.MethodDelete, baseV2+"/tweets/"+id, nil, "")
}

func (c *client) Like(ctx context.Context, tweetID string) ([]byte, error) {
	uid, err := c.scopedUser(ctx, tweetID)
	if err != nil {
		return nil, err
	}
	return c.postJSON(ctx, baseV2+"/users/"+uid+"/likes", map[string]string{"tweet_id": tweetID})
}

func (c *client) Unlike(ctx context.Context, tweetID string) ([]byte, error) {
	uid, err := c.scopedUser(ctx, tweetID)
	if err != nil {
		return nil, err
	}
	return c.doJSON(ctx, http.MethodDelete, baseV2+"/users/"+uid+"/likes/"+tweetID, nil, "")
}

func (c *client) Retweet(ctx context.Context, tweetID string) ([]byte, error) {
	uid, err := c.scopedUser(ctx, tweetID)
	if err != nil {
		return nil, err
	}
	return c.postJSON(ctx, baseV2+"/users/"+uid+"/retweets", map[string]string{"tweet_id": tweetID})
}

func (c *client) Unretweet(ctx context.Context, tweetID string) ([]byte, error) {
	uid, err := c.scopedUser(ctx, tweetID)
	if err != nil {
		return nil, err
	}
	return c.doJSON(ctx, http.MethodDelete, baseV2+"/users/"+uid+"/retweets/"+tweetID, nil, "")
}

func (c *client) Me(ctx context.Context) (*User, []byte, error) {
	raw, err := c.doJSON(ctx, http.MethodGet, baseV2+"/users/me", nil, "")
	if err != nil {
		return nil, raw, err
	}
	var out struct {
		Data struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Username string `json:"username"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, raw, fmt.Errorf("decoding user: %w", err)
	}
	return &User{ID: out.Data.ID, Name: out.Data.Name, Username: out.Data.Username}, raw, nil
}

func (c *client) GetProfile(ctx context.Context) (*Profile, []byte, error) {
	raw, err := c.doJSON(ctx, http.MethodPost, profileURL, strings.NewReader(""), formContentType)
	if err != nil {
		return nil, raw, err
	}
	var out struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		URL         string `json:"url"`
		Location    string `json:"location"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, raw, fmt.Errorf("decoding profile: %w", err)
	}
	return &Profile{Name: out.Name, Bio: out.Description, URL: out.URL, Location: out.Location}, raw, nil
}

func (c *client) SetProfile(ctx context.Context, p ProfileUpdate) ([]byte, error) {
	form := url.Values{}
	setIfPresent(form, "name", p.Name)
	setIfPresent(form, "description", p.Bio)
	setIfPresent(form, "url", p.URL)
	setIfPresent(form, "location", p.Location)
	if len(form) == 0 {
		return nil, ErrNoChanges
	}
	return c.doJSON(ctx, http.MethodPost, profileURL, strings.NewReader(form.Encode()), formContentType)
}

func (c *client) scopedUser(ctx context.Context, tweetID string) (string, error) {
	if !validID(tweetID) {
		return "", fmt.Errorf("tweet id %q: %w", tweetID, ErrInvalidID)
	}
	uid, err := c.authedUserID(ctx)
	if err != nil {
		return "", err
	}
	return uid, nil
}

func (c *client) postJSON(ctx context.Context, rawURL string, body any) ([]byte, error) {
	buf, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encoding request body: %w", err)
	}
	return c.doJSON(ctx, http.MethodPost, rawURL, bytes.NewReader(buf), "application/json")
}

func setIfPresent(form url.Values, key string, val *string) {
	if val != nil {
		form.Set(key, *val)
	}
}
