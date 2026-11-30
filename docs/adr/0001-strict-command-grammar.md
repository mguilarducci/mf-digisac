# One strict command grammar: plural nouns, no aliases, a closed verb set

> **Amended by ADR 0004 ([Design the message commands](https://github.com/mguilarducci/mf-digisac/issues/64)):** a noun follows the glossary, not the API path, so one route can back several nouns (`messages`, `comments`, `events`). A noun that is a CLI abstraction with no API record of its own (`timeline`) is singular and may have only `list`.

> **Amended by [Decide the code architecture](https://github.com/mguilarducci/mf-digisac/issues/66):** there are no include flags. Each query asks the API for a fixed set of `include` relations, chosen in the client, so `get` takes no flag to pull related records.

> **Amended by [Decide how agents learn the CLI](https://github.com/mguilarducci/mf-digisac/issues/67):** `agent-help` joins the utilities, next to `auth` and `version`. It is generated from the command tree: bare, it prints a curated map of the commands; `agent-help <noun> [verb]` prints one command's flags.

Every command is `digisac <noun> <verb>`. Each noun is plural and matches its API path (`contacts`, `messages`). Every resource noun takes its verbs from one closed set: `list`, `get`, `download`, maybe `search`, and adding a verb needs a decision on the design map. No command has an alias. We chose this because the primary user is an AI agent that learns the CLI from its generated help and doesn't guess, so aliases only add surface to learn. A shared verb set means learning one noun teaches them all. This is stricter than gh, hatchet and entire, which all have singular or short aliases and verbs that belong to a single noun (`pr merge`, `runs cancel`). Don't "fix" it by adding gh-style aliases or a `view` verb. Full decision: [Decide the command grammar](https://github.com/mguilarducci/mf-digisac/issues/60).

## Considered Options

- **`view` (gh) or `show` (entire) for reading one item:** rejected in favor of `get`, which names the operation (`GET /<resource>/{id}`) and doesn't imply a human display.
- **Children as verbs on the parent (`contacts messages <id>`, as in hatchet) or as nested nouns (as in entire):** rejected in favor of a `--<parent> <id>` filter on the child's own `list`. This keeps each command atomic and independent, and filters can be combined.
