package command

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

const maxIDLen = 19

var (
	errMissingArg     = errors.New("missing required argument")
	errTooManyArgs    = errors.New("too many arguments")
	errInvalidTweetID = errors.New("invalid tweet id: expected digits")
	errInvalidMediaID = errors.New("invalid media id: expected digits")
	errEmptyText      = errors.New("text must not be empty")
	errEmptyPath      = errors.New("media path must not be empty")
	errSymlinkPath    = errors.New("refusing to upload a symlinked media path")
	errNotRegular     = errors.New("media path is not a regular file")
	errNoProfileField = errors.New("set at least one of --bio/--url/--name/--location")
	errAborted        = errors.New("aborted")
)

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func validateTweetID(id string) error {
	if !allDigits(id) || len(id) > maxIDLen {
		return errInvalidTweetID
	}
	return nil
}

func validateText(text string) error {
	if strings.TrimSpace(text) == "" {
		return errEmptyText
	}
	return nil
}

func parseMediaIDs(s string) ([]string, error) {
	parts := strings.Split(s, ",")
	ids := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if !allDigits(p) || len(p) > maxIDLen {
			return nil, errInvalidMediaID
		}
		ids = append(ids, p)
	}
	return ids, nil
}

func mediaOpts(media string) ([]string, error) {
	if media == "" {
		return nil, nil
	}
	return parseMediaIDs(media)
}

func validateMediaPath(path string) error {
	if path == "" {
		return errEmptyPath
	}
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("stat media path: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errSymlinkPath
	}
	if !info.Mode().IsRegular() {
		return errNotRegular
	}
	return nil
}
