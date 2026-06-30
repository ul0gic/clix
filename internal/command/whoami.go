package command

import (
	"context"
	"fmt"
)

const usageWhoami = `usage: clix whoami
  print the authenticated account
example: clix whoami
`

func Whoami(ctx context.Context, d Deps, args []string) error {
	fs := newFlagSet("whoami")
	help, err := parse(fs, usageWhoami, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	if len(fs.Args()) > 0 {
		return fmt.Errorf("whoami: %w", errTooManyArgs)
	}
	u, raw, err := d.Client.Me(ctx)
	if err != nil {
		return fmt.Errorf("whoami: %w", err)
	}
	return render(d, "whoami", fmt.Sprintf("@%s (%s) id=%s", u.Username, u.Name, u.ID), raw)
}
