# A CLI-owned page token over the API's page numbers, inside a frozen time window

> **Amended by [Decide the code architecture](https://github.com/mguilarducci/mf-digisac/issues/66):** the token holds the API's page number and page size (`{page, per_page, since, until, filters}`), and the next page is simply `page + 1`, one API call per CLI page. So `--limit` is now fixed by the token like every filter: a `--limit` that differs from the token's is a usage error (exit 2). This replaces "Only `--limit` may change" and "the page size can change between calls without breaking the position" below.

> **Amended for `contacts list` (after [Decide the code architecture](https://github.com/mguilarducci/mf-digisac/issues/66)):** not every `list` has a time window. Paging by position is only stable when the order column never changes. A Contact's `last_message_at` changes with every new message, so a Contact on page 1 that gets a message would leave the window and push another Contact off page 2 unseen. `contacts list` therefore takes no `--since`/`--until` and is ordered ascending by `created_at`, so a Contact created while paging lands at the end. Its envelope keeps both keys as `null`. A resource whose time column can change never pages by it.

> **Amended by [spec #153](https://github.com/paribali-labs/mf-digisac/issues/153):** `--limit` passes through. `--limit N` is sent to the API as the page size `perPage=N`, whatever `N` is, and a list without `--limit` sends no `perPage`, so the API's own default applies. The CLI has no default (15) or maximum (50) of its own: the API decides both. The token keeps the page size of the first call (`per_page`, `null` when none was given), so every later page sends the same one, and a later call whose `--limit` differs from the token's, or drops or adds it, is still a usage error. A token holding a page below 1 is still refused. With no `lastPage` from the API, a page that held items may have a next one and only an empty page is the last, whatever the page size: the API may send fewer items than asked, so a short page proves nothing. This replaces the "Page size" rule below.

The Digisac API pages only by offset (`page`, `perPage`) and has no cursor, yet every `list` command pages the AIP-158 way: `--limit` (page size) and an opaque `--page-token`, with `{"items": [...], "next_page_token": "…" | null, "since": "…", "until": "…"}` as the envelope. The CLI makes the token itself. It is an internal structure, serialized and base64url-encoded, that holds the position and the time window already resolved to absolute dates, and `null` is the only end-of-list signal. We chose this because the primary user is an AI agent: it repeats its last call plus one flag and never does offset arithmetic. Freezing the window keeps offset pages stable while new items arrive, and the page size can change between calls without breaking the position. Don't "simplify" it back to `--page`/`--per-page` because the API has them.

The rules:

- **Time window.** Every `list` takes `--since` (default `24h`) and `--until` (default now). Each accepts a duration (`30m`, `24h`, `7d`), RFC 3339, or a bare date (`2026-11-01`, midnight UTC). A duration becomes an absolute date on the first call. The envelope always reports the window used, as RFC 3339 UTC, so an empty `items` under the default window is never mistaken for "nothing at all".
- **Order.** Always ascending by the resource's time column, one key only, as the first-party SDK does. There is no `--order` flag.
- **Page size.** `--limit` is the API's page size, sent as given; without it the API's own default applies (amended above: the CLI once defaulted to 15 and coerced anything above 50 down to 50).
- **Continuing.** As AIP-158 says, the caller repeats the same call and adds `--page-token`. A different filter or window with a token is a usage error (exit 2). Only `--limit` may change.
- **No `--all`** for now. No `total` in the envelope.

Full decision: [Decide the pagination contract](https://github.com/mguilarducci/mf-digisac/issues/62).

## Considered Options

- **`--page`/`--per-page` (the API's own terms):** rejected. The agent would have to repeat the window and do page arithmetic, and an open window shifts offset pages.
- **`--limit` as a total item count (gh) or `--limit` + `--offset` (hatchet):** rejected. Neither gives a value the agent can pass on, and hatchet's offset shifts as data arrives.
- **A token that holds the whole query, so `--page-token` stands alone:** rejected in favour of AIP-158's "repeat the call", which keeps each call readable.
- **A keyset cursor (`--since <last item's time>`):** rejected. Items with equal timestamps are duplicated or skipped across pages.
- **Explicit `total`, `page` and `last_page` fields (hatchet's raw envelope):** rejected in favour of AIP-158's single `next_page_token`.
- **Leaving the window out of the envelope (AIP-158's minimal response):** rejected. With a `24h` default, an agent would read an empty page as "no data" without knowing a filter applied.
