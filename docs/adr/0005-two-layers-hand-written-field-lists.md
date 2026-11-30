# Two type layers, hand-written field lists, one flat `cli` package

The code follows entire's layout and has two type layers. The CLI is the interface, and it lives under `cmd/`, never under `internal/`: `cmd/mf-digisac/main.go`, and `cmd/mf-digisac/cli` for everything else, as `cmd/entire/main.go` and `cmd/entire/cli`. `cmd/mf-digisac/cli/api` is the HTTP client and the **wire** structs, which mirror the Digisac API (camelCase) and are written by hand from the first-party SDK `@ikatec/digisac-api-sdk`, as `cmd/entire/cli/api`; it never imports `cli`. Auth and config sit beside it, as `cmd/entire/cli/auth` and `cmd/entire/cli/settings`. `cmd/mf-digisac/cli` is flat, with one file per noun (`contacts.go`, `messages.go`, `timeline.go`…). Each noun file holds its cobra commands, its **model** type (the CLI-owned schema of ADR 0002), the pure `wire → model` function that does all the normalization, and the noun's **field list**. The shared pieces (renderer, list envelope, errors, page token) sit next to them. This follows entire (`cmd/entire/cli` with `*_cmd.go` per noun, a hand-written `cli/api` client, and output types in `trail_json.go` kept apart from the wire structs) and hatchet (`cli/runs.go`, `cli/crons.go`…). There is no third "domain" layer, because the model type already is the CLI's domain.

The Concise view, the Detailed view and `--fields` come from one hand-written list per resource: each entry is the JSON name, whether it is in the Concise view, and a typed getter. The renderer walks that list in order, so `--fields` validation, the list of valid fields and key order all come from the same place. A test fails when a field of the model struct is missing from the list. Don't replace it with struct tags and reflection, or with gh's `ExportData` `switch` that falls back to reflection: the list keeps every field checked by the compiler and the key order fixed, at the cost of writing each field twice.

The other rules:

- **Decoding is lenient.** Unknown API keys are ignored. Only the fields an object can't exist without (such as `id` and the time-window column) are checked, in the mapping, and their absence is `unexpected_response`.
- **Includes are fixed per query** in the client (ADR 0001 amendment).
- **Enums** are `type X string` with constants. One generic `parseEnum` turns an unknown raw value into `unknown{<raw>}`, so the rule lives in one place.
- **The raw API object never reaches stdout.** `DIGISAC_DEBUG=api` writes each request (token masked) and response body to stderr, outside the output contract.
- **Errors** are one type, `{Code, Message, Hint}`, in `cli/errors.go` (as `cmd/entire/cli/errors.go`). The exit code derives from `Code`. The client knows nothing of it: it returns its own `HTTPError` for a non-2xx status and wraps network failures, as `cmd/entire/cli/api/client.go` (`HTTPError`, `IsHTTPErrorStatus`). `cli` maps those to codes in one place. Only `main` prints the error and calls `os.Exit`.
- **Tests** run each command against an `httptest.Server` with JSON fixtures in `testdata/`, built from the SDK's types, as entire's command tests do. They never call the live API.

Full decision: [Decide the code architecture](https://github.com/mguilarducci/mf-digisac/issues/66).

## Considered Options

- **A package per command (gh's `pkg/cmd/<noun>/<verb>`):** rejected. It pays off at gh's size, not at six nouns.
- **A separate domain layer between wire and output (entire's `trail.Metadata`):** rejected. entire needs it because the same record is also stored locally; we have one consumer.
- **Struct tags (`view:"concise"`) plus reflection, or gh's `ExportData`:** rejected in favour of the hand-written list, for compiler checks and key order.
- **Two structs per resource (Concise embedded in Detailed, like entire's `compactSearchHit`):** rejected because `--fields` would still need a field list.
- **Strict decoding (`DisallowUnknownFields`):** rejected. Every new API field would break the CLI; entire decodes API data leniently too.
