package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func (c *client) do(req *http.Request) ([]byte, error) {
	req.Header.Set("User-Agent", userAgent)
	if err := c.signer.Sign(req); err != nil {
		return nil, fmt.Errorf("signing request: %w", err)
	}
	if c.opts.DryRun {
		c.writeDryRun(req)
		return nil, ErrDryRun
	}
	resp, err := c.hc.Do(req) //nolint:gosec // G704: fixed api.x.com/upload hosts, ids validated numeric
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return body, parseAPIError(resp, body)
	}
	return body, nil
}

func (c *client) doJSON(
	ctx context.Context,
	method, rawURL string,
	body io.Reader,
	contentType string,
) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return c.do(req)
}

func (c *client) writeDryRun(req *http.Request) {
	out := c.opts.DryRunOut
	if out == nil {
		return
	}
	fmt.Fprintf(out, "%s %s\n", req.Method, req.URL.String())
	if req.GetBody == nil {
		return
	}
	ct := req.Header.Get("Content-Type")
	switch {
	case isTextBody(ct):
		writeDryRunBody(out, req)
	case ct != "":
		fmt.Fprintf(out, "body: <%d bytes, %s>\n", req.ContentLength, ct)
	}
}

func isTextBody(ct string) bool {
	return strings.HasPrefix(ct, "application/json") ||
		strings.HasPrefix(ct, "application/x-www-form-urlencoded")
}

func writeDryRunBody(out io.Writer, req *http.Request) {
	rc, err := req.GetBody()
	if err != nil {
		return
	}
	defer func() { _ = rc.Close() }()
	b, err := io.ReadAll(rc)
	if err != nil || len(b) == 0 {
		return
	}
	fmt.Fprintf(out, "body: %s\n", b)
}

func (c *client) authedUserID(ctx context.Context) (string, error) {
	if c.opts.DryRun {
		return dryRunUserID, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.userID != "" {
		return c.userID, nil
	}
	u, _, err := c.Me(ctx)
	if err != nil {
		return "", err
	}
	if !validID(u.ID) {
		return "", fmt.Errorf("authed user id %q: %w", u.ID, ErrInvalidID)
	}
	c.userID = u.ID
	return c.userID, nil
}
