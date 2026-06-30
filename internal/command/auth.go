package command

import (
	"context"
	"fmt"
)

const usageAuthVerify = `usage: clix auth verify
  verify credentials and print the resolved handle
example: clix auth verify
`

func AuthVerify(ctx context.Context, d Deps, args []string) error {
	fs := newFlagSet("auth verify")
	help, err := parse(fs, usageAuthVerify, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	if len(fs.Args()) > 0 {
		return fmt.Errorf("auth verify: %w", errTooManyArgs)
	}
	u, raw, err := d.Client.Me(ctx)
	if err != nil {
		return fmt.Errorf("auth verify: %w", err)
	}
	return render(d, "auth verify", fmt.Sprintf("authenticated as @%s (id %s)", u.Username, u.ID), raw)
}
