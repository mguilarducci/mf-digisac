# Three layers: a thin `cli`, domain packages and a wire client, with hand-written field lists

The CLI is only the interface. It holds no business rule. The code has three layers, and every import points down:

| Layer | Package | Holds |
|---|---|---|
| entry point | `cmd/mf-digisac` (`main.go`) | builds the root command, runs it, prints the error and calls `os.Exit` |
| interface | `cmd/mf-digisac/cli` | cobra commands, flags, rendering, `--fields`, usage errors, `{Code, Message, Hint}` and exit codes, `agent-help` text, `Version` |
| wiring | `internal/app` | builds the client and the domain services from credentials and a debug writer |
| domain | `internal/contact`, `internal/activity`, `internal/user` | the **model** types, the `wire → model` conversion, closed enums, field lists, and every rule between the API call and the model |
| domain | `internal/paging` | the **Page token**, the **Time window** parsing, `Page[T]` and `PageOf`, the one loop that turns a fetched page into a `Page[T]` |
| domain | `internal/enum` | the one `wire → enum` conversion that prints an unknown value as `unknown{<raw>}` |
| domain | `internal/schema` | what every resource's schema is made of: the one field type, `schema.Field[T]`, and the references between resources, `Ref`, `TicketRef`, `MessageRef` and `RefTo` |
| credentials | `internal/auth`, `internal/config` | `auth`: credential rules (env overrides, URL normalization, required fields, token masking); `config`: only the file |
| wire | `internal/digisac` | the HTTP client, the **wire** structs and the error sentinels |

The entry point and the commands live under `cmd/`, as `cmd/entire/main.go` + `cmd/entire/cli` and `cmd/hatchet-cli/main.go` + `cmd/hatchet-cli/cli`. Everything else lives under `internal/`, as entire's `internal/entireclient` ("API clients, authentication, and user directories"): nothing outside this repo can import it.

## The interface: `cmd/mf-digisac/cli`

- Flat, no sub-packages, one file per noun with all its verbs (`contacts.go`, `messages.go`, `auth.go`…), tests beside them in `package cli`, as hatchet's `cmd/hatchet-cli/cli/runs.go`, `crons.go`.
- A command parses its flags, calls the domain through `internal/app`, and renders what comes back. It never sees an HTTP status or a wire struct. Once its flags are checked, every resource command runs the same sequence through one helper, `runWithApp`: read the credentials, build the app, make its one call, print the result.
- It may encode a sequence of calls, as gh's `pkg/cmd/auth/shared/login_flow.go` and crush's `internal/cmd/login.go` do: `auth login` runs `auth.ParseLogin`, then `app.New(creds, debug).Users.Me` to verify the token, then `auth.RecordLogin`.
- Rendering (JSON, the list envelope `{"items", "next_page_token", "since", "until"}`, `--fields`) lives in one `render.go`, as hatchet's `printJSON` and entire's `*_render.go`.
- Usage errors of the interface are built here: an unknown `--fields` name lists the domain's field names, and `--fields` with `--detailed` is refused in the command, as gh's `release download` checks `--clobber` against `--skip-existing`. A flag value never becomes `unknown{}`.
- The domain rules on what a flag holds are not checked here (spec #153): exactly one of `--contact` or `--ticket` with a non-empty id, a `--type` that is a Contact Type and an `--author` that is an AuthorFilter are refused by the domain's `Resolve`, before any request, with a typed error (`*activity.ScopeError`, `*contact.TypeError`, `*activity.AuthorError`), and the cli only words it with the flag the user typed and the domain's `Valid…()`, as it does for the Time window. A flag the domain must tell apart when given empty (`--contact`, `--ticket`, `--type`) reaches it as a pointer, `nil` when not given, so `--ticket=` beside `--contact` is still two scopes. cobra's `MarkFlagsMutuallyExclusive` and `MarkFlagsOneRequired` are not used: their errors are not flag errors, so they bypass the usage-error hook and would not exit `2`.
- `messages download` writes the file here: it joins `--dir` with the name the domain returns, creates the file without overwriting it unless `--clobber` is set (`file_exists` otherwise, found here with `os.IsExist`), copies the content and prints `{path, name, mimetype}`, as gh's `pkg/cmd/release/download` writes through its `destinationWriter`.
- The command reads `DIGISAC_DEBUG=api` and passes `os.Stderr` as the debug writer through `internal/app`, as gh's factory passes `Log: ios.ErrOut` to its HTTP client.
- **Errors** are one type, `{Code, Message, Hint}`, in `cli/errors.go`, as `cmd/entire/cli/errors.go`. One function maps the sentinels of `internal/` to it with `errors.Is`, and the exit code derives from `Code`. A sentinel under `internal/` names no CLI flag (`invalid page token`, `invalid time window`); the mapping words the typed error from its fields with the flag the user typed (`invalid --page-token`, `invalid --since`), after the context that wraps it (see `internal/paging` below). No package under `internal/` knows this type. Only `main` prints the error and calls `os.Exit`, as `cmd/entire/main.go`.
- Exit `4` is only for missing credentials (`auth.ErrNotAuthenticated`), as gh returns `exitAuth` only for its `root.AuthError`. A token the API rejects (`digisac.ErrUnauthorized`) exits `1` with a hint to run `digisac auth login`, as gh prints "Try authenticating with" for an HTTP 401 and exits `1`. `not_found`, `no_file`, `file_exists` and `unexpected_response` are fixed codes; the codes for usage, missing credentials, a rejected token, an API status and a network failure are named by the implementation and listed in `agent-help`.

## The wiring: `internal/app`

`app.New(creds, debug)` builds the `digisac` client and passes it to `contact.NewService`, `activity.NewService` and `user.NewService`, returning `App{Contacts, Activities, Users}`. The command reads the credentials with `auth.Current()` and calls `app.New`. This is crush's `internal/app/app.go` ("Top-level wiring"), which `internal/cmd/root.go` calls as `app.New(...)`.

## The domain: one package per concept

- One package per domain concept, named in the singular: `contact` (**Contact**), `activity` (**Activity**: **Message**, **Comment**, **Event**, and the **Timeline** of them) and `user` (the current **User**). This is crush's `internal/session` and `internal/message`, and entire's `cmd/entire/cli/trail`. A single `model` package was rejected as a meaningless name ("Avoid meaningless package names", go.dev/blog/package-names).
- Each package has crush's shape: an exported `Service` interface, an unexported `service` struct, and `NewService(src Source) Service`, as `message.NewService(q db.Querier) Service`.
- `Source` is the small interface of the client methods the package needs, declared in the package that uses it, as Go Code Review Comments says ("Go interfaces generally belong in the package that uses values of the interface type"). crush's `db.Querier` sits in the producing package only because sqlc generates it.
- The `wire → model` conversion is an unexported method, `fromWire`, as crush's `func (s *service) fromDBItem(item db.Message) (Message, error)`. It does all the normalization.
- Rules between the call and the model live here, never in a command: a `get` whose API answers 200 with an empty body returns `digisac.ErrNotFound`; a missing required field (such as `id`) returns `digisac.ErrUnexpectedResponse`; the Timeline makes one API call per page and classifies each record as a Message, Comment or Event, in the API's order, into `{"kind", "<kind>"}` items (ADR 0004).
- **A record's kind and a list's `where` are two statements of the same rule, side by side in the domain.** A record already in hand (`get`, `messages download`, a Timeline item) is classified by one plain Go function, `activity`'s `kindOf`, with two-valued logic: a record of an Event type is an Event; otherwise one marked `isComment` or of type `comment` is a Comment; otherwise it is a Message. A `type` that is absent or `null` is no Event type, and a flag that is absent or `null` is false, so every record has exactly one kind. A Contact's `type` is `contact`'s `contactType` in the same way: `isMe` gives `self`, else `isGroup` gives `group`, else `isBroadcast` gives `broadcast`, else `individual`. A list sends its noun's `digisac.Where` as the API's where, so pages stay full: `activity`'s `eventRecords`, `commentRecords` and `messageRecords` (with `authorRecords` for `--author`) beside `kindOf`, and `contact`'s `typeWheres` for `--type` beside `contactType`. Nothing in the code evaluates a `where`: the API does. The two statements can disagree only where the API's SQL meets a `null` column, which no comparison keeps: a record whose `type` is `null` is dropped from `NOT IN`, so it is missing from `comments list` and `messages list` though `get` and the Timeline show it; likewise a `null` flag drops a record from a list whose `where` names that flag. This is the API's behaviour, documented rather than hidden: the query's bracket form can't send `IS NULL` (`qs` turns `null` into `''`), so the list's `where` can't close the gap.
- The domain reuses `digisac`'s sentinels for these cases and adds its own only where it finds something new, such as `activity.ErrNoFile`.
- `messages download`: `activity.Service.File(ctx, id)` reads the Message with its `file` include, returns `activity.ErrNoFile` when it has no File, and returns the cleaned public file name (base name only, no `/` or `..`), the mimetype and the content as an `io.ReadCloser`. It never writes to disk.
- **Enums** are `type X string` with constants, as entire's `trail.Type`. An enum that takes a value from outside (a flag or the API's wire value) also has `IsValid()` and `Valid…()`; one the code itself produces, such as `activity.Kind`, has only its constants. `fromWire` converts every API enum with the generic `enum.FromWire[T ~string](raw string, table map[string]T) T`: the table maps the API's raw values (camelCase or numeric codes) to ours, and a raw value missing from it becomes `unknown{<raw>}` (ADR 0002), so that rule lives in one place. A filter and a field that look alike are separate types when their values differ, such as `activity.AuthorFilter` (`contact|user|bot`) and `activity.AuthorKind` (adds `digisac`).
- `internal/paging` holds:
  - the **Page token** `{page, per_page, since, until, filters}`, base64url (ADR 0003), with `Filters map[string]string` filled by each domain package in canonical form, so `paging` imports no package of ours. `activity` puts the noun (`list`: `comments`, `events`, `messages` or `timeline`) in the filters, so a token of one noun given to another is `ErrTokenMismatch`;
  - the **Time window** parsing of `--since`/`--until`, which comes with the first list that has a window (#104);
  - the page size: `--limit` passes through (ADR 0003, amended by spec #153). A `Query`'s `PerPage` is the value given, sent to the API as `perPage` as it is, or `nil`, which sends none so the API's own default applies; the CLI has no default or maximum of its own. The token keeps it, so every page sends the first call's;
  - `Page[T]{Items, Next, Since, Until}`, with `Since` and `Until` as `*time.Time`, `nil` for a `list` without a window (`contacts list`), printed as `null`;
  - `PageOf`, which converts the items of one fetched page in order and sets `Next` by `HasNext`, so every list pages by the same loop.

  It exports `ErrInvalidToken`, `ErrTokenMismatch` (a filter or `--limit` that differs from the token's) and, with the Time window (#104), `ErrInvalidWindow`, all usage errors (exit 2). Each comes typed, so the cli words it from fields and never rewrites its text: an `*InputError{Input, Err, Reason}` names which input was wrong (`InputPageToken`, in domain words), the sentinel, and why, in words that name no flag; a `*LimitMismatchError{Token, Query}` is a token of another page size, `nil` being none; with the Time window (#104), a `*BoundError{Bound, Value}` or `*OrderError{Since, Until}` is a window that can't be used. The cli's `usageSentinels` table maps each to the flag the user typed (`inputFlags`, and `boundFlags` with the window) and keeps the context that wraps it, so the message reads as before: `list contacts: resolve contacts list: invalid --page-token: not a token this CLI made`. `activity`'s `ErrInvalidScope` and `ErrInvalidAuthor` and `contact`'s `ErrInvalidType` are usage errors in the same way: `*ScopeError{Given}` lists the scopes given (none, both, or the one whose id is empty), and `*AuthorError{Value}` and `*TypeError{Value}` hold the value given; the cli maps them through `scopeFlags` and the domain's `Valid…()`.

## The field list

The Concise view, the Detailed view and `--fields` come from one hand-written list per resource, in the domain package beside the model: each entry is the JSON name, whether it is in the Concise view, and a typed getter. Every list is a `[]schema.Field[T]`, the one field type of the tree, built with `schema.Concise` or `schema.Detailed`; the renderer in `cli` reads it as it is, with no copy of the type and no conversion. The renderer in `cli` walks that list in order, so `--fields` validation, the list of valid fields and key order all come from the same place. The field list governs only the top level (the views, `--fields` and key order); a nested value object, such as `service {id, name}` or `block {…}`, is serialized with `json` tags on its model type. A test fails when a field of the model struct is missing from the list. Don't replace it with struct tags and reflection, or with gh's `ExportData` `switch` that falls back to reflection: the list keeps every field checked by the compiler and the key order fixed, at the cost of writing each field twice.

## The wire: `internal/digisac`

- The HTTP client and the **wire** structs, which mirror the Digisac API (camelCase) and are written by hand from the first-party SDK `@ikatec/digisac-api-sdk`. No other package declares them. The wire structs hold no raw copy of the API object.
- `digisac.New(url, token, debug io.Writer)` takes explicit credentials and a debug writer (`nil` turns it off). It imports no package of ours and never reads the environment.
- It has one method per route the spec allows (`GET /me`, `/contacts`, `/contacts/:id`, `/messages`, `/messages/:id`) plus `DownloadFile(ctx, signedURL)`, and no generic "GET any path" method. `DownloadFile` only fetches a URL the API returned for a Message, and never sends the Digisac token to it: the URL carries its own signature, and the token must not reach another host, as gh's HTTP client only adds its token for its own host.
- **An id in a path must be a UUID; an id in a query goes as given.** The one-record routes (`/contacts/:id`, `/messages/:id`, which `messages download` reads too) share one helper that checks the id before any request: every Digisac id is a UUID, and anything else, such as an empty id, a word such as `exists`, or `.`/`..`, could name another route of the API, some of them GETs with side effects. That check, not the encoding, keeps a request on the allowlist of exact routes. An id that is not a UUID is `ErrInvalidID`, which the cli reports as a usage error naming the id. The helper also sends the id through `url.PathEscape`. `--contact` and `--ticket` go only into the query string (`where[contactId]`, `where[ticketId]`), so they are sent as given, with no check of their form; an id that ever goes into a path gets the check.
- One function, as crush's `checkStatus` in `internal/client/errors.go`, turns a non-2xx response into an error. Only outcomes a command acts on get a sentinel ("Statuses that callers act on are wrapped in the matching sentinel"), with the status and message kept:
  - `ErrNotFound` for 404, as `fmt.Errorf("%w: %w", ErrNotFound, err)`;
  - `ErrUnauthorized` for 401;
  - `ErrAPI` for every non-2xx status, including 3xx (the client never follows a redirect), 404 and 401 (which wrap it too), 429 and 5xx, even when its body can't be read;
  - `ErrNetwork` for a request that got no response, or a 2xx response whose body can't be read;
  - `ErrInvalidID` for an id of a one-record route that is not a UUID, refused before any request (see above);
  - `ErrUnexpectedResponse` for a body that doesn't decode.
- **Decoding is lenient.** Unknown API keys are ignored. Only the fields an object can't exist without (such as `id` and the time-window column) are checked, in `fromWire`, and their absence is `digisac.ErrUnexpectedResponse` (`unexpected_response`).
- **Includes are fixed per query** in the client (ADR 0001 amendment).
- **A list's filter comes from the domain** as a `Where` (`Eq`, `In`, `NotIn`), which the client writes as `where[col]`, `where[col][$in][i]` or `where[$or][i]…`; the client knows no kind of record or author, and imports nothing of ours. The client only encodes the `Where` into the query and never evaluates it. A condition names its column by one of `digisac`'s `Column` variables (`ColumnIsComment`, `ColumnType`, `ColumnIsMe`…), never a string, so a misspelt column does not compile. `contacts list` takes only conditions that all hold (`[]Cond`), since its `--search` is the query's `$or`.
- **The raw API object never reaches stdout.** With a debug writer, the client writes each request and response body to it, outside the output contract, with the header as `Authorization: Bearer ***` and any copy of the token in a response body as `***`. An API error message reaches stderr with its control characters escaped. This is not `auth`'s token masking for `auth status`, so `digisac` needs no import of `auth`.

## Imports

Only these edges between our packages are allowed, and `depguard` in `.golangci.yaml` enforces them, so `mise run check` fails on any other:

| Package | May import |
|---|---|
| `cmd/mf-digisac` | `cli` |
| `cmd/mf-digisac/cli` | `app`, `auth`, `contact`, `activity`, `user`, `paging`, `schema`, `digisac` (its error sentinels only) |
| `internal/app` | `auth` (its `Credentials`), `digisac`, `contact`, `activity`, `user` |
| `internal/contact`, `internal/activity` | `digisac`, `paging`, `enum`, `schema` |
| `internal/user` | `digisac`, `schema` |
| `internal/auth` | `config` |
| `internal/digisac`, `internal/paging`, `internal/enum`, `internal/schema`, `internal/config` | none |
| `internal/testutil` | none; only `_test.go` files may import it |

`depguard` checks packages, not symbols, so "a command never uses a wire struct" is checked in review.

## Tests

- Domain packages are tested with the real `digisac` client against a local `httptest.Server` serving wire JSON fixtures, as crush tests `session.NewService` against a real database. Commands are tested end to end against the same kind of server, checking only stdout, stderr and the exit code; they don't retest domain rules.
- No test ever calls the live API. Every test that builds a client or runs a command sets `XDG_CONFIG_HOME` to `t.TempDir()` and `DIGISAC_URL`/`DIGISAC_TOKEN` to the test server, so it never reads the saved login or the shell's environment. A `TestMain` in every package that does HTTP replaces `http.DefaultTransport` with one that refuses any host but `127.0.0.1`, so a test that tries to leave the machine fails.
- The fake server, the transport guard and the small value helpers every domain's tests share (`Ptr`, `At`, `Dump`) live in `internal/testutil`, as entire's `cmd/entire/cli/testutil`.

A concept shared by several packages is declared once, in the lowest package that every user may import: the field type and the references in `schema`, the list-page loop in `paging`, the test helpers in `testutil`. A second copy, joined to the first by a conversion, is not allowed.

Full decision: [Decide the code architecture](https://github.com/mguilarducci/mf-digisac/issues/66), revised during [spec #97](https://github.com/mguilarducci/mf-digisac/issues/97).

## Considered Options

- **Everything in one flat `cli` package, with the model and `wire → model` in each noun file (this ADR's first version, after entire's `trail_json.go`):** rejected. Our conversion carries rules (closed enums, nothing dropped, `not_found` on an empty 200, the Timeline), and the CLI holds no business rule. entire's `toTrailResourceJSON` only copies fields.
- **No domain layer, because "the model type already is the CLI's domain" (this ADR's first version):** rejected for the same reason.
- **The client under `cmd/mf-digisac/cli/api`, as entire's `cmd/entire/cli/api`:** rejected. entire then imports `cmd/` from `internal/` (`internal/coreapi/client.go` imports `cmd/entire/cli/api` and `cmd/entire/cli/auth`); hatchet keeps its client in `pkg/client`, with no import back into `cmd/`.
- **The client returns a raw `HTTPError` and commands check the status (gh's `api.HTTPError`, entire's `IsHTTPErrorStatus`, hatchet's `resp.StatusCode()`):** rejected. The command would interpret HTTP. crush's client turns statuses into sentinels.
- **One shared errors package with a `Kind` (Upspin's `errors.Kind`):** rejected. None of gh, entire, hatchet or crush has one; each sentinel lives in the package that produces it, as `sql.ErrNoRows` and `fs.ErrNotExist`.
- **Inverting the dependency so the domain never sees wire structs (`digisac` implementing domain-owned types):** rejected. Digisac is the only source, the conversion changes with the wire either way, and the inversion would split it in two. crush's domain reads `db.Message` the same way. This is a deliberate departure from the Dependency Inversion Principle.
- **One sentinel per status class (`ErrUnavailable` for 5xx):** rejected. No command treats 5xx apart from other API statuses, and crush wraps only the statuses its callers act on.
- **Each domain package converting its own enums:** rejected. The `unknown{<raw>}` rule of ADR 0002 would be copied into every enum; `internal/enum` keeps it in one place.
- **The client reads `DIGISAC_DEBUG` and writes to `os.Stderr` itself:** rejected. The client would do interface I/O; the command passes the writer, as gh's factory passes `ios.ErrOut`.
- **Commands build the client (hatchet's `clientFromCmd`):** rejected in favour of crush's `internal/app`, so a command never calls `digisac.New`.
- **A package per command (gh's `pkg/cmd/<noun>/<verb>`):** rejected. It pays off at gh's size, not at six nouns.
- **Struct tags (`view:"concise"`) plus reflection, or gh's `ExportData`:** rejected in favour of the hand-written list, for compiler checks and key order.
- **Two structs per resource (Concise embedded in Detailed, like entire's `compactSearchHit`):** rejected because `--fields` would still need a field list.
- **Strict decoding (`DisallowUnknownFields`):** rejected. Every new API field would break the CLI; entire decodes API data leniently too.
