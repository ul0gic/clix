package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/ul0gic/clix/internal/api"
	"github.com/ul0gic/clix/internal/command"
	"github.com/ul0gic/clix/internal/config"
	"github.com/ul0gic/clix/internal/oauth"
	"github.com/ul0gic/clix/internal/output"
)

var version = "dev"

func resolveVersion() string {
	if version != "dev" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return version
}

const requestTimeout = 30 * time.Second

var errUsage = errors.New("usage")

type globals struct {
	json      bool
	dryRun    bool
	assumeYes bool
	quiet     bool
	verbose   bool
}

type handler func(ctx context.Context, d command.Deps, args []string) error

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	g, rest := parseGlobals(args)
	if len(rest) == 0 {
		usage(os.Stderr)
		return 2
	}

	switch rest[0] {
	case "--version", "version":
		fmt.Fprintln(os.Stdout, resolveVersion())
		return 0
	case "--help", "-h", "help":
		usage(os.Stdout)
		return 0
	}

	h, cmdArgs, err := dispatch(rest)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		usage(os.Stderr)
		return 2
	}

	deps, err := build(g)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	if err := h(ctx, deps, cmdArgs); err != nil {
		if errors.Is(err, api.ErrDryRun) {
			return 0
		}
		deps.Render.Error(err)
		return 1
	}
	return 0
}

func parseGlobals(args []string) (globals, []string) {
	var g globals
	rest := make([]string, 0, len(args))
	for _, a := range args {
		switch a {
		case "--json":
			g.json = true
		case "--dry-run":
			g.dryRun = true
		case "--yes", "-y":
			g.assumeYes = true
		case "-q", "--quiet":
			g.quiet = true
		case "-v", "--verbose":
			g.verbose = true
		default:
			rest = append(rest, a)
		}
	}
	return g, rest
}

var flatCommands = map[string]handler{
	"post":   command.Post,
	"reply":  command.Reply,
	"thread": command.Thread,
	"delete": command.Delete,
	"like":   command.Like,
	"unlike": command.Unlike,
	"rt":     command.Retweet,
	"unrt":   command.Unretweet,
	"whoami": command.Whoami,
}

var groupedCommands = map[string]map[string]handler{
	"media":   {"upload": command.MediaUpload},
	"profile": {"get": command.ProfileGet, "set": command.ProfileSet},
	"auth":    {"verify": command.AuthVerify},
}

func dispatch(rest []string) (handler, []string, error) {
	cmd, sub := rest[0], rest[1:]
	if h, ok := flatCommands[cmd]; ok {
		return h, sub, nil
	}
	if group, ok := groupedCommands[cmd]; ok {
		if len(sub) > 0 {
			if h, ok := group[sub[0]]; ok {
				return h, sub[1:], nil
			}
		}
		return nil, nil, fmt.Errorf("%w: clix %s %s", errUsage, cmd, subcommandList(group))
	}
	return nil, nil, fmt.Errorf("%w: unknown command %q", errUsage, cmd)
}

func subcommandList(group map[string]handler) string {
	subs := make([]string, 0, len(group))
	for k := range group {
		subs = append(subs, k)
	}
	sort.Strings(subs)
	return strings.Join(subs, "|")
}

func build(g globals) (command.Deps, error) {
	cfg, err := config.Load()
	if err != nil {
		return command.Deps{}, fmt.Errorf("loading config: %w", err)
	}

	signer := oauth.NewSigner(cfg.APIKey, cfg.APISecret, cfg.AccessToken, cfg.AccessSecret)
	hc := &http.Client{
		Timeout:       requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	client := api.New(hc, signer, api.Options{DryRun: g.dryRun, DryRunOut: os.Stderr})

	format := output.FormatLine
	if g.json || cfg.DefaultOutput == "json" {
		format = output.FormatJSON
	}
	render := output.New(format, g.quiet, g.verbose, os.Stdout, os.Stderr)

	return command.Deps{
		Client:    client,
		Render:    render,
		AssumeYes: g.assumeYes,
		Verbose:   g.verbose,
		DryRun:    g.dryRun,
	}, nil
}

func usage(w io.Writer) {
	fmt.Fprint(w, usageText)
}

const usageText = `clix — command-line client for the X API

usage: clix [--json] [--dry-run] [--yes] [-q|-v] <command> [args]

commands:
  post "text"                 post a tweet
  reply <id> "text"           reply to a tweet
  thread "l1" "l2" ...        post a self-thread
  delete <id>                 delete a tweet
  like|unlike <id>            like/unlike a tweet
  rt|unrt <id>                retweet/unretweet a tweet
  media upload <path>         upload media, print media_id
  profile get                 read your profile
  profile set --bio ...       update your profile
  whoami                      show the authed user
  auth verify                 verify credentials

global flags:
  --json        raw API JSON to stdout
  --dry-run     sign and print the request, send nothing
  --yes, -y     skip confirmation on destructive ops
  -q, --quiet   suppress non-error output
  -v, --verbose extra diagnostics to stderr
  --version     print version
`
