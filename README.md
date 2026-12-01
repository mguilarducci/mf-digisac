# mf-digisac

[mf](https://github.com/mguilarducci/mf-cli) plugin for the Digisac API. Runs as `mf digisac`, or standalone as `mf-digisac`.

API reference: [Digisac API docs (Postman)](https://documenter.getpostman.com/view/24605757/2sA3BhfaDg).

## Install

```sh
# mf itself
curl -fsSL https://raw.githubusercontent.com/mguilarducci/mf-cli/main/scripts/install.sh | bash

# this plugin: downloads the release, verifies its checksum, runs `mf plugin install`
curl -fsSL https://raw.githubusercontent.com/mguilarducci/mf-digisac/main/scripts/get-digisac.sh | bash

# or, with mf already installed
mf plugin install digisac
```

From a checkout: `mise run install`.

## Use

Every command prints JSON on stdout, except `agent-help`, which prints text
unless you pass `--json`, so scripts call `agent-help --json`. A failure
prints one JSON error line on stderr and exits non-zero (`2` usage, `4` no
credentials, `1` otherwise).
The examples run the standalone `mf-digisac`; through mf, run `mf digisac`
instead.

| Command | What it does | Example |
|---|---|---|
| `agent-help` | How to use this CLI, for AI agents: every command, its flags, output and error codes | `mf-digisac agent-help messages list` |
| `auth login` | Save the Digisac URL and API token, after checking the token | `mf-digisac auth login --url https://acme.digisac.io/api/v1` |
| `auth status` | Show the URL, the current User and the masked token | `mf-digisac auth status` |
| `auth logout` | Remove the saved credentials | `mf-digisac auth logout` |
| `contacts list` | List the Contacts of the Account, one page per call | `mf-digisac contacts list --type individual --search maria` |
| `contacts get` | Print one Contact, with tags and custom fields in `--detailed` | `mf-digisac contacts get <id> --detailed` |
| `messages list` | List a Contact's or a Ticket's Messages in a time window | `mf-digisac messages list --contact <id> --since 7d --author contact` |
| `messages get` | Print one Message with its reactions | `mf-digisac messages get <id>` |
| `messages download` | Save a Message's File into a directory | `mf-digisac messages download <id> --dir ./files` |
| `comments list` | List a Contact's or a Ticket's internal Comments | `mf-digisac comments list --ticket <id> --since 2026-11-01` |
| `comments get` | Print one Comment | `mf-digisac comments get <id>` |
| `events list` | List a Contact's or a Ticket's Events (Ticket opened, moved, closed…) | `mf-digisac events list --ticket <id> --since 7d` |
| `events get` | Print one Event | `mf-digisac events get <id>` |
| `timeline list` | List every Message, Comment and Event of a Contact or a Ticket in time order | `mf-digisac timeline list --contact <id>` |
| `version` | Print the plugin version | `mf-digisac version` |

A `list` prints `{items, next_page_token, since, until}`: repeat the same call
with `--page-token <next_page_token>` for the next page. `--detailed` prints
every field and `--fields a,b` picks some. `mf-digisac <command> --help` has
the details.

Credentials come from `mf-digisac auth login` or the `DIGISAC_URL` / `DIGISAC_TOKEN` env vars.
`DIGISAC_DEBUG=api` writes each API request (token masked) and response body to stderr.

## Release

Same flow as [mf-cli](https://github.com/mguilarducci/mf-cli):

1. `mise run release vX.Y.Z` tags and pushes.
2. `.github/workflows/release.yml` runs GoReleaser and publishes the GitHub
   release, with notes GitHub generates from the PRs merged since the last tag.

`mise run release:snapshot` builds the same archives locally under `dist/`.
