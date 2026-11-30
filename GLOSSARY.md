# digisac CLI

A read-only command-line interface over the Digisac API (a multichannel support CRM), built mainly for AI agents.

## Language

**Concise view**:
The small, fixed set of a resource's fields that a command prints by default.
_Avoid_: summary, short output

**Detailed view**:
Every field in a resource's CLI-owned schema, which is a superset of its **Concise view**.
_Avoid_: full output, raw output, verbose

**Page token**:
An opaque value the CLI makes for the next page of a `list`, holding its position and its frozen **Time window**. The Digisac API has no such token.
_Avoid_: cursor, page number, offset

**Time window**:
The `--since`/`--until` range of a `list`, resolved to absolute dates on the first call and kept the same on every later page.
_Avoid_: period, date range
