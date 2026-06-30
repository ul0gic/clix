package command

import (
	"context"
	"fmt"

	"github.com/ul0gic/clix/internal/api"
)

const usageReply = `usage: clix reply [--media id[,id]] <tweet-id> "text"
  reply to a tweet
example: clix reply 1455952740635586573 "great thread"
`

func Reply(ctx context.Context, d Deps, args []string) error {
	fs := newFlagSet("reply")
	media := fs.String("media", "", "attach uploaded media ids (comma-separated)")
	help, err := parse(fs, usageReply, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	rest := fs.Args()
	switch {
	case len(rest) < 2:
		return fmt.Errorf("reply: %w", errMissingArg)
	case len(rest) > 2:
		return fmt.Errorf("reply: %w", errTooManyArgs)
	}
	id, text := rest[0], rest[1]
	if err := validateTweetID(id); err != nil {
		return fmt.Errorf("reply: %w", err)
	}
	if err := validateText(text); err != nil {
		return fmt.Errorf("reply: %w", err)
	}
	ids, err := mediaOpts(*media)
	if err != nil {
		return fmt.Errorf("reply --media: %w", err)
	}
	tw, raw, err := d.Client.PostTweet(ctx, text, api.TweetOpts{ReplyToID: id, MediaIDs: ids})
	if err != nil {
		return fmt.Errorf("reply: %w", err)
	}
	return render(d, "reply", "replied: "+tweetURLBase+tw.ID, raw)
}
