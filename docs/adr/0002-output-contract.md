# One output contract: JSON off a TTY, snake_case, concise by default

> **Amended by [Decide the pagination contract](https://github.com/mguilarducci/mf-digisac/issues/62):** for now, only the agent's output is built. A TTY gets the same JSON as a pipe, so the table, the table-mode stderr line and the TTY error form below are deferred to [Design the human (TTY) output](https://github.com/mguilarducci/mf-digisac/issues/76). The list envelope's pagination and time-window fields are in ADR 0003.

> **Amended by [Design the message commands](https://github.com/mguilarducci/mf-digisac/issues/64):**
> - **References are objects, never `_id` fields.** A reference to another resource is an object named after the relation, holding the `id` and the resource's human label when the same call returns it: `contact {id, name}`, `user {id, name}`, `department {id, name}`, `ticket {id, protocol}`, a message `{id}`. A label that isn't free is `null`; a missing relation is the whole object as `null`. This replaces the `contact_id` plus `contact_name` rule below. Still no extra call just for a label.
> - **Enums are closed; an unknown value prints inline.** Every known value is listed, in lowercase snake_case. A value the CLI doesn't know never fails the command: the field prints `unknown{<raw value>}`, with the raw value as text and no escaping (`"origin": "unknown{chatgpt}"`, a numeric code as `"unknown{7}"`). There is no separate field for unknown values and no bare `unknown` member. Agents recognise it by the `unknown{` prefix, which no known value can start with. `unknown{<raw value>}` is only for a present, well-typed value: an enum key that is absent, `null` or of the wrong JSON type (such as a number where the API sends a string) prints `null`. The rest of the object, and the rest of the list, print as usual. This replaces "an unknown value passes through". It keeps the Go types strict without letting one rare stored value break a whole page, and the raw value is never lost. `unexpected_response` (exit `1`) is kept for a response whose shape breaks, such as a missing required field. Decided in [Design the contact commands](https://github.com/mguilarducci/mf-digisac/issues/65), replacing an `unknown_values` field.
> - **`kind` names which resource, `type` names the subtype within it.**

> **Amended by [Decide the code architecture](https://github.com/mguilarducci/mf-digisac/issues/66):** `timeline list` has no `--fields` and no `--detailed`. Each item is the Activity's kind plus its Concise view under a key named after that kind: `{"kind": "message", "message": {…}}`, `{"kind": "comment", "comment": {…}}`, `{"kind": "event", "event": {…}}`. `--json` is a global flag that changes nothing while only JSON is built.

> **Amended by [Decide how agents learn the CLI](https://github.com/mguilarducci/mf-digisac/issues/67):** help is not data. `digisac agent-help` and `--help` print text by default, on a TTY or off it, and `agent-help --json` prints the structured form. Every other command keeps JSON off a TTY. Agents read help to learn the surface once, and text is cheaper and easier for them to read than JSON there, as in entire's `agent-help`.

> **Amended by [spec #97](https://github.com/mguilarducci/mf-digisac/issues/97) (ADR 0005):** fields are renamed where the domain package turns the **wire** struct into its **model** (`fromWire`), not in the HTTP client, which keeps the API's camelCase. "Fields are renamed at the HTTP boundary" below means that conversion.

> **Amended by [Decide whether nothing is dropped for every resource](https://github.com/mguilarducci/mf-digisac/issues/93):** for every resource, **nothing meaningful is dropped and no row is hidden**. A `list` never filters rows on its own (archived, invisible, revoked or soft-deleted rows come back like any other), and every API field with meaning gets a typed, CLI-named field in the detailed view. A field may be left out only when it is listed with its reason in the resource's design. A field whose meaning is fully carried by another field (as `is_from_me` is by `author.kind`) counts as kept. `deleted_at` is kept on every resource that has it, even when a read is expected to return it as `null`, so the CLI never hides what the API says. The concise view stays a choice of fields, not a cut.

The rules below apply to every command that prints data, including the utilities (`version`, `auth`):

- **When stdout is not a TTY, it gets JSON.** A TTY gets a table, and `--json` forces JSON on a TTY. The primary user is an AI agent, and it runs without a TTY, so it gets JSON without having to remember a flag.
- **The JSON follows a schema the CLI owns, not the Digisac API's shape.** Every key is snake_case, including the list envelope and the error object, even though the API is camelCase. Fields are renamed at the HTTP boundary.
- **Values follow fixed rules.** Timestamps are RFC 3339 UTC with `Z`. Every documented key is always present: `null` when absent, `[]` when empty. Enums are strings, and an unknown value passes through without failing.
- **Output is concise by default.** A command prints its resource's **concise view**, a small set of fields. `--detailed` prints the **detailed view**, which has every field. `--fields a,b` picks exact top-level fields, implies JSON, and can't be combined with `--detailed`. An unknown field is a usage error that lists the valid fields.
- **A referenced entity's name sits next to its ID** (`contact_id` plus `contact_name`) when the same API call already returns it. Never make an extra call just to fetch a name.
- **Shapes.** `get` prints the bare object. `list` prints an envelope `{"items": [...], ...}`, with the same `items` key for every resource. Its other fields are `next_page_token`, `since` and `until` (ADR 0003). There is no NDJSON.
- **stderr.** In JSON mode, a successful run writes nothing to stderr. Warnings that matter, such as partial or truncated results, go in the JSON body. In table mode, a count line goes to stderr. There is no colour for now. Colour added later appears only on a TTY and respects `NO_COLOR` and `TERM=dumb`.
- **Errors go to stderr, and a failed run writes nothing to stdout.** In JSON mode the error is one line, `{"error":{"code":"not_found","message":"…","hint":"…"}}`. `code` is snake_case and comes from a closed, documented list. Scripts and agents branch on `code`, never on `message`. On a TTY the error is `error: <message>`, followed by `hint: …` when there is a hint.
- **Exit codes are a closed list.** `0` is success, including an empty list. `1` is a runtime failure: an API or network error, or not found. `2` is invalid usage. `4` is not authenticated. Any finer detail lives in `error.code`.

There is no `--jq`, no `-o`, and no raw `digisac api` passthrough (considered later in https://github.com/mguilarducci/mf-digisac/issues/70).

The references disagree, and this contract departs from each of them on purpose. Don't "fix" it back to one of them:

- gh, clig.dev, kubectl and Vercel select JSON only with a flag. Only entire's `search`, Arcjet and `gws` switch on the TTY.
- gh and kubectl use camelCase.
- gh exits `1` on invalid usage, and its `2` means "cancelled".
- gh, hatchet and entire print errors as plain text even under `--json`.

Full decision: [Decide the output contract](https://github.com/mguilarducci/mf-digisac/issues/61). Sources: [reference CLIs](https://github.com/mguilarducci/mf-digisac/blob/research/output-contract-references/docs/research/output-contract-references.md), [agent-first practice](https://github.com/mguilarducci/mf-digisac/blob/research/agent-cli-output-practice/docs/research/agent-cli-output-practice.md).

## Considered Options

- **`-o table|json` (hatchet, the old code):** rejected. The `create-cli` rubric reserves `-o` for an output path, and a TTY-driven default makes a format flag mostly unnecessary.
- **gh's `--json <fields>`:** rejected because it forces a field list. Field selection is its own flag, `--fields`.
- **Raw API objects (hatchet, the old code):** rejected. They tie the output to the server's schema, mix casings, and cost an agent tokens (a message has about 35 fields).
- **A bare array for lists (gh, Cloudflare `cf`):** rejected because it has nowhere to put a cursor or a truncation flag, so an agent can't tell "everything" from "page 1".
- **A key named after the plural noun (AWS, AIP-132, Vercel):** rejected in favour of one `items` key, so `.items[]` works for every resource, the same way the closed verb set in ADR 0001 works.
- **Exit codes for not-found or rate-limited:** rejected. The codes stay coarse, as Vercel's do, and `error.code` carries the detail.
