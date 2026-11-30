# Three layers: a thin `cli`, domain packages and a wire client, with hand-written field lists

The CLI is only the interface. It holds no business rule. The code has three layers, and every import points down:

| Layer | Package | Holds |
|---|---|---|
| entry point | `cmd/mf-digisac` (`main.go`) | builds the root command, runs it, prints the error and calls `os.Exit` |
| interface | `cmd/mf-digisac/cli` | cobra commands, flags, rendering, `--fields`, usage errors, `{Code, Message, Hint}` and exit codes, `agent-help` text, `Version` |
| wiring | `internal/app` | builds the client and the domain services from credentials |
| domain | `internal/contact`, `internal/activity`, `internal/user` | the **model** types, the `wire → model` conversion, closed enums, field lists, and every rule between the API call and the model |
| domain | `internal/paging` | the **Page token**, the **Time window** parsing and `Page[T]` |
| credentials | `internal/auth`, `internal/config` | `auth`: credential rules (env overrides, URL normalization, required fields, token masking); `config`: only the file |
| wire | `internal/digisac` | the HTTP client, the **wire** structs and the error sentinels |

The entry point and the commands live under `cmd/`, as `cmd/entire/main.go` + `cmd/entire/cli` and `cmd/hatchet-cli/main.go` + `cmd/hatchet-cli/cli`. Everything else lives under `internal/`, as entire's `internal/entireclient` ("API clients, authentication, and user directories"): nothing outside this repo can import it.

## The interface: `cmd/mf-digisac/cli`

- Flat, no sub-packages, one file per noun with all its verbs (`contacts.go`, `messages.go`, `auth.go`…), tests beside them in `package cli`, as hatchet's `cmd/hatchet-cli/cli/runs.go`, `crons.go`.
- A command parses its flags, calls the domain through `internal/app`, and renders what comes back. It never sees an HTTP status or a wire struct.
- It may encode a sequence of calls, as gh's `pkg/cmd/auth/shared/login_flow.go` and crush's `internal/cmd/login.go` do: `auth login` runs `auth.ParseLogin`, then `app.New(creds).Users.Me` to verify the token, then `auth.RecordLogin`.
- Rendering (JSON, the list envelope `{"items", "next_page_token", "since", "until"}`, `--fields`) lives in one `render.go`, as hatchet's `printJSON` and entire's `*_render.go`.
- Usage errors are built here from what the domain exposes: an enum flag is checked with the domain type's `IsValid()` and the error lists `Valid…()`, as entire's `trail_cmd.go` uses `trail.Type(s).IsValid()`; an unknown `--fields` name lists the domain's field names.
- **Errors** are one type, `{Code, Message, Hint}`, in `cli/errors.go`, as `cmd/entire/cli/errors.go`. One function maps the sentinels of `internal/` (`digisac.ErrNotFound`, `paging.ErrTokenMismatch`, "not authenticated"…) to it, and the exit code derives from `Code`. No package under `internal/` knows this type. Only `main` prints the error and calls `os.Exit`, as `cmd/entire/main.go`.

## The wiring: `internal/app`

`app.New(creds)` builds the `digisac` client and passes it to `contact.NewService`, `activity.NewService` and `user.NewService`, returning `App{Contacts, Activities, Users}`. The command reads the credentials with `auth.Current()` and calls `app.New`. This is crush's `internal/app/app.go` ("Top-level wiring"), which `internal/cmd/root.go` calls as `app.New(...)`.

## The domain: one package per concept

- One package per domain concept, named in the singular: `contact` (**Contact**), `activity` (**Activity**: **Message**, **Comment**, **Event**, and the **Timeline** of them) and `user` (the current **User**). This is crush's `internal/session` and `internal/message`, and entire's `cmd/entire/cli/trail`. A single `model` package was rejected as a meaningless name ("Avoid meaningless package names", go.dev/blog/package-names).
- Each package has crush's shape: an exported `Service` interface, an unexported `service` struct, and `NewService(src Source) Service`, as `message.NewService(q db.Querier) Service`.
- `Source` is the small interface of the client methods the package needs, declared in the package that uses it, as Go Code Review Comments says ("Go interfaces generally belong in the package that uses values of the interface type"). crush's `db.Querier` sits in the producing package only because sqlc generates it.
- The `wire → model` conversion is an unexported method, `fromWire`, as crush's `func (s *service) fromDBItem(item db.Message) (Message, error)`. It does all the normalization.
- Rules between the call and the model live here, never in a command: a `get` whose API answers 200 with an empty body returns `digisac.ErrNotFound`; the Timeline merges Messages, Comments and Events in time order into `{"kind", "<kind>"}` items (ADR 0004).
- **Enums** are `type X string` with constants, `IsValid()` and `Valid…()`, as entire's `trail.Type`. An unknown raw value from the API becomes `unknown{<raw>}`.
- `internal/paging` holds the **Page token** (`{page, per_page, since, until, filters}`, base64url, ADR 0003), the **Time window** parsing of `--since`/`--until`, and `Page[T]{Items, Next, Since, Until}`. It exports `ErrInvalidToken` and `ErrTokenMismatch`, both usage errors (exit 2).

## The field list

The Concise view, the Detailed view and `--fields` come from one hand-written list per resource, in the domain package beside the model: each entry is the JSON name, whether it is in the Concise view, and a typed getter. The renderer in `cli` walks that list in order, so `--fields` validation, the list of valid fields and key order all come from the same place. A test fails when a field of the model struct is missing from the list. Don't replace it with struct tags and reflection, or with gh's `ExportData` `switch` that falls back to reflection: the list keeps every field checked by the compiler and the key order fixed, at the cost of writing each field twice.

## The wire: `internal/digisac`

- The HTTP client and the **wire** structs, which mirror the Digisac API (camelCase) and are written by hand from the first-party SDK `@ikatec/digisac-api-sdk`. No other package declares them. The wire structs hold no raw copy of the API object.
- `digisac.New(url, token)` takes explicit credentials. It imports no package of ours.
- One function, as crush's `checkStatus` in `internal/client/errors.go`, turns a non-2xx response into an error. Statuses a command acts on are wrapped in a sentinel, with the status and message kept: `fmt.Errorf("%w: %w", ErrNotFound, err)` for 404, `ErrUnauthorized` for 401, `ErrUnavailable` for 5xx. Any other status is a plain error with its status and message; network failures are wrapped with `%w`.
- **Decoding is lenient.** Unknown API keys are ignored. Only the fields an object can't exist without (such as `id` and the time-window column) are checked, in `fromWire`, and their absence is `unexpected_response`.
- **Includes are fixed per query** in the client (ADR 0001 amendment).
- **The raw API object never reaches stdout.** `DIGISAC_DEBUG=api` writes each request (token masked) and response body to stderr, outside the output contract.

## Imports

Only these edges between our packages are allowed, and `depguard` in `.golangci.yaml` enforces them, so `mise run check` fails on any other:

| Package | May import |
|---|---|
| `cmd/mf-digisac` | `cli` |
| `cmd/mf-digisac/cli` | `app`, `auth`, `contact`, `activity`, `user`, `paging`, `digisac` (its error sentinels only) |
| `internal/app` | `digisac`, `contact`, `activity`, `user` |
| `internal/contact`, `internal/activity` | `digisac`, `paging` |
| `internal/user` | `digisac` |
| `internal/auth` | `config` |
| `internal/digisac`, `internal/paging`, `internal/config` | none |
| `internal/testutil` | none; only `_test.go` files may import it |

`depguard` checks packages, not symbols, so "a command never uses a wire struct" is checked in review.

## Tests

- Domain packages are tested with the real `digisac` client against a local `httptest.Server` serving wire JSON fixtures, as crush tests `session.NewService` against a real database. Commands are tested end to end against the same kind of server, checking only stdout, stderr and the exit code; they don't retest domain rules.
- No test ever calls the live API. Every test that builds a client or runs a command sets `XDG_CONFIG_HOME` to `t.TempDir()` and `DIGISAC_URL`/`DIGISAC_TOKEN` to the test server, so it never reads the saved login or the shell's environment. A `TestMain` in every package that does HTTP replaces `http.DefaultTransport` with one that refuses any host but `127.0.0.1`, so a test that tries to leave the machine fails.
- The fake server and the transport guard live in `internal/testutil`, as entire's `cmd/entire/cli/testutil`.

Full decision: [Decide the code architecture](https://github.com/mguilarducci/mf-digisac/issues/66), revised during [spec #97](https://github.com/mguilarducci/mf-digisac/issues/97).

## Considered Options

- **Everything in one flat `cli` package, with the model and `wire → model` in each noun file (this ADR's first version, after entire's `trail_json.go`):** rejected. Our conversion carries rules (closed enums, nothing dropped, `not_found` on an empty 200, the Timeline), and the CLI holds no business rule. entire's `toTrailResourceJSON` only copies fields.
- **No domain layer, because "the model type already is the CLI's domain" (this ADR's first version):** rejected for the same reason.
- **The client under `cmd/mf-digisac/cli/api`, as entire's `cmd/entire/cli/api`:** rejected. entire then imports `cmd/` from `internal/` (`internal/coreapi/client.go` imports `cmd/entire/cli/api` and `cmd/entire/cli/auth`); hatchet keeps its client in `pkg/client`, with no import back into `cmd/`.
- **The client returns a raw `HTTPError` and commands check the status (gh's `api.HTTPError`, entire's `IsHTTPErrorStatus`, hatchet's `resp.StatusCode()`):** rejected. The command would interpret HTTP. crush's client turns statuses into sentinels.
- **One shared errors package with a `Kind` (Upspin's `errors.Kind`):** rejected. None of gh, entire, hatchet or crush has one; each sentinel lives in the package that produces it, as `sql.ErrNoRows` and `fs.ErrNotExist`.
- **Inverting the dependency so the domain never sees wire structs (`digisac` implementing domain-owned types):** rejected. Digisac is the only source, the conversion changes with the wire either way, and the inversion would split it in two. crush's domain reads `db.Message` the same way. This is a deliberate departure from the Dependency Inversion Principle.
- **Commands build the client (hatchet's `clientFromCmd`):** rejected in favour of crush's `internal/app`, so a command never calls `digisac.New`.
- **A package per command (gh's `pkg/cmd/<noun>/<verb>`):** rejected. It pays off at gh's size, not at six nouns.
- **Struct tags (`view:"concise"`) plus reflection, or gh's `ExportData`:** rejected in favour of the hand-written list, for compiler checks and key order.
- **Two structs per resource (Concise embedded in Detailed, like entire's `compactSearchHit`):** rejected because `--fields` would still need a field list.
- **Strict decoding (`DisallowUnknownFields`):** rejected. Every new API field would break the CLI; entire decodes API data leniently too.
