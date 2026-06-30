# clix

`clix` is a single-binary command-line client for the X (Twitter) API. It handles OAuth 1.0a request signing so you can post, reply, delete, like, retweet, upload media, and manage your profile without writing one-off signing scripts. Scope is bounded to the Free API tier's write surface plus the handful of reads Free permits. Paid-tier reads (timeline, search) are out of scope for v1.

## Install

Requires Go 1.26+ (toolchain go1.26.4 or newer).

```
go install github.com/ul0gic/clix@latest
```

This places `clix` on your `$PATH` via `$GOBIN` / `$GOPATH/bin`. No shell installer, no Homebrew, no `curl | sh`.

## Authentication

`clix` uses OAuth 1.0a with a 4-tuple of credentials: API key, API secret, access token, and access secret. Obtain these from the [X Developer Portal](https://developer.x.com) under your app's "Keys and Tokens" tab.

### Credential sources (in precedence order)

**1. Environment variables**

```
export CLIX_API_KEY="..."
export CLIX_API_SECRET="..."
export CLIX_ACCESS_TOKEN="..."
export CLIX_ACCESS_SECRET="..."
```

If all four are set, the config file is not read.

**2. Config file**

`~/.config/clix/config.toml` (or `$XDG_CONFIG_HOME/clix/config.toml`):

```toml
api_key       = "your-api-key"
api_secret    = "your-api-secret"
access_token  = "your-access-token"
access_secret = "your-access-secret"

# optional — set to "json" to make --json the default
default_output = "line"
```

The config file must be `chmod 0600`. `clix` refuses to read it if the file is group- or world-readable. It warns to stderr if permissions are set looser than `0600` in other ways (e.g. execute bits set). Create the file with:

```
install -m 0600 /dev/null ~/.config/clix/config.toml
# then edit it with your editor
```

Credentials are never accepted as CLI flags — that would expose them in `ps` output.

### Verify your credentials

```
$ clix auth verify
authenticated as @yourhandle (id 123456789)
```

## Commands

### post

Post a tweet.

```
$ clix post "shipping clix"
posted: https://x.com/i/web/status/1455952740635586573
```

With media (run `clix media upload` first to get the `media_id`):

```
$ clix post --media 1455952740635586573 "diagram attached"
posted: https://x.com/i/web/status/1455952740635586574
```

### reply

Reply to a tweet.

```
$ clix reply 1455952740635586573 "great thread"
replied: https://x.com/i/web/status/1455952740635586575
```

Accepts `--media id[,id]` same as `post`.

### thread

Post a self-thread: each argument becomes a tweet that replies to the previous one.

```
$ clix thread "1/ first point" "2/ second point" "3/ conclusion"
thread posted: 3 tweets, root https://x.com/i/web/status/1455952740635586576
```

### delete

Delete a tweet. Irreversible — prompts for confirmation unless `--yes` or `--dry-run` is set.

```
$ clix delete 1455952740635586573
delete 1455952740635586573 — irreversible. Continue? [y/N]: y
deleted: 1455952740635586573
```

### like / unlike

```
$ clix like 1455952740635586573
liked: 1455952740635586573

$ clix unlike 1455952740635586573
unlike 1455952740635586573 — irreversible. Continue? [y/N]: y
unliked: 1455952740635586573
```

`unlike` prompts for confirmation; `like` does not.

### rt / unrt

```
$ clix rt 1455952740635586573
retweeted: 1455952740635586573

$ clix unrt 1455952740635586573
unrt 1455952740635586573 — irreversible. Continue? [y/N]: y
unretweeted: 1455952740635586573
```

`unrt` prompts for confirmation; `rt` does not.

### media upload

Upload a media file and print its `media_id`. Pass that ID to `post` or `reply` via `--media`.

```
$ clix media upload ./diagram.png
media_id: 1455952740635586573

$ clix post --media 1455952740635586573 "here is the diagram"
posted: https://x.com/i/web/status/1455952740635586574
```

Multiple IDs are comma-separated: `--media 111,222,333`.

Supported formats and upload method:

| Format | Category | Upload method |
|--------|----------|---------------|
| JPEG / PNG / WebP ≤ 5 MB | image | simple (single POST) |
| JPEG / PNG / WebP > 5 MB | image | chunked (INIT → APPEND → FINALIZE) |
| GIF | gif | chunked |
| MP4 | video | chunked |

> **Note:** GIF and MP4 chunked upload is implemented but has not been verified end-to-end against the live API. Treat GIF and video upload as experimental in this release.

### profile get

Print the authenticated account's profile fields.

```
$ clix profile get
name: Your Name
bio: building things in the terminal
url: https://example.com
location: the terminal
```

### profile set

Update one or more profile fields. Only the flags you pass are changed.

```
$ clix profile set --bio "building clix" --location "the terminal"
profile updated
```

Available flags: `--bio`, `--url`, `--name`, `--location`. At least one must be provided.

### whoami

Print the authenticated account's handle, display name, and ID.

```
$ clix whoami
@yourhandle (Your Name) id=123456789
```

### auth verify

Verify the credential 4-tuple by calling the API and printing the resolved handle.

```
$ clix auth verify
authenticated as @yourhandle (id 123456789)
```

## Global flags

These flags are parsed before the subcommand and apply to all commands.

| Flag | Effect |
|------|--------|
| `--json` | Write the raw API JSON response to stdout instead of the default compact line. Suitable for piping into `jq`. Can be made the default via `default_output = "json"` in config. |
| `--dry-run` | Sign the request and print it to stderr; send nothing. Skips the confirmation prompt on destructive operations (`delete`, `unlike`, `unrt`). |
| `--yes`, `-y` | Skip the confirmation prompt on destructive operations without needing a tty. |
| `-q`, `--quiet` | Suppress non-error output to stdout. |
| `-v`, `--verbose` | Print extra diagnostics to stderr, including the raw API error body on failures. |
| `--version` | Print the binary version and exit. |
| `--help`, `-h` | Print the top-level usage and exit. Each subcommand also accepts `-h` for its own usage. |

**Pipe safety:** result data goes to stdout; all diagnostics, warnings, and dry-run output go to stderr. Exit code is 0 on success, 1 on error, 2 on usage error.

## Supported API tiers

`clix` targets the **X Free tier**: all write endpoints (post, reply, delete, like, unlike, retweet, unretweet, media upload, profile update) plus the Free-tier reads (`GET /2/users/me`).

Paid-tier read endpoints (timeline, search, user lookup by handle) are explicitly out of scope for v1.

## What clix does not do

- No scraping. No cookie auth, no GraphQL backchannel — official API only.
- No automation or scheduling. It runs a command and exits.
- No TUI. Plain commands with scriptable output.
- No telemetry. `clix` makes exactly the API calls you invoked, nothing else.
- No secrets in flags. Credentials are never accepted on the command line.

## License

MIT. See `LICENSE` (file pending).
