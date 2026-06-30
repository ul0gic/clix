package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	mediaUploadURL    = "https://upload.twitter.com/1.1/media/upload.json"
	simpleUploadLimit = 5 << 20
	chunkSize         = 4 << 20
	maxStatusPolls    = 30
	roNoFollow        = os.O_RDONLY | syscall.O_NOFOLLOW

	mediaStateSucceeded = "succeeded"
	mediaStateFailed    = "failed"
)

type procInfo struct {
	State          string `json:"state"`
	CheckAfterSecs int    `json:"check_after_secs"`
}

func (c *client) UploadMedia(ctx context.Context, path string) (string, []byte, error) {
	if err := validMediaPath(path); err != nil {
		return "", nil, err
	}
	f, err := os.OpenFile(path, roNoFollow, 0) //nolint:gosec // G304: validated path; O_NOFOLLOW refuses symlink swap
	if err != nil {
		return "", nil, fmt.Errorf("opening media: %w", err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(f)
	if err != nil {
		return "", nil, fmt.Errorf("reading media: %w", err)
	}
	mediaType := detectMediaType(path, data)
	category := mediaCategory(mediaType)
	if category == "" {
		return "", nil, fmt.Errorf("%q (%s): %w", path, mediaType, ErrUnsupportedMedia)
	}
	if category == "tweet_image" && len(data) <= simpleUploadLimit {
		return c.uploadSimple(ctx, data)
	}
	return c.uploadChunked(ctx, data, mediaType, category)
}

func (c *client) uploadSimple(ctx context.Context, data []byte) (string, []byte, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("media", "media")
	if err != nil {
		return "", nil, fmt.Errorf("building media form: %w", err)
	}
	if _, err := fw.Write(data); err != nil {
		return "", nil, fmt.Errorf("writing media form: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", nil, fmt.Errorf("closing media form: %w", err)
	}
	raw, err := c.doJSON(ctx, http.MethodPost, mediaUploadURL, bytes.NewReader(buf.Bytes()), w.FormDataContentType())
	if err != nil {
		return "", raw, err
	}
	id, err := decodeMediaID(raw)
	return id, raw, err
}

func (c *client) uploadChunked(ctx context.Context, data []byte, mediaType, category string) (string, []byte, error) {
	id, raw, err := c.mediaInit(ctx, len(data), mediaType, category)
	if err != nil {
		return "", raw, err
	}
	if err := c.mediaAppend(ctx, id, data); err != nil {
		return "", nil, err
	}
	raw, info, err := c.mediaFinalize(ctx, id)
	if err != nil {
		return "", raw, err
	}
	if info.State != "" && info.State != mediaStateSucceeded {
		if err := c.mediaAwait(ctx, id, info); err != nil {
			return "", raw, err
		}
	}
	return id, raw, nil
}

func (c *client) mediaInit(ctx context.Context, total int, mediaType, category string) (string, []byte, error) {
	form := url.Values{}
	form.Set("command", "INIT")
	form.Set("total_bytes", strconv.Itoa(total))
	form.Set("media_type", mediaType)
	form.Set("media_category", category)
	raw, err := c.doJSON(ctx, http.MethodPost, mediaUploadURL, strings.NewReader(form.Encode()), formContentType)
	if err != nil {
		return "", raw, err
	}
	id, err := decodeMediaID(raw)
	return id, raw, err
}

func (c *client) mediaAppend(ctx context.Context, id string, data []byte) error {
	for i, off := 0, 0; off < len(data); i, off = i+1, off+chunkSize {
		end := off + chunkSize
		if end > len(data) {
			end = len(data)
		}
		if err := c.mediaAppendChunk(ctx, id, i, data[off:end]); err != nil {
			return err
		}
	}
	return nil
}

func (c *client) mediaAppendChunk(ctx context.Context, id string, idx int, chunk []byte) error {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, f := range [][2]string{{"command", "APPEND"}, {"media_id", id}, {"segment_index", strconv.Itoa(idx)}} {
		if err := w.WriteField(f[0], f[1]); err != nil {
			return fmt.Errorf("writing append field %s: %w", f[0], err)
		}
	}
	fw, err := w.CreateFormFile("media", "blob")
	if err != nil {
		return fmt.Errorf("building append form: %w", err)
	}
	if _, err := fw.Write(chunk); err != nil {
		return fmt.Errorf("writing append chunk: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("closing append form: %w", err)
	}
	_, err = c.doJSON(ctx, http.MethodPost, mediaUploadURL, bytes.NewReader(buf.Bytes()), w.FormDataContentType())
	return err
}

func (c *client) mediaFinalize(ctx context.Context, id string) ([]byte, procInfo, error) {
	form := url.Values{}
	form.Set("command", "FINALIZE")
	form.Set("media_id", id)
	raw, err := c.doJSON(ctx, http.MethodPost, mediaUploadURL, strings.NewReader(form.Encode()), formContentType)
	if err != nil {
		return raw, procInfo{}, err
	}
	info, err := decodeProcInfo(raw)
	return raw, info, err
}

func (c *client) mediaAwait(ctx context.Context, id string, info procInfo) error {
	for range maxStatusPolls {
		switch info.State {
		case mediaStateSucceeded:
			return nil
		case mediaStateFailed:
			return fmt.Errorf("media %s: %w", id, ErrMediaProcessing)
		}
		if err := waitCtx(ctx, info.CheckAfterSecs); err != nil {
			return err
		}
		next, err := c.mediaStatus(ctx, id)
		if err != nil {
			return err
		}
		info = next
	}
	return fmt.Errorf("media %s not ready after %d polls: %w", id, maxStatusPolls, ErrMediaProcessing)
}

func (c *client) mediaStatus(ctx context.Context, id string) (procInfo, error) {
	q := url.Values{}
	q.Set("command", "STATUS")
	q.Set("media_id", id)
	raw, err := c.doJSON(ctx, http.MethodGet, mediaUploadURL+"?"+q.Encode(), nil, "")
	if err != nil {
		return procInfo{}, err
	}
	return decodeProcInfo(raw)
}

func waitCtx(ctx context.Context, secs int) error {
	if secs <= 0 {
		secs = 1
	}
	t := time.NewTimer(time.Duration(secs) * time.Second)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("waiting for media processing: %w", ctx.Err())
	case <-t.C:
		return nil
	}
}

func decodeMediaID(raw []byte) (string, error) {
	var out struct {
		MediaIDString string `json:"media_id_string"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("decoding media id: %w", err)
	}
	if out.MediaIDString == "" {
		return "", fmt.Errorf("missing media_id_string: %w", ErrInvalidMedia)
	}
	return out.MediaIDString, nil
}

func decodeProcInfo(raw []byte) (procInfo, error) {
	var out struct {
		ProcessingInfo procInfo `json:"processing_info"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return procInfo{}, fmt.Errorf("decoding processing info: %w", err)
	}
	return out.ProcessingInfo, nil
}

func validMediaPath(path string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("empty media path: %w", ErrInvalidMedia)
	}
	fi, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("stat media: %w", err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("media path is a symlink %q: %w", path, ErrInvalidMedia)
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("media path is not a regular file %q: %w", path, ErrInvalidMedia)
	}
	return nil
}

func detectMediaType(path string, data []byte) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	}
	return strings.SplitN(http.DetectContentType(data), ";", 2)[0]
}

func mediaCategory(mediaType string) string {
	switch mediaType {
	case "image/jpeg", "image/png", "image/webp":
		return "tweet_image"
	case "image/gif":
		return "tweet_gif"
	case "video/mp4":
		return "tweet_video"
	default:
		return ""
	}
}
