# How gh, hatchet and entire structure their commands

Research for #59 (child of map #56). Question: how do `gh`, `hatchet` and `entire` name and nest commands, show one item vs a list, expose sub-resources and downloads, shape JSON output, paginate, and help agents?

Sources are the Go sources on each repo's default branch, read on 2026-11-29 (cli/cli `aec3808`, hatchet-dev/hatchet `8f0821b`, entireio/cli `ff5fa04`). Paths below are relative to each repo root:

- gh: https://github.com/cli/cli
- hatchet: https://github.com/hatchet-dev/hatchet (`cmd/hatchet-cli/cli/`)
- entire: https://github.com/entireio/cli (`cmd/entire/cli/`)

## Answer: patterns worth copying for an agent-first CLI

- **Noun-verb, shallow.** All three use `<noun> <verb>`. gh and hatchet stay at two levels; entire goes to three or four (`project trail attachment add`) and is harder to discover. Two levels is enough for a read-only CLI.
- **`list` for many, one verb for one item, used the same way everywhere.** gh always uses `view`, hatchet `get`, entire `show`. Pick one and never mix.
- **Positional ID for the one item.** `issue view {<number> | <url>}` with `ExactArgs(1)`. Accept the forms an agent already has (ID or URL).
- **Small text sub-resources as flags on the one-item verb; bulk or binary ones as sibling verbs.** gh: `issue view --comments`, `run view --log`; downloads are their own verb (`run download --dir/-D --name --pattern`). For message attachments, use `<noun> download` with `--dir`, not a flag on `view`.
- **JSON shaped by the CLI, not the raw API.** gh's `--json <fields>` goes through `ExportData(fields)`, and entire keeps "API structs at the HTTP boundary". hatchet prints the raw API response, which ties its output to the server's schema. Copy gh and entire.
- **Self-describing JSON fields.** gh: bare `--json` lists the available fields; an unknown field errors with the full list. An agent can find the schema without docs.
- **Machine output by default off a TTY, or a stable plain form.** entire `search` writes JSON when stdout is piped. gh off a TTY writes a fixed-line plain form. hatchet defaults to an interactive TUI and needs `-o json` (the worst case for agents).
- **Pagination an agent can continue.** `--limit` with a sane default (gh 30, hatchet 50, entire 50 with a stated 1-100 range), plus a cursor flag (`--page-token`) whose next value is printed in the output (`Next page: --page-token X`).
- **Agent help generated from the command tree.** `entire agent-help [command...] [--json]` says "Do not guess flags or subcommands" and groups commands as read-only / task-driven / user-owned. hatchet ships an embedded skill (`skills install`), llms.txt docs and `mcp serve`.
- **Raw API escape hatch.** `gh api`, `entire api <path>`: authenticated passthrough, documented as unstable and second to first-class commands.

## gh (cli/cli)

**Naming and nesting.** Two levels of noun-verb: `issue list`, `issue view` (`pkg/cmd/issue/list/list.go:60`, `pkg/cmd/issue/view/view.go:51`).

**One vs many.** One item is `view {<number> | <url>}` with `cobra.ExactArgs(1)` (`pkg/cmd/issue/view/view.go:51,61`). `run download [<run-id>]` takes an optional ID (`cobra.MaximumNArgs(1)`) and prompts when it is missing (`pkg/cmd/run/download/download.go:47,60`).

**Sub-resources and downloads.** Small text sub-resources are flags on `view`: `--comments/-c`, `--web/-w` (`pkg/cmd/issue/view/view.go:92-93`). Artifacts are a sibling verb: `run download` with `--dir/-D` (default `.`), `--name/-n` and `--pattern/-p`, both repeatable (`pkg/cmd/run/download/download.go:103-105`).

**JSON.** `pkg/cmdutil/json_flags.go`: `AddJSONFlags` (line 26) registers `--json`, `--jq` and `--template` (lines 48, 51). With no fields, `--json` fails with "Specify one or more comma-separated fields for `--json`:" and the field list (line 103). An unknown field fails with "Unknown JSON field: %q\nAvailable fields:" (line 89). Output goes through `ExportData(fields)` on each object (lines 223, 283-293), and `StructExportData` is the reflection fallback (line 306). The JSON schema is the CLI's own, not the API structs.

**Non-TTY output.** When not on a TTY, `issue view` prints a plain metadata form: "Print empty strings for empty values so the number of metadata lines is consistent" (`pkg/cmd/issue/view/view.go:210`).

**Pagination.** `--limit/-L`, default 30 (`pkg/cmd/issue/list/list.go:113`). Filters are flags on `list` (`--assignee`, `--author`, `--search`, `--milestone`, lines 110-119).

**Agent-related commands.** Neither is a help surface for agents driving `gh` itself:
- `gh skill` (alias `skills`, "preview") installs and manages agent skills from GitHub repositories: `install`, `list`, `preview`, `publish`, `search`, `update` (`pkg/cmd/skills/skills.go:19-60`). `install <repository> [<skill[@version]>]` takes `--agent` (an enum of target agents), `--scope project|user`, `--dir`, `--pin`, `--force` (`pkg/cmd/skills/install/install.go:86,239-248`).
- `gh agent-task` (aliases `agent-tasks`, `agent`, `agents`, "preview") lists, creates and views Copilot agent tasks (`pkg/cmd/agent-task/agent_task.go:21-50`). Its help says a task can be identified by PR number, session ID or URL, and warns that identifying by PR "is not recommended for non-interactive use cases as there may be multiple tasks for a given pull request" (lines 28-36). Relevant lesson: an agent-safe ID must be unambiguous.

## hatchet (`cmd/hatchet-cli/cli`)

**Naming and nesting.** Plural noun groups with singular aliases: `runs` with alias `run` (`runs.go:30-31`). Verbs: `list`, `get <run-id>`, `cancel [run-id]`, `replay [run-id]`, `logs <run-id>`, `list-children <run-id>` (alias `children`), `events <run-id>` (`runs.go:40,133,179,292,404,633,754`).

**Sub-resources.** Sibling verbs that take the parent ID (`logs`, `events`, `list-children`), not flags on `get`.

**Bulk actions.** `cancel` and `replay` work on one ID or on a `--since`/`--until` window, and take `--yes/-y` to skip the prompt (`runs.go:839-850`).

**Output.** One persistent flag, `-o/--output`, whose only value is `json` ("skips interactive TUI") (`runs.go:827`). Without it, `get` opens the interactive TUI. With it, `get` "outputs raw JSON", the API's `resp.JSON200` (`runs.go:135,174`). `logs` builds its own `logEntry` struct instead (`runs.go:447`). No TTY detection in `runs.go`, so a piped `get` without `-o json` still tries the TUI.

**Pagination and time.** `--limit` (default 50) and `--offset` (`runs.go:834-835`). `--since` defaults to `24h` on `list` (`runs.go:830`). `logs` has `--tail`, `--since` and `--follow/-f` (`runs.go:857-859`).

**Agent help.** `skills install` writes an embedded `SKILL.md` and an `AGENTS.md` (with a `CLAUDE.md` symlink) into a skill folder, and appends a managed section to the project `AGENTS.md` (`skills.go:47-95,128-227`). `docs` points at `llms.txt` and `llms-full.txt` (`docs.go:29-32`). `mcp serve` runs an MCP server (`mcp.go:21,48`).

## entire (`cmd/entire/cli`)

**Naming and nesting.** Noun-verb, up to four levels: `project trail attachment add|list|remove` (`project_trail_attachment_cmd.go:50,74,257,298`). Root help is grouped with `AddGroup` (`root.go:36-50,184-185`). Groups have aliases (`checkpoint`: `cp`, `checkpoints`; `checkpoint_group.go:14-15`).

**One vs many.** One item is `show`: `trail show [<trail>]`, `comment show <discussion-id>`, `project trail show [<trail>]`, `agent run show <run-id>` (`trail_cmd.go:179`, `trail_comment_cmd.go:237`, `project_trail_cmd.go:42`, `project_agent_run_show.go:14`). The ID is often optional and defaults to the current git context; `--repo` targets another repo (`trail_cmd.go:78`). Identity is chosen with the root `--context` flag (`context_flag.go:17`).

**Attachments.** `attachment add <file>` uploads, `list` lists, `remove <attachment-id>` needs `--force/-f` (`project_trail_attachment_cmd.go:74,257,298,323`). There is no download verb.

**JSON.** Per-command `--json`. `trail_json.go:11-12`: "These CLI output types preserve the established JSON keys independently of the cell wire schema. Keep API structs at the HTTP boundary." `entire search` writes JSON when `--json` is set **or when stdout is not a terminal** ("JSON output: explicit flag or piped/redirected stdout", `search_cmd.go:184,261-267`; code search does the same at lines 479, 497). Warnings go to stderr (`search_cmd.go:258`). This fallback was found only in `search`; `trail list` and the others in the copies print text unless `--json` is given.

**Pagination.** `--limit/-n`, default 50, help "Page size (1-%d)" with the server maximum, plus `--page-token` (`trail_read_cmd.go:129-130`; `project_trail_cmd.go:405-406` says "Page size (1-100)"). Text output ends with `Next page: --page-token <token>` (`trail_read_cmd.go:189`, `project_trail_cmd.go:399`). Reviews use `--cursor` the same way (`trail_review_render.go:200`).

**Agent help.** `agent-help [command...]` with `--json` ("Emit structured JSON instead of text") (`agent_help_cmd.go:489,516`). Its overview opens "Entire's CLI is the source of truth for its own usage. Do not guess flags or..." (line 37). Commands are classed read-only, task-driven or user-owned, and an unclassified command defaults to user-owned (lines 88, 249, 350-394). Comment writes are refused in a detected agent session; the override flag `--human-says-do-it` is kept out of help and agent-help "so an agent is not handed it as the obvious next step" (`trail_comment_cmd.go:105-115`).

**Raw API.** `entire api <path>` makes an authenticated request and prints the JSON. Its help says the endpoints "are internal and can change shape without notice; where a purpose-built command exists, its output is the stable interface", and the "prefer a first-class command" advice lives only in agent-help (`api_cmd.go:48-60`).

## Not verified

- Hatchet commands other than `runs` (for example `workflows`, `crons`) were not checked for TTY detection or JSON shape.
- Whether gh (outside `issue view`) or entire (outside `search`) switches format automatically off a TTY was not checked command by command.
