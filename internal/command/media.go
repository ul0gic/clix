package command

import (
	"context"
	"fmt"
)

const usageMediaUpload = `usage: clix media upload <path>
  upload an image and print its media_id (attach with post/reply --media)
example: clix media upload ./diagram.png
`

func MediaUpload(ctx context.Context, d Deps, args []string) error {
	fs := newFlagSet("media upload")
	help, err := parse(fs, usageMediaUpload, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	rest := fs.Args()
	switch {
	case len(rest) == 0:
		return fmt.Errorf("media upload: %w", errMissingArg)
	case len(rest) > 1:
		return fmt.Errorf("media upload: %w", errTooManyArgs)
	}
	path := rest[0]
	if err := validateMediaPath(path); err != nil {
		return fmt.Errorf("media upload: %w", err)
	}
	id, raw, err := d.Client.UploadMedia(ctx, path)
	if err != nil {
		return fmt.Errorf("media upload: %w", err)
	}
	return render(d, "media upload", "media_id: "+id, raw)
}
