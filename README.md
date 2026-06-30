# clix

[![CI](https://github.com/ul0gic/clix/actions/workflows/ci.yml/badge.svg)](https://github.com/ul0gic/clix/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/ul0gic/clix.svg)](https://pkg.go.dev/github.com/ul0gic/clix)
[![Go Version](https://img.shields.io/github/go-mod/go-version/ul0gic/clix)](go.mod)
[![Release](https://img.shields.io/github/v/tag/ul0gic/clix?label=release)](https://github.com/ul0gic/clix/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A single-binary command-line client for the X (Twitter) API. It signs OAuth 1.0a requests for you, so you can post, reply, delete, like, retweet, upload media, and manage your profile without writing one-off signing scripts.

Scope is bounded to the Free API tier write surface plus the reads Free permits. Paid-tier reads (timeline, search) are out of scope.

## Install

Requires Go 1.26 or newer.

```
go install github.com/ul0gic/clix@latest
```

This puts `clix` on your `$PATH` via `$GOBIN` / `$GOPATH/bin`. No shell installer, no Homebrew, no `curl | sh`.

## Authentication

`clix` uses an OAuth 1.0a 4-tuple: API key, API secret, access token, access secret. There are no certificates.

### 1. Get credentials from X

1. Sign up for a free developer account at the [X Developer Portal](https://developer.x.com) and create a Project, then an App inside it.
2. In the App's **User authentication settings**, set App permissions to **Read and write**. A read-only app cannot post, reply, or delete.
3. Open the App's **Keys and Tokens** tab and collect four values:

| Portal label | Maps to |
|--------------|---------|
| API Key (Consumer Key) | `CLIX_API_KEY` |
| API Key Secret (Consumer Secret) | `CLIX_API_SECRET` |
| Access Token | `CLIX_ACCESS_TOKEN` |
| Access Token Secret | `CLIX_ACCESS_SECRET` |

If you changed permissions in step 2 after the access token already existed, regenerate the access token and secret so they carry write access.

### 2. Store them where clix looks

clix reads the environment first, then the config file. Credentials are never accepted as flags, which would expose them in `ps`.

**Environment variables** (all four required; if set, the config file is ignored):

```
export CLIX_API_KEY="..."
export CLIX_API_SECRET="..."
export CLIX_ACCESS_TOKEN="..."
export CLIX_ACCESS_SECRET="..."
```

**Config file** at `~/.config/clix/config.toml` (honors `$XDG_CONFIG_HOME`):

```toml
api_key       = "your-api-key"
api_secret    = "your-api-secret"
access_token  = "your-access-token"
access_secret = "your-access-secret"

# optional: set to "json" to make --json the default
default_output = "line"
```

The file must be mode `0600`. `clix` refuses to read it if it is group- or world-readable, and warns on other loose bits. Create it safely:

```
install -m 0600 /dev/null ~/.config/clix/config.toml
```

Verify the tuple works:

```
$ clix auth verify
authenticated as @yourhandle (id 123456789)
```

## Commands

| Command | Description |
|---------|-------------|
| `clix post "text"` | Post a tweet. Add `--media id[,id]` to attach uploaded media. |
| `clix reply <id> "text"` | Reply to a tweet. Accepts `--media` like `post`. |
| `clix thread "l1" "l2" ...` | Post a self-thread; each line replies to the previous. |
| `clix delete <id>` | Delete a tweet. Prompts to confirm unless `--yes`. |
| `clix like <id>` | Like a tweet. |
| `clix unlike <id>` | Remove a like. Prompts to confirm unless `--yes`. |
| `clix rt <id>` | Retweet a tweet. |
| `clix unrt <id>` | Remove a retweet. Prompts to confirm unless `--yes`. |
| `clix media upload <path>` | Upload media and print its `media_id`. |
| `clix profile get` | Print the authenticated account's profile fields. |
| `clix profile set [flags]` | Update profile fields. Flags: `--bio`, `--url`, `--name`, `--location`. Only the flags passed are changed. |
| `clix whoami` | Print the authenticated handle, display name, and id. |
| `clix auth verify` | Verify credentials and print the resolved handle. |

Every subcommand accepts `-h` for its own usage.

### Examples

```
$ clix post "shipping clix"
posted: https://x.com/i/web/status/1455952740635586573

$ clix media upload ./diagram.png
media_id: 1455952740635586574

$ clix post --media 1455952740635586574 "diagram attached"
posted: https://x.com/i/web/status/1455952740635586575

$ clix post --dry-run "preview only"      # signs and prints the request, sends nothing
$ clix whoami --json | jq .data.username  # raw API JSON to stdout
```

## Global flags

Parsed before the subcommand; apply to all commands.

| Flag | Effect |
|------|--------|
| `--json` | Write the raw API JSON to stdout instead of the compact line. Pipe into `jq`. Set `default_output = "json"` to make it the default. |
| `--dry-run` | Sign the request and print it to stderr, send nothing. Skips the confirmation prompt on destructive commands. |
| `--yes`, `-y` | Skip the confirmation prompt on destructive commands without a tty. |
| `-q`, `--quiet` | Suppress non-error output. |
| `-v`, `--verbose` | Extra diagnostics to stderr, including the raw API error body on failure. |
| `--version` | Print the version and exit. |
| `--help`, `-h` | Print usage and exit. |

Pipe safety: result data goes to stdout, all diagnostics go to stderr. Exit code is 0 on success, 1 on error, 2 on usage error.

## Media formats

| Format | Upload method |
|--------|---------------|
| JPEG / PNG / WebP, 5 MB or smaller | simple (single POST) |
| JPEG / PNG / WebP, larger than 5 MB | chunked |
| GIF | chunked |
| MP4 | chunked |

Chunked upload (large images, GIF, MP4) is implemented but not yet verified end-to-end against the live API. Treat GIF and video upload as experimental.

## Supported tiers

Targets the X Free tier: all write endpoints plus the Free-tier read `GET /2/users/me`. Paid-tier reads (timeline, search, user lookup by handle) are out of scope.

## What clix does not do

- No scraping. Official API only, no cookie auth or GraphQL backchannel.
- No automation or scheduling. It runs a command and exits.
- No TUI. Plain commands, scriptable output.
- No telemetry. It makes exactly the API calls you invoked.
- No secrets in flags. Credentials come from the environment or config file only.

## Bugs

Open an issue. This tool is small and feature-complete for its scope, so it is not seeking contributions, but a fix for a real bug is welcome.

## License

[MIT](LICENSE).
