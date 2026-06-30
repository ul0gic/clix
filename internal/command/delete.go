package command

import "context"

const usageDelete = `usage: clix delete <tweet-id>
  delete a tweet (irreversible; requires --yes or a tty confirm)
example: clix delete 1455952740635586573
`

func Delete(ctx context.Context, d Deps, args []string) error {
	return runDestructive(ctx, d, "delete", "deleted", usageDelete, args, d.Client.DeleteTweet)
}
