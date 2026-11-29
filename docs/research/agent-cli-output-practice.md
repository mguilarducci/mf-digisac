# Output contract for an agent-first CLI (2025-2026 practice)

Research for the read-only `digisac` CLI, whose primary user is an AI agent
running commands through a non-TTY shell tool (for example Claude Code's Bash
tool), with human table output second.

Researched 2026-11-29. No Digisac API calls were made.

## How to read this

Each claim is tagged:

- **[Standard]**: a published spec or normative guide (RFC, Google AIP,
  Kubernetes API conventions, JSON Lines, NO_COLOR, sysexits).
- **[Vendor]**: documented behaviour or published design guidance of a
  first-party tool (gh, kubectl, gcloud, AWS CLI, Stripe, Vercel, Cloudflare,
  Claude Code, Codex).
- **[Opinion]**: an essay or engineering blog post, even from a credible
  author; the author's view, not a standard.
- **[Observed]**: behaviour checked locally in this session (gh 2.106.0
  against the public `cli/cli` repo).

Where a source was checked and said nothing, this note says "not found" rather
than filling the gap.

There is **no standard** for "agent-friendly CLI output". There are general CLI
guidelines (clig.dev), API-shape standards that can be borrowed (AIP, RFC 9457,
JSON:API), and since 2025 a growing set of vendor design guides and posts
(Anthropic, Vercel, Cloudflare, Arcjet, Algolia, Justin Poehnelt's `gws` post).
These largely agree, but in places they disagree, most visibly on whether a
non-TTY stdout should switch to JSON automatically.

---

## 1. Default format

### What the sources say

| Source | Off-TTY default | Tag |
|---|---|---|
| clig.dev | Human output stays the default; JSON "if `--json` is passed"; `--plain` when human formatting breaks machine parsing. TTY is "the most simple and straightforward heuristic" for whether a human is reading. | [Standard-ish guide] |
| gh | Piped output switches to "tab-delimited" fields, "we no longer truncate any text", no colour escapes. JSON only with `--json <fields>`. | [Vendor] |
| kubectl | "The default output format for all `kubectl` commands is the human readable plain-text format"; `-o json/yaml/jsonpath/custom-columns/name/wide`. | [Vendor] |
| AWS CLI | JSON "is the default output format" in every context; `text`, `table`, `yaml`, `yaml-stream`, `off` by flag, env var or profile. | [Vendor] |
| gcloud | Default format is an alias for YAML; `--format=json` and others by flag or `core/default_format`. | [Vendor] |
| Cloudflare `cf` (2026) | JSON always; "pretty printed for humans and condensed for agents"; the docs page says "JSON output is indented, whether or not standard output is a terminal"; off-TTY stdout "contains only the result". | [Vendor] |
| Vercel CLI design guide | Piping "never selects JSON or suppresses prompts on stderr"; "Non-interactive isn't a format: the agent still gets human output unless it passes `--json`". A detected agent runs non-interactively. | [Vendor] |
| Arcjet CLI (2026-06-02) | "When stdout is not a TTY, JSON output is the default." | [Opinion/Vendor blog] |
| Justin Poehnelt, `gws` (2026-03-04) | Baseline `--output json`; mentions an `OUTPUT_FORMAT=json` env var and NDJSON when stdout is not a TTY. | [Opinion] |
| Google Workspace `gws` README | "All output — success, errors, download metadata — is structured JSON." | [Vendor, README disclaims official Google support] |
| Claude Code `claude -p`, Codex `codex exec` | Text by default; `--output-format json|stream-json` / `--json` switches to JSON or JSONL. | [Vendor] |

Sources:
[clig.dev](https://clig.dev/),
[GitHub blog: Scripting with GitHub CLI](https://github.blog/engineering/engineering-principles/scripting-with-github-cli/),
[gh help formatting](https://cli.github.com/manual/gh_help_formatting),
[kubectl reference](https://kubernetes.io/docs/reference/kubectl/),
[AWS CLI output format](https://docs.aws.amazon.com/cli/latest/userguide/cli-usage-output-format.html),
[gcloud topic formats](https://docs.cloud.google.com/sdk/gcloud/reference/topic/formats),
[Cloudflare cf launch](https://blog.cloudflare.com/cloudflare-cf-cli-launch/),
[Cloudflare cf for agents](https://developers.cloudflare.com/cf/agents/),
[Vercel CLI design guidelines](https://vercel.com/design/cli),
[Arcjet: Designing a CLI for AI agents](https://arcjet.com/blog/designing-a-cli-for-ai-agents),
[Poehnelt: Rewrite your CLI for AI agents](https://justin.poehnelt.com/posts/rewrite-your-cli-for-ai-agents/),
[googleworkspace/cli README](https://github.com/googleworkspace/cli),
[Claude Code headless](https://code.claude.com/docs/en/headless),
[Codex non-interactive mode](https://learn.chatgpt.com/docs/non-interactive-mode).

**Reading.** Two camps. Auto-JSON off-TTY: Arcjet, Poehnelt. JSON always:
AWS, `cf`, `gws`. Explicit flag only, with piping changing only the
decoration: clig.dev, gh, kubectl, Vercel. The explicit-flag camp argues that a
format that changes when stdout is redirected surprises humans (`| less`,
`| grep`) and makes output depend on how the command was launched. The
auto-JSON camp argues that agents forget flags. A middle path several vendors
use is to keep the format explicit but switch off decoration (colour,
truncation, animation, prompts) off-TTY.

### What non-JSON off-TTY output should look like

- gh: tab-separated, no truncation, no colour (go-gh's table printer: "In
  non-terminal mode, the output is tab-separated and all truncation of values
  is disabled"). [Vendor]
  ([blog](https://github.blog/engineering/engineering-principles/scripting-with-github-cli/))
- clig.dev `--plain`: "plain, tabular text format for integration with tools
  like `grep` or `awk`"; "If `stdout` is not an interactive terminal, don't
  display any animations"; use a pager "only if `stdin` or `stdout` is an
  interactive terminal". [Guide]
- AWS `text`: tab-delimited; AWS warns that columns sort alphabetically by key
  and can shift, so "always use the `--query` option" with text output.
  [Vendor] ([AWS](https://docs.aws.amazon.com/cli/latest/userguide/cli-usage-output-format.html))
- Cloudflare: tables cost agents "more time and tokens than a `jq` filter".
  [Vendor blog]

### Token efficiency

- Anthropic, "Writing effective tools for AI agents" (2025-09-11): return "only
  high signal information"; use "some combination of pagination, range
  selection, filtering, and/or truncation"; when truncating, "steer agents with
  helpful instructions"; offer a `response_format` enum (concise vs detailed);
  prefer natural-language names over opaque UUIDs where possible; format (XML,
  JSON, Markdown) matters and there is "no one-size-fits-all solution", so
  evaluate. Claude Code restricts tool responses to 25,000 tokens by default.
  [Vendor guidance]
  ([Anthropic](https://www.anthropic.com/engineering/writing-tools-for-agents))
- Claude Code Bash tool: output is inline "up to roughly 30,000 characters by
  default"; past that, Claude gets a file path plus a preview of the first
  2,000 characters. `BASH_MAX_OUTPUT_LENGTH` default 30000, max 150000.
  [Vendor] ([tools reference](https://code.claude.com/docs/en/tools-reference),
  [env vars](https://code.claude.com/docs/en/env-vars)). For this CLI the
  practical budget for one command's stdout is therefore about 30k characters.
- Field selection exists across vendors: gh `--json` *requires* a field list;
  kubectl `-o jsonpath`/`custom-columns`; AWS `--query` (JMESPath); gcloud
  `--format` projections; Arcjet `--fields` ("limit JSON output to specific
  top-level fields"); Vercel `--fields` ("an unknown field lists the valid
  ones"); Poehnelt: agents "lose reasoning capacity with every extra field".
  Algolia (2026-05-07) lists field masks as roadmap and warns that a
  10,000-record response "will blow its token budget".
  [Vendor/Opinion]
  ([Algolia](https://www.algolia.com/blog/engineering/we-rewrote-the-algolia-cli-for-ai-agents))
- Vercel: JSON is never truncated; human output caps lists at 5 with "and 12
  more" plus the command to see all. [Vendor]
- Cloudflare `cf`: JSON condensed (not indented) for agents "for maximum context
  savings" per the blog, though its docs page says output is indented either
  way; the two sources disagree. [Vendor]

---

## 2. JSON shape

### CLI-owned schema vs raw API passthrough

- Passthrough: Stripe CLI `get/post` prints the raw API object; AWS prints the
  service response; kubectl prints "a JSON formatted API object"; `cf` and
  `gws` are generated from OpenAPI / Discovery and mirror the API. Poehnelt
  favours raw JSON payloads because they map "directly to the API schema".
  [Vendor/Opinion]
- Curated: gh `--json` exposes a CLI-defined field set (a selection over
  GraphQL, with names such as `headRefName`, `updatedAt`). [Vendor]
- Vercel's guide is a hybrid: "Mirror the API, with camelCase keys, API enums
  and timestamps, and stable IDs", but the list envelope and cursor are
  CLI-owned ("`next` is an opaque, CLI-owned string or `null`, never the API's
  pagination object"), and machine formats "are exact contracts". [Vendor]
- Anthropic recommends resolving opaque IDs to meaningful names and returning
  only high-signal fields, which argues against verbatim passthrough of large
  objects. [Vendor guidance]

### Key casing by tool

| Tool / spec | Casing | Source |
|---|---|---|
| gh `--json` | camelCase (`createdAt`, `closedAt`) | [Observed], [gh formatting](https://cli.github.com/manual/gh_help_formatting) |
| kubectl / Kubernetes | "JSON field names must be camelCase"; enum constants UpperCamelCase (`ClusterFirst`, `Pending`) | [Standard] [k8s API conventions](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md) |
| Google APIs / gcloud | proto fields `lower_snake_case`; proto3 JSON maps them to lowerCamelCase. The gcloud formats page does not state casing (not found). | [Standard] [AIP-140](https://google.aip.dev/140), [ProtoJSON](https://protobuf.dev/programming-guides/json/) |
| AWS CLI | PascalCase, from the service (`UserName`, `CreateDate`) | [Vendor] [AWS](https://docs.aws.amazon.com/cli/latest/userguide/cli-usage-output-format.html) |
| Stripe | snake_case (`has_more`, `invoice_prefix`) | [Vendor] [Stripe pagination](https://docs.stripe.com/api/pagination) |
| Vercel CLI | camelCase mirroring the API; error `reason` snake_case | [Vendor] [Vercel](https://vercel.com/design/cli) |
| JSON:API | No casing rule; recommends URL-safe member names | [Standard] [JSON:API](https://jsonapi.org/format/) |

No cross-industry rule. The consistent advice is to pick one casing and keep it
stable. Most CLIs follow their upstream API's casing.

### Timestamps

- Kubernetes: "All dates should be serialized as RFC3339 strings." [Standard]
- ProtoJSON: Timestamp is RFC 3339, "always be Z-normalized with 0, 3, 6 or 9
  fractional digits". [Standard]
  AIP-142: name time fields `*_time`; the page itself does not mention RFC 3339
  (not found there). [Standard]
- gh: `"createdAt":"2026-11-29T20:26:18Z"` (RFC 3339, UTC). [Observed]
- AWS: ISO 8601 with offset, `2014-10-16T16:03:09+00:00`. [Vendor]
- Stripe: Unix epoch integers (`"created": 1405641735`). [Vendor]
- Vercel: "non-TTY output: ISO 8601 UTC"; relative or local times only in
  human views. [Vendor]

### Nulls vs omitted

- ProtoJSON: serializers "should omit" default-valued fields and should not
  write nulls. [Standard]
- Kubernetes: optional fields use `omitempty`; `+nullable` "is discouraged";
  "Avoid designing APIs that require the distinction between unset and `null`."
  [Standard]
- Stripe: explicit `null` for absent values (`"phone": null`). [Vendor]
- gh: explicit `null` (`"closedAt":null`) for requested fields. [Observed]
- Vercel: empty list is `[]`, known-absent value is `null`, withheld secrets are
  omitted, optional top-level fields appear only when they apply. [Vendor]

For a fixed, CLI-owned schema read by agents, the Vercel/gh/Stripe practice
(every documented key always present, `null` when absent, `[]` when empty) is
the most predictable. The Google and Kubernetes "omit" rule is about
wire-format economy and patch semantics, and neither applies to a read-only
CLI.

### Enums

- AIP-126: values "must use UPPER_SNAKE_CASE"; zero value `*_UNSPECIFIED`;
  "For enums that change frequently, the API should use a string". [Standard]
- Kubernetes: string constants in UpperCamelCase. [Standard]
- Stripe: lowercase snake strings (`invalid_request_error`). [Vendor]
- Vercel: "Unknown API enum values render raw and never crash." [Vendor]

All sources emit enums as strings, not integers.

---

## 3. List container

| Shape | Who | Source |
|---|---|---|
| Bare JSON array | gh `--json` ([Observed]: `[{"closedAt":null,...}]`); Cloudflare `cf` ("Lists print a JSON array and return one page") | [Observed], [cf docs](https://developers.cloudflare.com/cf/agents/) |
| Object keyed by plural noun | AWS (`{"Users":[...]}`); AIP-132 (`repeated Book books`); Vercel (`{"projects":[…],"pagination":{…}}`) | [AWS](https://docs.aws.amazon.com/cli/latest/userguide/cli-usage-output-format.html), [AIP-132](https://google.aip.dev/132), [Vercel](https://vercel.com/design/cli) |
| `items` envelope | Kubernetes: "All lists use the required "items" field" | [k8s conventions](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md) |
| `data` + `has_more` | Stripe: `{"object":"list","data":[…],"has_more":false,"url":…}` | [Stripe](https://docs.stripe.com/api/pagination) |
| `data` + `links.next` | JSON:API; collection "MUST be represented as an array, even if it only contains one item or is empty" | [JSON:API](https://jsonapi.org/format/) |
| NDJSON / JSONL | `gws --page-all` ("one JSON line per page"); Algolia `--output ndjson`; `codex exec --json`; `claude -p --output-format stream-json` | [gws](https://github.com/googleworkspace/cli), [Algolia](https://www.algolia.com/blog/engineering/we-rewrote-the-algolia-cli-for-ai-agents), [Codex](https://learn.chatgpt.com/docs/non-interactive-mode), [Claude Code](https://code.claude.com/docs/en/headless) |

Pagination standard, AIP-158 [Standard] ([AIP-158](https://google.aip.dev/158)):
`page_size`, `page_token` in; `next_page_token` out; end of collection is
signalled only by an empty `next_page_token`; optional `total_size` that may be
an estimate; the resource list is the first field.

JSON Lines spec [Standard] ([jsonlines.org](https://jsonlines.org/)): UTF-8 with
no BOM, each line a valid JSON value, `\n` terminator, `.jsonl`; media type
`application/jsonl` "not yet standardized".

Trade-off. A bare array cannot carry a next-page cursor or a "truncated" flag,
so an agent cannot tell "that was everything" from "that was page 1". An
envelope can carry both. NDJSON suits streams and very large results because a
consumer can stop early. It is harder to read as a single document, and it has
no natural place for the cursor unless a final trailer line is added.
Vercel's guide and Anthropic's truncation advice both point to an envelope with
an explicit continuation.

Single item: every surveyed tool prints the bare object for a get (kubectl
"a JSON formatted API object"; Stripe `get` prints the object; AWS prints the
response). Vercel's guide says stdout "holds exactly one JSON document and a
newline". JSON:API wraps single resources in `data` too, but that is an HTTP
convention that no surveyed CLI copies.

---

## 4. Errors

### Stream

- clig.dev: "Log messages, errors, and so on should all be sent to `stderr`";
  "Catch errors and rewrite them for humans"; "Put the most important
  information at the end of the output". [Guide]
- AWS `--output off`: "Errors are still written to stderr." [Vendor]
- Cloudflare `cf`: failure "exits with a non-zero status and prints the error
  to standard error"; no structured error format documented (not found).
  [Vendor]
- gh: errors are plain text on stderr even with `--json`
  (`GraphQL: Could not resolve to an issue or pull request with the number of
  999999999. (repository.issue)`, exit 1). [Observed]
- Claude Code `-p` is an exception: a failure inside the run "prints the
  failure as the result on stdout" (in its JSON result object). [Vendor]

### Structured machine errors

- **RFC 9457** Problem Details [Standard]
  ([RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html)): members `type`
  (URI reference), `title`, `status`, `detail`, `instance`; extension members
  allowed; "Consumers SHOULD NOT parse the "detail" member for information";
  media type `application/problem+json`. It is HTTP-oriented, but the
  "stable type plus human detail" split carries over to CLIs.
- **AIP-193** [Standard] ([AIP-193](https://google.aip.dev/193)): `ErrorInfo.reason`
  matches `[A-Z][A-Z0-9_]+[A-Z0-9]` (63 characters at most); the same
  `(reason, domain)` for the same error; request-specific details go in
  `metadata`, and once a key appears it must keep appearing; `message` is a
  developer-facing English debug message; "Error messages should be brief but
  actionable"; `Help` links must be absolute URLs.
- **JSON:API** error object [Standard]: `id`, `links`, `status`, `code`,
  `title`, `detail`, `source` (`pointer`/`parameter`/`header`), `meta`;
  `data` and `errors` "MUST NOT coexist".
- **Stripe** error object [Vendor]
  ([Stripe errors](https://docs.stripe.com/api/errors)): `type` (enum
  `api_error`, `card_error`, `idempotency_error`, `invalid_request_error`),
  `code`, `message`, `param`, `doc_url`, `request_log_url`.
- **Vercel CLI** [Vendor]: "With `--json`, a failure writes nothing to stdout
  and exactly one single-line JSON error document to stderr", for example
  `{"status":"action_required","reason":"missing_scope","message":"…","next":[{"command":"vercel link --scope <TEAM>",…}],"data":{…}}`,
  plus optional `retryable`, `retryAfter`, `requestId`; scripts branch on
  `reason` ("Never parse [message]; its wording changes as copy improves, and
  `reason` doesn't"); "the exit code is the source of truth".
- **Arcjet** [Vendor blog]: JSON-mode errors to stderr as
  `{error, code, remediation}`, for example `"remediation": "Run 'arcjet auth
  login' or set the ARCJET_TOKEN environment variable."`
- **gws** README: errors are JSON. [Vendor]
- gcloud and AWS CLI: no documented JSON error output found. gcloud's
  `--format` applies to resource output. Not found.

### Actionable hints for agents

- Anthropic: errors should "clearly communicate specific and actionable
  improvements, rather than opaque error codes or tracebacks". [Vendor
  guidance]
- Vercel `next[]` (a command plus argv), Arcjet `remediation`, Stripe
  `doc_url`, and AIP-193 `Help` links all give the agent a next step. The
  Vercel guide: "An error tells a person or an agent what failed, why, and
  exactly what to do next."

---

## 5. Exit codes

| Convention | Codes | Source |
|---|---|---|
| POSIX baseline / clig.dev | 0 success, non-zero failure; "Map the non-zero exit codes to the most important failure modes." | [clig.dev](https://clig.dev/) |
| sysexits.h | 64 USAGE, 65 DATAERR, 66 NOINPUT, 67 NOUSER, 68 NOHOST, 69 UNAVAILABLE, 70 SOFTWARE, 71 OSERR, 72 OSFILE, 73 CANTCREAT, 74 IOERR, 75 TEMPFAIL, 76 PROTOCOL, 77 NOPERM, 78 CONFIG. FreeBSD's man page: "This interface has been deprecated and is retained only for compatibility. Its use is discouraged." | [Standard, deprecated] [sysexits(3)](https://man.freebsd.org/cgi/man.cgi?query=sysexits&sektion=3) |
| gh | 0 success, 1 any failure, 2 cancelled, 4 "requires authentication" | [Vendor] [gh exit-codes](https://cli.github.com/manual/gh_help_exit-codes) |
| AWS CLI | 0, 1 (S3 transfer failed), 2 (parse error / S3 skipped), 130 SIGINT, 252 bad syntax/params, 253 bad environment/config/credentials, 254 service returned an error, 255 general failure | [Vendor] [AWS return codes](https://docs.aws.amazon.com/cli/latest/userguide/cli-usage-returncodes.html) |
| Vercel CLI | 0 success (including empty result / no-op), 1 operational failure, 2 usage or missing input, 130 cancelled, 128+n signal | [Vendor] [Vercel](https://vercel.com/design/cli) |
| Arcjet | 0, 1 general, 2 auth, 3 validation, 4 confirmation required | [Vendor blog] |
| gws | 0 success, then API, auth, validation, discovery, internal (1-5) | [Vendor README] |
| Claude Code `-p` | 0 / non-zero; 143 on SIGTERM | [Vendor] [headless](https://code.claude.com/docs/en/headless) |
| kubectl, gcloud, Cloudflare `cf` | No documented code table found (cf documents only non-zero, and 1 for an aborted destructive command). | not found |

What agents gain: an agent can branch on a small set of classes without parsing
text (gws README: codes let scripts "branch on the failure type without parsing
error output"). The classes that recur across gh, AWS, Arcjet and gws are
usage/validation, auth, upstream API error, and general/internal. No two
vendors use the same numbers. Vercel and Christian Jung's essay keep codes
coarse (0/1/2) and put detail in the JSON `reason`
([Jung](https://www.christianfjung.com/cli-for-agents), [Opinion]). Several
sources agree that an empty result is success (exit 0), not an error (Vercel
explicitly; Jung argues it should be distinguished in the body, not the exit
code).

---

## 6. stderr on success, colour

- clig.dev: "Display output on success, but keep it brief"; "Don't treat
  `stderr` like a log file, at least not by default" (no `ERR`/`WARN` labels
  unless verbose); "Show progress if something takes a long time"; no
  animations off-TTY. [Guide]
- Vercel: "stdout is the answer… everything else goes to stderr"; stderr
  carries "context, receipts, progress, prompts, warnings, errors, and next
  steps"; but in `--json` mode "stderr stays empty except for `--debug` output,
  CI `::add-mask::` lines, and, on failure, the error document". Progress
  "clears before results". [Vendor]
- Codex `exec`: "streams progress to `stderr` and prints only the final agent
  message to `stdout`". [Vendor]
- Claude Code `-p`: the "Waiting for background work" line prints to stderr
  only when stderr is a terminal; with JSON output, "the JSON your script reads
  never carries it". Skipped-MCP warnings print to stderr in a terminal, but
  when stderr is captured "Claude Code prints no warning. It reports the
  skipped entries only in the `mcp_server_errors` field." [Vendor] This is the
  clearest first-party precedent for moving warnings into the JSON body when a
  machine is reading.
- gh: update notices go to stderr and can be disabled with
  `GH_NO_UPDATE_NOTIFIER`; `GH_PROMPT_DISABLED`; `GH_FORCE_TTY`. [Vendor]
  ([gh environment](https://cli.github.com/manual/gh_help_environment))
- Agent-specific consideration: Claude Code's Bash tool returns stdout and
  stderr to the model, so chatty stderr costs tokens even when stdout is clean.
  The tools reference page says nothing explicit on whether the two streams
  are merged or labelled (not found).

Colour:

- NO_COLOR: software should check "for a `NO_COLOR` environment variable that,
  when present and not an empty string (regardless of its value)" disables
  colour. [Standard] ([no-color.org](https://no-color.org/))
- clig.dev disables colour when the stream is not a TTY, `NO_COLOR` is set,
  `TERM=dumb`, or `--no-color` is passed. [Guide]
- CLICOLOR / CLICOLOR_FORCE: colour in a terminal when CLICOLOR is set; force
  colour regardless when CLICOLOR_FORCE is set and NO_COLOR is not. [Informal
  standard] ([bixense](https://bixense.com/clicolors/)); gh honours `NO_COLOR`,
  `CLICOLOR=0`, `CLICOLOR_FORCE`. [Vendor]
- Cloudflare: "Colors are added only in a terminal." Vercel: "Turning color off
  removes only color; text, glyphs, layout, and streams stay the same." [Vendor]

---

## Recommended for an agent-first CLI

These recommendations synthesise the sources above. They are not a standard.

1. **Make JSON the contract and keep it versioned in docs.** Choose explicit
   `--json` (clig/gh/Vercel), or JSON whenever stdout is not a TTY
   (Arcjet/Poehnelt), and record the choice in an ADR. Whichever is chosen,
   off-TTY output must have no colour, no truncation, no animation and no
   prompts (gh, clig, Vercel, cf).
2. **Use a CLI-owned schema, not raw passthrough.** Keep one casing (camelCase
   matches gh, kubectl, ProtoJSON and Vercel), RFC 3339 UTC timestamps with
   `Z`, string enums passed through raw, and unknown values tolerated. Always
   emit every documented key, with `null` for absent values and `[]` for empty
   lists (gh, Stripe, Vercel).
3. **Wrap lists in an envelope** keyed by the plural noun with an explicit
   continuation, for example `{"messages":[…],"nextPageToken":"…"|null}`
   (AIP-158 semantics: null or empty means done), so truncation is never
   silent. Print a single item as the bare object. Keep NDJSON for a future
   `--all` or streaming mode.
4. **Offer field selection (`--fields`)** and a sensible default page size, so
   a typical result stays well under Claude Code's ~30k-character inline cap.
   An unknown field should produce an error that lists the valid ones (Vercel).
5. **Write errors to stderr.** In JSON mode, write one single-line JSON object
   with a stable machine `code`/`reason` (snake_case or AIP-193
   UPPER_SNAKE_CASE, fixed per error), a human `message`, an actionable `hint`
   or `next` command, and optional `retryable` and context fields. Write
   nothing to stdout on failure. Never ask the agent to parse `message`
   (RFC 9457 §3.1.4, Vercel).
6. **Keep exit codes small and documented:** 0 success (including an empty
   list), 1 general/API failure, 2 usage/validation, plus one or two distinct
   codes for classes an agent acts on differently, mainly auth/config (gh uses
   4; AWS 253) and perhaps not-found or rate-limited. Avoid sysexits.h because
   it is deprecated. The exit code is the source of truth.
7. **Keep stderr quiet on success when not a TTY:** no progress, no update
   notices, no decorative counts. Surface warnings that matter (partial
   results, truncation) inside the JSON body, as Claude Code does with
   `mcp_server_errors`. Honour `NO_COLOR`, `TERM=dumb`, `--no-color` and
   CLICOLOR_FORCE.

## Gaps (not found)

- No published standard specific to agent-facing CLI output.
- gcloud and AWS CLI: no documented JSON error format.
- kubectl and gcloud: no documented exit-code table.
- gcloud formats page: key casing not stated.
- Vercel's agent-detection environment variables: not named on the page.
- Whether Claude Code's Bash tool labels or interleaves stdout and stderr: not
  stated in the tools reference.
- The Google Cloud blog URL `…/build-a-cli-for-ai-agents-and-humans` returned
  404; no Google first-party "agent-friendly CLI" guide was found apart from
  the `gws` README, which disclaims official support.
