# Output contracts of gh, hatchet and entire

Research for map #56. Question: what do the reference CLIs actually do for their output contract: list output on and off a TTY, JSON key naming and value normalization, the JSON container for lists and single items, errors, exit codes, stderr on success, color and pager? And what does the create-cli rubric say?

This extends `docs/research/cli-command-structure.md` (branch `research/cli-command-structure`) and does not repeat it.

Sources are the Go sources on each repo's default branch, read on 2026-11-29, at the same commits as the earlier doc:

- gh: https://github.com/cli/cli at `aec3808`. Its table printer and terminal code live in https://github.com/cli/go-gh, read at `v2.17.0` (the version pinned in gh's `go.mod`).
- hatchet: https://github.com/hatchet-dev/hatchet at `8f0821b` (`cmd/hatchet-cli/cli/`). Its logger is https://github.com/charmbracelet/log `v1.0.0`.
- entire: https://github.com/entireio/cli at `ff5fa04` (`cmd/entire/`).
- create-cli rubric: local files `~/.claude/skills/create-cli/SKILL.md` and `~/.claude/skills/create-cli/references/cli-guidelines.md`.

Paths are relative to each repo root. "Not found" means a grep of the source turned up nothing.

## Summary and conflicts

| Question | gh | hatchet | entire | create-cli |
|---|---|---|---|---|
| List on TTY | aligned table, uppercase headers, truncated to width, fuzzy times | interactive TUI | aligned table, headers, colored | detect TTY to choose formatting |
| List off TTY | TSV, no header, no truncation, RFC3339 times, extra STATE column | still the TUI (no TTY check) | same table, no color | offer `--plain` and/or `--json` |
| Auto-JSON when piped | no | no | only `search` | not stated |
| JSON keys | camelCase (CLI-owned field names) | the API's, mixed (`createdAt`, `current_page`) | the wire's, mixed (`apiUrl`, `total_pages`, `filesTouched`) | not stated |
| List container | bare array | API envelope `{pagination, rows}` (some bare arrays) | bare array; `{items, nextPageToken}` in page mode | not stated |
| Single item | object | object (API response) | object | not stated |
| Errors | plain text on stderr, even with `--json` | charm logger on stderr (`FATA` + timestamp); cobra errors on **stdout** | plain text on stderr; `auth status --json` prints a JSON error envelope on stdout | stderr; rewrite for humans |
| Exit codes | 0, 1, 2 cancel, 4 auth, 8 pending | 0, 1 | 0, 1, plugin's code, 128+signal | 0, 1, 2 usage |

Where they conflict:

- **Off-TTY plain output.** gh changes the shape off a TTY (TSV, no header, an extra column, absolute times). entire keeps the same table and drops color only. hatchet has no plain list output at all.
- **Auto-JSON.** Only entire `search` switches to JSON when piped. gh never does: piped output is TSV, and JSON needs `--json`. hatchet needs `-o json`.
- **Exit code 2.** create-cli says 2 is invalid usage. gh uses 2 for "cancelled" and 1 for usage errors. hatchet and entire use 1 for usage errors.
- **`-o`.** create-cli lists `-o, --output <file>` as an output path. hatchet uses `-o/--output json` as a format switch.
- **Key casing.** gh has one casing because it owns the field names. hatchet and entire pass wire names through, and those mix camelCase and snake_case, even inside one response.
- **Errors under `--json`.** gh and hatchet never emit JSON errors. entire does it for one command (`auth status`), where it is a documented promise.

## 1. List output on a TTY vs off a TTY

### gh

- The table printer picks its mode from `ios.IsStdoutTTY()`. On a TTY its width is the terminal width; off a TTY it is 80 (`internal/tableprinter/table_printer.go:47-55`).
- Headers print only on a TTY, and are uppercased (`internal/tableprinter/table_printer.go:65-85`). Off a TTY the TSV printer's `AddHeader` does nothing (go-gh `pkg/tableprinter/table.go:242`).
- Off a TTY, "the output is tab-separated and all truncation of values is disabled" (go-gh `pkg/tableprinter/table.go:52-66`). Fields are joined with `\t` and rows end with `\n`, with no escaping (go-gh `pkg/tableprinter/table.go:244-255`). On a TTY, columns are joined with two spaces and long fields are truncated with "..." to fit (go-gh `pkg/tableprinter/table.go:23-27,118-142`).
- Times: on a TTY `AddTimeField` shows a fuzzy "ago" string; off a TTY it shows `time.RFC3339` (`internal/tableprinter/table_printer.go:24-34`).
- `issue list` columns: TTY `ID TITLE LABELS UPDATED`; off a TTY a `STATE` column is added after ID. The number is `#123` on a TTY and `123` off it. Titles go through `text.RemoveExcessiveWhitespace`, and labels are joined with `", "` and colored only on a TTY (`pkg/cmd/issue/shared/display.go:16-49,51-66`).
- The "Showing N of M open issues in repo" title prints to stdout only on a TTY (`pkg/cmd/issue/list/list.go:222-225`, `pkg/cmd/pr/shared/display.go:73-83`).
- Empty list: without `--json` the command returns a `NoResultsError` (`pkg/cmd/issue/list/list.go:205-207`). `main` prints it to stderr only on a TTY and exits 0: "no results is not a command failure" (`internal/ghcmd/cmd.go:217-222`). With `--json`, an empty list goes through the exporter, so the output is `[]`.
- No automatic JSON. "By default, the result of gh commands are output in line-based plain text format. Some commands support passing the --json flag" (`pkg/cmd/root/help_topic.go:150-155`). `GH_FORCE_TTY` forces terminal-style output when piped (`pkg/cmd/root/help_topic.go:90-93`).

### hatchet

- `list` commands have no plain text mode: "Without --output json, launches the interactive TUI. With --output json, outputs raw JSON to stdout" (`cmd/hatchet-cli/cli/runs.go:42`). The same text is on `workflows list`, `workers list`, `crons list`, `scheduled list`, `webhooks list` and `rate-limits list` (`workflows.go:24`, `worker.go:84`, `crons.go:30`, `scheduled.go:31`, `webhooks.go:23`, `rate_limits.go:42`).
- No TTY check before starting the TUI (`runs.go:53-59` calls `tea.NewProgram(..., tea.WithAltScreen())` whenever `-o json` is absent). The only TTY checks in the CLI are in `upgrade.go:164,265` and `profile.go:300`.
- The one plain table is `runs list-children` without `-o json`: a `fmt.Printf("%-38s  %-25s  %-12s  %s\n", ...)` table with a title-case header ("Run ID", "Name", "Status", "Duration"), the same on and off a TTY (`runs.go:690-704,734-746`).
- Empty results print a sentence to stdout ("No child runs found.", "No logs found for this run.") (`runs.go:584,690,734,806`).

### entire

- Generic list rendering (`runCoreList` and friends): a table by default, the full wire model with `--json`. "The human view keeps the output actionable — only the columns a person acts on — while --json preserves the full model for scripting" (`cmd/entire/cli/corecmd.go:172-179`).
- The table is the same on and off a TTY: a header row always prints, columns are padded with spaces and joined with two spaces, the last column is not padded, and nothing is truncated (`corecmd.go:515-535,565-596`). Only color depends on the TTY: "When color is disabled (non-TTY, NO_COLOR — e.g. piped output and tests) the styles are no-ops and output is plain" (`corecmd.go:470-494`).
- Empty list without `--json` prints the command's "empty" sentence to stdout (`corecmd.go:243-246`).
- Auto-JSON is per command, not global. `search` switches: "JSON output: explicit flag or piped/redirected stdout" (`search_cmd.go:261-267`, with `isTerminal` from `search_cmd.go:184`). No other command uses the same `|| !isTerminal` test (grep found only `search_cmd.go:191,262`). `--json` is a local flag, registered per read command by `addJSONFlag`: "Output raw JSON instead of a table" (`corecmd.go:31-50`).
- Repo rule: "Every read-only workflow must work without a TUI: provide complete text/JSON, stable IDs and detail commands, or direct selection flags" (`AGENTS.md:169-170`).

## 2. JSON key naming and value normalization

### gh

- Field names are camelCase and owned by the CLI: e.g. `updatedAt`, `stateReason`, `isPinned`, `closedByPullRequestsReferences` (`api/query_builder.go:325-351`).
- Each object goes through `ExportData(fields)`. Most fields fall to a reflected struct field (`api/export_pr.go:114-117`). Connection wrappers are flattened (`comments` becomes `Comments.Nodes`) or rebuilt as small maps (`api/export_pr.go:14-48`).
- Timestamps: `CreatedAt`/`UpdatedAt` are `time.Time` and `ClosedAt` is `*time.Time` (`api/queries_issue.go:38-40`), so `encoding/json` writes RFC3339 strings, and an unset `closedAt` is `null`.
- Enums are not normalized: `State` is a plain `string` holding the GraphQL value (`api/queries_issue.go:32-33`).
- Nulls: absent optional objects are written as `null`, e.g. `parent` (`api/export_pr.go:51-62`).
- Output: `SetEscapeHTML(false)`. Pretty-printed and colored with 2-space indent only when color is on; otherwise compact, one line (`pkg/cmdutil/json_flags.go:225-256`). `--jq` indents only on a TTY (`json_flags.go:234-240`).

### hatchet

- Keys are whatever the generated OpenAPI client says, so casing is mixed within one response. `V1TaskSummary` uses camelCase (`createdAt`, `displayName`, `finishedAt`, `errorMessage`), while `PaginationResponse` uses snake_case (`current_page`, `next_page`, `num_pages`) (`pkg/client/rest/gen.go:2175-2225,701-710`).
- Optional fields are pointers with `omitempty`, so they are absent, not `null` (`gen.go:2195`, `FinishedAt *time.Time 'json:"finishedAt,omitempty"'`).
- Enums: the API's uppercase strings (examples use `--status FAILED`, `runs.go:47`).
- The CLI's own structs use camelCase: `runId`, `workflow` (`trigger.go:392-393`) and `task`, `timestamp`, `level`, `message` for logs (`runs.go:448-451`).
- Output is `json.MarshalIndent(v, "", "  ")` (`runs.go:1124-1131`).

### entire

- `--json` is "the wire model" (`docs/development/cli-conventions.md:228`). A command may add synthesized fields but not drop or override server values: "it merges synthesized fields into the marshalled objects ... and never overrides a server value" (`corecmd.go:183-192`).
- The wire itself mixes casing: `createdAt` in one schema, `created_at` in others (`internal/coreapi/oas_schemas_gen.go:1082,1329,2896`). Within one command it can mix too: `search --json` has `total_pages`, `coverage_incomplete` (`search_cmd.go:1037-1050`), while `search --compact` rows have `filesTouched`, `checkpointCount` (`search_cmd.go:1080-1093`).
- Timestamps stay RFC3339 in JSON: "timestamps stay RFC3339 there, since the relative form the text view shows is a reading aid" (`cli-conventions.md:89-90`).
- Nulls: a nil list is forced to `[]`: "a nil slice encodes as null; scripts expect []" (`corecmd.go:231-234,373-376`). In agent help, `null` means unknown: "Null is unknown, never mergeable" (`cmd/entire/cli/agent_help_cmd.go:330-336`). Some fields are omitted when they could not be determined (`cli-conventions.md:150-151`).
- Text-view collapses never apply to JSON: "The drop-at-one collapse is text-only — `--json` never applies it" (`cli-conventions.md:150`).
- Output is 2-space indented (`corecmd.go:742-749`).

## 3. JSON container for lists and single items

### gh

- Lists are a bare array: `exportData` maps a slice to `[]any` of exported objects (`pkg/cmdutil/json_flags.go:265-270`), and `issue list` passes the slice (`pkg/cmd/issue/list/list.go:215-217`).
- A single item is an object (`json_flags.go:279-287`).
- No NDJSON. A `--jq` expression that yields many values prints one per line, which is jq's behavior (`json_flags.go:233-241`).

### hatchet

- Lists usually print the API response unchanged, an envelope: `V1TaskSummaryList` is `{"pagination": {...}, "rows": [...]}` (`gen.go:2256-2261`; `runs.go:121-127`). The setup doc tells agents to expect "a JSON response (even with an empty rows list)" (`frontend/docs/content/docs/agent-instructions/setup-cli.mdx:81-84`).
- Exceptions: `runs logs -o json` prints a bare array of the CLI's log entries (`runs.go:578-580`). `runs list-children` on a DAG run builds `{"rows": tasks}` itself to match the envelope (`runs.go:722-731`).
- Single items: the API object (`runs.go:166-174`). Deletes print a CLI-made object: `{"deleted": true, "id": ...}` (`crons.go:286`, `scheduled.go:305`; `rate_limits.go:284` uses `key`).
- No NDJSON found.

### entire

- Lists that walk all pages print a bare array (`corecmd.go:231-241`).
- Single-page mode (`--page-size`/`--page-token`) prints an envelope `{"items": [...], "nextPageToken": "..."}`, with the token omitted on the last page: "Page mode cannot emit the bare array the walk modes use — the caller needs the cursor to continue, and stdout is the only machine-readable channel" (`corecmd.go:360-367`). Whether page mode is on depends on the flag being set (`Changed`), not its value, so the JSON shape does not flip by accident (`corecmd.go:402-410`).
- `search --json` is an envelope with `results`, `total`, `page`, `total_pages`, `limit` and optional flags (`search_cmd.go:1037-1050`).
- Single items: an object (`corecmd.go:457-466`).
- No NDJSON found.

## 4. Errors

### gh

- All errors go to stderr (`internal/ghcmd/cmd.go:69,228`). The format is plain text: `fmt.Fprintln(out, err)` (`cmd.go:318`). No JSON error output was found, even with `--json`.
- Usage errors (`FlagError` or "unknown command") add the usage string. When an AI agent is detected, the full help is printed instead, "giving AI agents the examples, JSON fields and environment variables they need to correct themselves without a second round trip", and it goes to stderr so "a single failure" is not split "across two streams" (`cmd.go:303-334`). Agent detection reads `AI_AGENT` and tool-specific variables such as `CLAUDECODE` and `CODEX_SANDBOX` (`internal/agents/detect.go:42-80`).
- Hints: on a 401 it prints "Try authenticating with: ..."; it also handles SAML and missing-scope errors (`cmd.go:236-248`). DNS errors print "check your internet connection or https://githubstatus.com" (`cmd.go:309-316`). In MinTTY it points to `gh help mintty` (`cmd.go:230-233`).
- Bad `--json` fields fail with the field list: "Unknown JSON field: %q\nAvailable fields:" (`pkg/cmdutil/json_flags.go:89`). A bare `--json` prints "Specify one or more comma-separated fields" (`json_flags.go:103`).
- `SilentError` exits 1 without a message, for commands that printed their own error (`pkg/cmdutil/errors.go:34-35`; `cmd.go:202-203`).

### hatchet

- Most errors go through `cli.Logger.Fatalf` (a grep finds over 200 `Fatal`/`Fatalf` lines in `cmd/hatchet-cli/cli/*.go`). `Logger` is a charmbracelet logger on **stderr** with `ReportTimestamp: true`, using the text formatter, or the JSON formatter when the CLI config file (`~/.hatchet/config.yaml`) sets the logger format to `json` (`cmd/hatchet-cli/cli/internal/config/cli/init.go:37,65-75`). `Fatalf` logs at fatal level, then `os.Exit(1)` (charmbracelet/log `logger.go:404-407`).
- Cobra errors (unknown flag, bad args) go to **stdout**: `fmt.Println(err); os.Exit(1)` (`cmd/hatchet-cli/cli/root.go:51-55`).
- API failures read "unexpected response from API (status %d)", sometimes with the raw body (`runs.go:125,680`). No hints or suggestions found.
- No JSON error output for `-o json` found.

### entire

- Cobra's own error printing is off (`SilenceErrors`, `SilenceUsage`; `cmd/entire/cli/root.go:106-107`). `main` prints returned errors: "Cobra suppresses errors globally; `main.go` prints returned errors" (`AGENTS.md:167-168`).
- Default path: `fmt.Fprintln(rootCmd.OutOrStderr(), cli.RenderUserFacingError(err))`, plain text on stderr (`cmd/entire/main.go:154-157`). `RenderUserFacingError` strips security wrapping and terminal control characters (`cmd/entire/cli/errors.go:29-39`).
- Unknown command/flag and arg-count errors print usage, then `Error: Invalid usage: ...` to stderr (`main.go:143-153,288-292`).
- `SilentError` means the command already printed its error (`errors.go:52-60`, `main.go:141-142`).
- JSON errors exist for one command. `auth status --json` prints `{"error": ..., "server": ...}` on stdout and still exits non-zero, so that "`entire auth status --json | jq .logged_in` must answer false rather than fail to parse" (`cmd/entire/cli/auth.go:632-645`). Usage errors are the exception: they exit non-zero "with empty stdout and a suggestion on stderr" (`cli-conventions.md:164-172`). Other commands have an optional `error` field for partial failures (e.g. `checkpoint_push.go:28`, `status.go:1233`).
- API errors branch on the RFC 9457 `type`, "never on its prose" (`cli-conventions.md:321-322`).

## 5. Exit codes

### gh

Defined in `internal/ghcmd/cmd.go:41-48` and mapped in `cmd.go:201-253`:

| Code | Meaning | Source |
|---|---|---|
| 0 | success; also no results, and a closed pager pipe | `cmd.go:214-222` |
| 1 | any failure, including usage errors and `SilentError` | `cmd.go:202-203,250-253` |
| 2 | cancelled (user cancel or interrupt) | `cmd.go:206-211` |
| 4 | authentication required (`AuthError`) | `cmd.go:212-213` |
| 8 | pending (`PendingError`, used by `pr checks` and `event listen`) | `cmd.go:204-205`; `pkg/cmd/pr/checks/checks.go`, `pkg/cmd/event/listen/listen.go` |
| n | an extension's or alias's own exit code, passed through | `cmd.go:223-225` |

`gh help exit-codes` documents 0, 1, 2 and 4, and says "a particular command may have more exit codes" (`pkg/cmd/root/help_topic.go:310-326`). Code 8 is not in that topic.

### hatchet

Only 0 and 1. `os.Exit(1)` on a cobra error (`root.go:54`), `Logger.Fatalf` exits 1 (charmbracelet/log `logger.go:404-407`), and the other direct exits are all `os.Exit(1)` (`quickstart.go:52`, `worker.go:42`, `upgrade.go:115`). `--version` exits 0 (`root.go:23-26`). No other codes found.

### entire

| Code | Meaning | Source |
|---|---|---|
| 0 | success | `cmd/entire/main.go:163` |
| 1 | any returned error, including usage errors and a removed env var | `main.go:93-97,160-161` |
| n | a plugin's own exit code, passed through | `main.go:195-234` |
| 128+signal | killed by a signal (130 SIGINT, 143 SIGTERM), re-raised so the shell sees WIFSIGNALED | `main.go:120-139,258-276` |

No code for "not found", "auth" or "usage" found.

### create-cli

`0` success, `1` generic failure, `2` invalid usage (parse/validation), "add command-specific codes only when actually useful" (`SKILL.md:74-78`). "Exit codes: `0` on success, non-zero on failure; map a few important failure modes" (`references/cli-guidelines.md:107`). The spec must include an "Error + exit code map (top failure modes)" (`SKILL.md:36`).

## 6. stderr on success, color, pager

### gh

- stderr on success carries side notes: "Opening %s in your browser." (`pkg/cmd/issue/list/list.go:192`), "warning: this query uses the Search API which is capped at 1000 results maximum" (`list.go:219-221`), auth warnings (`internal/ghcmd/cmd.go:140`) and the update notice (`cmd.go:264-271`). Counts ("Showing N of M") go to stdout, and only on a TTY (`list.go:222-225`).
- Spinner: on only when both stdout and stderr are TTYs (`pkg/iostreams/iostreams.go:546-551`). Off when `GH_SPINNER_DISABLED` is set, or when an AI agent is detected (`internal/ghcmd/cmd.go:416-426`).
- Color: on when `CLICOLOR_FORCE` is set, or when stdout is a TTY and neither `NO_COLOR` nor `CLICOLOR=0` is set (go-gh `pkg/term/env.go:41-56,159-167`). Documented in `gh help environment` (`pkg/cmd/root/help_topic.go:78-83`).
- Pager: `GH_PAGER`, then the config value, then `PAGER` (`cmd.go:428-436`; `help_topic.go:72-73`). Never used when stdout is not a TTY or the pager is `cat` (`iostreams.go:217-218`). A closed pager pipe exits 0 (`cmd.go:214-216`).

### hatchet

- Success messages ("Cancelled N run(s)", "Running trigger: ...") go to **stdout** through `fmt.Println` with lipgloss styles (`runs.go:241,286`; `trigger.go:259-276`). Confirmation prompts also go to stdout (`runs.go:1116-1122`).
- The update notice goes to stderr, except for "quiet" commands (`root.go:57-63,66-86`).
- No explicit `NO_COLOR` handling found in `cmd/hatchet-cli`. Whether lipgloss turns color off by itself was not checked.
- No pager found.

### entire

- User output uses `cmd.OutOrStdout()` / `cmd.ErrOrStderr()`. Debug messages go through `logging` (`AGENTS.md:164-166`).
- stderr on success carries hints and warnings: "More entries available: resume with --page-token %s" in page mode, text view only (`corecmd.go:378-380`), and `search` warnings (`search_cmd.go:257-259`). An empty result can be noted on stderr, "which is the only channel `--json` shares" (`cli-conventions.md:571-573`).
- Color: off when `NO_COLOR` is set, when `TERM` lacks ANSI support (e.g. `cygwin`), or when the writer is not a terminal (`cmd/entire/cli/interactive/interactive.go:167-183`).
- Pager: only when the writer is the real stdout, it is a terminal, and the content is taller than the screen (`cmd/entire/cli/explain.go:2949-2978`). The pager is an env var, then `less` (`more` on Windows) (`explain.go:2895-2903`). Never with `--json`: "a machine consumer driving a PTY would hang waiting on the pager's keyboard, and JSON is not for reading" (`corecmd.go:431-447`).

## 7. What the create-cli rubric says

From `~/.claude/skills/create-cli/SKILL.md` and `references/cli-guidelines.md`:

- **stdout/stderr.** "Primary data to stdout; diagnostics/errors to stderr" (`SKILL.md:46`). "Stdout for primary output (and machine-readable output). Stderr for messages/logs/errors" (`cli-guidelines.md:108`). The spec needs an "I/O contract" naming what goes to each stream (`SKILL.md:71-73`).
- **`--json` and `--plain`.** "Add `--json` for machine output; consider `--plain` for stable line-based text" (`SKILL.md:47`). "If fancy human output breaks parsing, offer `--plain` (stable, line-based) and/or `--json`" (`cli-guidelines.md:126`). "Allow human output to evolve; keep scripts stable by encouraging `--plain`/`--json`" (`cli-guidelines.md:189`). "Prefer line-oriented plain text for piping; add JSON for structured needs" (`cli-guidelines.md:65`).
- **`-o`.** The standard flag list has `-o, --output <file>` as an "output path" and `--json` as "structured output" (`cli-guidelines.md:154-155`). It does not list `-o json` as a format switch.
- **TTY detection.** "Humans first, machines second: detect TTY to choose formatting" (`cli-guidelines.md:125`). "No animations/progress bars when stdout isn't a TTY" (`cli-guidelines.md:131`). "Prompts only when stdin is a TTY; `--no-input` disables prompts" (`SKILL.md:48`; `cli-guidelines.md:164`).
- **Color.** "Respect `NO_COLOR`, `TERM=dumb`; provide `--no-color`" (`SKILL.md:50`). "Use color sparingly; disable when not a TTY, `NO_COLOR` set, `TERM=dumb`, or `--no-color`" (`cli-guidelines.md:130`).
- **Pager.** "Use a pager for long output only when interactive; common `less` opts: `-FIRX`" (`cli-guidelines.md:132`).
- **Success output.** "On success: usually print *something*, but keep it brief; add `-q/--quiet` when useful" (`cli-guidelines.md:127`). "Suggest 'next commands' in workflowy tools" (`cli-guidelines.md:129`).
- **Errors.** "Catch and rewrite expected errors for humans; avoid stack traces by default", "Put the most important info last" (`cli-guidelines.md:136-138`).
- **Exit codes.** See section 5.
- **Not covered:** JSON key casing, timestamp format, nulls, list container (array vs envelope vs NDJSON), and JSON errors. The rubric points to https://clig.dev/ for the full guidelines (`SKILL.md:13`); clig.dev was not read for this note.
