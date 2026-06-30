package command

import (
	"bytes"
	"context"
	"fmt"

	"github.com/ul0gic/clix/internal/api"
)

const usageThread = `usage: clix thread "line 1" "line 2" ...
  post a self-thread; each line replies to the previous
example: clix thread "1/ a point" "2/ another" "3/ the conclusion"
`

func Thread(ctx context.Context, d Deps, args []string) error {
	fs := newFlagSet("thread")
	help, err := parse(fs, usageThread, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	lines := fs.Args()
	if len(lines) == 0 {
		return fmt.Errorf("thread: %w", errMissingArg)
	}
	for _, l := range lines {
		if err := validateText(l); err != nil {
			return fmt.Errorf("thread: %w", err)
		}
	}
	rootID, raw, err := postThread(ctx, d, lines)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("thread posted: %d tweets, root %s%s", len(lines), tweetURLBase, rootID)
	return render(d, "thread", line, raw)
}

func postThread(ctx context.Context, d Deps, lines []string) (string, []byte, error) {
	var prevID, rootID string
	raws := make([][]byte, 0, len(lines))
	for _, l := range lines {
		tw, raw, err := d.Client.PostTweet(ctx, l, api.TweetOpts{ReplyToID: prevID})
		if err != nil {
			return "", nil, fmt.Errorf("thread: %w", err)
		}
		raws = append(raws, raw)
		prevID = tw.ID
		if rootID == "" {
			rootID = tw.ID
		}
	}
	combined := append([]byte{'['}, bytes.Join(raws, []byte{','})...)
	combined = append(combined, ']')
	return rootID, combined, nil
}
