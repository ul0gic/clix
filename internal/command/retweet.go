package command

import "context"

const usageRetweet = `usage: clix rt <tweet-id>
  retweet a tweet
example: clix rt 1455952740635586573
`

const usageUnretweet = `usage: clix unrt <tweet-id>
  undo a retweet (irreversible; requires --yes or a tty confirm)
example: clix unrt 1455952740635586573
`

func Retweet(ctx context.Context, d Deps, args []string) error {
	return runTweetAction(ctx, d, "rt", "retweeted", usageRetweet, args, d.Client.Retweet)
}

func Unretweet(ctx context.Context, d Deps, args []string) error {
	return runDestructive(ctx, d, "unrt", "unretweeted", usageUnretweet, args, d.Client.Unretweet)
}
