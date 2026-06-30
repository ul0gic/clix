package command

import (
	"context"
	"errors"

	"github.com/ul0gic/clix/internal/api"
	"github.com/ul0gic/clix/internal/output"
)

type Deps struct {
	Client    api.Client
	Render    output.Renderer
	AssumeYes bool
	Verbose   bool
}

var errNotImplemented = errors.New("not implemented")

func Post(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func Reply(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func Thread(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func Delete(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func Like(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func Unlike(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func Retweet(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func Unretweet(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func MediaUpload(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func ProfileGet(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func ProfileSet(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func Whoami(ctx context.Context, d Deps, args []string) error { return errNotImplemented }

func AuthVerify(ctx context.Context, d Deps, args []string) error { return errNotImplemented }
