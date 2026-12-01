# The Timeline: one API route, four typed nouns

> **Amended by [spec #97](https://github.com/mguilarducci/mf-digisac/issues/97) (ADR 0005):** `timeline list` makes one API call per page and classifies each record, in the API's order.
>
> **Amended by [spec #153](https://github.com/paribali-labs/mf-digisac/issues/153):** every record has exactly one kind, from the same function every `get` uses: an Event type (`ticket`, `summary`, `bot_action`) is an Event; otherwise a record marked `isComment` or of type `comment` is a Comment; otherwise it is a Message. An absent or `null` `type` or flag decides nothing, so every Timeline item is a Message, a Comment or an Event, and nothing is dropped (ADR 0002). The earlier `{"kind": "unknown{<raw type>}", "activity": {…}}` item for a record of no kind is gone.

Digisac stores a Contact's messages, internal comments and ticket events as one record type behind one route (`GET /messages`), told apart only by `type` and `isComment`. The CLI splits them into the glossary's **Message**, **Comment** and **Event**, each with its own strictly typed object, and adds the **Timeline**, its own abstraction for all of them in order. The commands are `timeline list`, `messages list|get|download`, `comments list|get` and `events list|get`. Every `list` takes exactly one of `--contact` or `--ticket`. All four run the same query code with a different type filter, which is pushed down to the API's `where` so pages stay full. We chose this because an agent needs a tight schema per kind (a Message has a file and a delivery state; an Event has an assignment) and also needs the whole timeline in order in one call. `timeline` exists only to unify the three kinds, so it has no filter beyond the parent. Don't collapse the typed nouns back into `messages list --kind`, and don't add filters to `timeline list`.

This amends ADR 0001 in two places. A noun follows the glossary, not the API path. A noun that is a CLI abstraction with no API record of its own (`timeline`) is singular and may have only `list`.

Full decision: [Design the message commands](https://github.com/mguilarducci/mf-digisac/issues/64).

## Considered Options

- **One `messages` noun with `--kind`:** rejected. It matches the API path, but it gives one loose schema full of `null`s across three different things.
- **`activities` as the noun:** rejected in favour of `timeline`, which says what the list is (one Contact's Activities in order). **Activity** stays as the name of an item.
- **`contacts timeline <id>` (a verb on the parent):** rejected for the same reasons as in ADR 0001: `--ticket` must fit the same command.

## Consequences

- The typed lists depend on the API honouring `where` on `type`, `isComment`, `isFromMe` and `isFromBot`, with `$or`/`$in`. This is not yet confirmed against the live API. If it fails, filtering on our side would return short or empty pages, so `comments list`, `events list` and the filtered `messages list` would be dropped in favour of `timeline list`.
