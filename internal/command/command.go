package command

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ul0gic/clix/internal/api"
	"github.com/ul0gic/clix/internal/output"
)

type Deps struct {
	Client    api.Client
	Render    output.Renderer
	AssumeYes bool
	Verbose   bool
	DryRun    bool
}

const tweetURLBase = "https://x.com/i/web/status/"

var usageOut io.Writer = os.Stdout

type tweetAction func(ctx context.Context, tweetID string) ([]byte, error)

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func parse(fs *flag.FlagSet, usage string, args []string) (bool, error) {
	err := fs.Parse(args)
	if err == nil {
		return false, nil
	}
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(usageOut, usage)
		return true, nil
	}
	return false, fmt.Errorf("%s: %w", fs.Name(), err)
}

func wantTweetID(name string, args []string) (string, error) {
	switch {
	case len(args) == 0:
		return "", fmt.Errorf("%s: %w", name, errMissingArg)
	case len(args) > 1:
		return "", fmt.Errorf("%s: %w", name, errTooManyArgs)
	}
	if err := validateTweetID(args[0]); err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return args[0], nil
}

func confirmDestructive(d Deps, name, target string) error {
	prompt := fmt.Sprintf("%s %s — irreversible. Continue? [y/N]: ", name, target)
	ok, err := output.Confirm(prompt, d.AssumeYes, os.Stdin)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if !ok {
		return fmt.Errorf("%s: %w", name, errAborted)
	}
	return nil
}

func render(d Deps, name, line string, raw []byte) error {
	if err := d.Render.Result(line, raw); err != nil {
		return fmt.Errorf("%s: render: %w", name, err)
	}
	return nil
}

func runTweetAction(ctx context.Context, d Deps, name, verb, usage string, args []string, fn tweetAction) error {
	fs := newFlagSet(name)
	help, err := parse(fs, usage, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	id, err := wantTweetID(name, fs.Args())
	if err != nil {
		return err
	}
	raw, err := fn(ctx, id)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return render(d, name, verb+": "+id, raw)
}

func runDestructive(ctx context.Context, d Deps, name, verb, usage string, args []string, fn tweetAction) error {
	fs := newFlagSet(name)
	help, err := parse(fs, usage, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	id, err := wantTweetID(name, fs.Args())
	if err != nil {
		return err
	}
	if !d.DryRun {
		if err := confirmDestructive(d, name, id); err != nil {
			return err
		}
	}
	raw, err := fn(ctx, id)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return render(d, name, verb+": "+id, raw)
}
