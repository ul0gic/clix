package command

import (
	"context"
	"fmt"

	"github.com/ul0gic/clix/internal/api"
)

const usagePost = `usage: clix post [--media id[,id]] "text"
  post a tweet
example: clix post --media 1455952740635586573 "shipping clix"
`

func Post(ctx context.Context, d Deps, args []string) error {
	fs := newFlagSet("post")
	media := fs.String("media", "", "attach uploaded media ids (comma-separated)")
	help, err := parse(fs, usagePost, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	rest := fs.Args()
	switch {
	case len(rest) == 0:
		return fmt.Errorf("post: %w", errMissingArg)
	case len(rest) > 1:
		return fmt.Errorf("post: %w", errTooManyArgs)
	}
	text := rest[0]
	if err := validateText(text); err != nil {
		return fmt.Errorf("post: %w", err)
	}
	ids, err := mediaOpts(*media)
	if err != nil {
		return fmt.Errorf("post --media: %w", err)
	}
	tw, raw, err := d.Client.PostTweet(ctx, text, api.TweetOpts{MediaIDs: ids})
	if err != nil {
		return fmt.Errorf("post: %w", err)
	}
	return render(d, "post", "posted: "+tweetURLBase+tw.ID, raw)
}
