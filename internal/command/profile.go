package command

import (
	"context"
	"flag"
	"fmt"

	"github.com/ul0gic/clix/internal/api"
)

const usageProfileGet = `usage: clix profile get
  show the authenticated account's profile
example: clix profile get
`

const usageProfileSet = `usage: clix profile set [--bio ...] [--url ...] [--name ...] [--location ...]
  update profile fields; only the flags you pass are changed
example: clix profile set --bio "building clix" --location "the terminal"
`

func ProfileGet(ctx context.Context, d Deps, args []string) error {
	fs := newFlagSet("profile get")
	help, err := parse(fs, usageProfileGet, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	if len(fs.Args()) > 0 {
		return fmt.Errorf("profile get: %w", errTooManyArgs)
	}
	p, raw, err := d.Client.GetProfile(ctx)
	if err != nil {
		return fmt.Errorf("profile get: %w", err)
	}
	line := fmt.Sprintf("name: %s\nbio: %s\nurl: %s\nlocation: %s", p.Name, p.Bio, p.URL, p.Location)
	return render(d, "profile get", line, raw)
}

func ProfileSet(ctx context.Context, d Deps, args []string) error {
	fs := newFlagSet("profile set")
	bio := fs.String("bio", "", "set bio/description")
	url := fs.String("url", "", "set profile url")
	name := fs.String("name", "", "set display name")
	loc := fs.String("location", "", "set location")
	help, err := parse(fs, usageProfileSet, args)
	if err != nil {
		return err
	}
	if help {
		return nil
	}
	if len(fs.Args()) > 0 {
		return fmt.Errorf("profile set: %w", errTooManyArgs)
	}
	upd := profileUpdate(fs, bio, url, name, loc)
	if upd.Bio == nil && upd.URL == nil && upd.Name == nil && upd.Location == nil {
		return fmt.Errorf("profile set: %w", errNoProfileField)
	}
	raw, err := d.Client.SetProfile(ctx, upd)
	if err != nil {
		return fmt.Errorf("profile set: %w", err)
	}
	return render(d, "profile set", "profile updated", raw)
}

func profileUpdate(fs *flag.FlagSet, bio, url, name, loc *string) api.ProfileUpdate {
	var upd api.ProfileUpdate
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "bio":
			upd.Bio = bio
		case "url":
			upd.URL = url
		case "name":
			upd.Name = name
		case "location":
			upd.Location = loc
		}
	})
	return upd
}
