package command

import "context"

const usageLike = `usage: clix like <tweet-id>
  like a tweet
example: clix like 1455952740635586573
`

const usageUnlike = `usage: clix unlike <tweet-id>
  remove a like (irreversible; requires --yes or a tty confirm)
example: clix unlike 1455952740635586573
`

func Like(ctx context.Context, d Deps, args []string) error {
	return runTweetAction(ctx, d, "like", "liked", usageLike, args, d.Client.Like)
}

func Unlike(ctx context.Context, d Deps, args []string) error {
	return runDestructive(ctx, d, "unlike", "unliked", usageUnlike, args, d.Client.Unlike)
}
