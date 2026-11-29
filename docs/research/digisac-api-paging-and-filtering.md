# Digisac API: paging, filtering and ordering

Research for map #56 (the CLI pagination contract). Question: what does the Digisac REST API allow for time-range filters, ordering and pagination on `/messages`, `/contacts` and `/tickets`, and what does the official SDK expose for listing?

No live API call was made for this note, no token was read, and the `digisac` CLI was not run. The SDK was downloaded with `npm pack` and read, never executed. Read on 2026-11-29.

Each claim is marked:

- **PROVEN**: a first-party source states it. The quote and the path are given.
- **INFERRED**: no source states it, but it follows from what a source states. The reason is given.
- **UNKNOWN**: no source settles it. Only a live call can.

"PROVEN" here means "the vendor says so". The SDK states much of the backend behaviour in its doc comments, often with exact status codes, so its authors read or exercised the backend. But SDK types and comments are not sample responses. Where only a type proves a claim, the note says so.

## Sources

| Id | Source | Trust |
|----|--------|-------|
| **[SDK]** | `@ikatec/digisac-api-sdk` 4.17.2 (npm, last published 2026-11-14), TypeScript source shipped in the tarball under `src/`. Paths below are inside the package. <https://www.npmjs.com/package/@ikatec/digisac-api-sdk> | First party. npm maintainers are `ikateclab <cloud@ikatec.com.br>` and four `@ikatec.com.br` staff (`npm view @ikatec/digisac-api-sdk maintainers`). Digisac's site says "Desenvolvido por Ikatec Engenharia de Software Ltda" (<https://digisac.com.br/es/soluciones/app>). |
| **[PM]** | Official Postman collection "Digisac", JSON at `https://documenter.gw.postman.com/api/collections/24605757/2sA3BhfaDg?segregateAuth=true&versionTag=latest` (view: <https://documenter.getpostman.com/view/24605757/2sA3BhfaDg>) | First party, but request examples only: no response bodies, and most requests have no description. |
| **[MAN]** | Official GitBook manual, <https://digisac.gitbook.io/manual-digisac-2-0/> | First party, end-user manual. Searched; it says nothing about paging or filters. |
| **[CENSUS]** | Our own field census of 1000 real messages, from `docs/research/digisac-message-fields.md` on branch `research/digisac-message-fields` | Our observation of real responses. Not public. |

The third-party connectors used by `research/digisac-api-read-surface` (Nekt, AnythingMCP, the Ruby gem) are not used as evidence here.

## Short answer

- **Time range: yes, through `where` with Sequelize operators.** `$gt`, `$gte`, `$lt`, `$lte`, `$between`, `$notBetween` (and more) are part of the SDK's `where` type, which accepts any column of the model. The vendor shows `createdAt` with `$gte`/`$lte` on campaigns and people. Nobody shows it on `messages.timestamp`; that it works there is inferred.
- **Two query syntaxes, both accepted:** a JSON `?query=<json>` (the SDK default and the web app's format) and bracket notation (`?where[col][$gte]=...`). Bracket notation sends every value as a string.
- **`/tickets?startPeriod&endPeriod` is not proven.** Only one Postman example sends it, with no description. The SDK types the ticket list query as the plain `ListQuery<Ticket>`, with no period fields. `startPeriod`/`endPeriod` are proven only for `/dashboard` (and `answers/overview`).
- **Ordering:** `order` is an array of `[column, 'ASC'|'DESC']` pairs, so several keys are allowed by the type. The default order with no `order` is not documented.
- **Pagination:** `page` and `perPage`. The envelope is `{data, total, limit, skip, currentPage, lastPage, from, to}` (SDK type). `paginate: false` returns a bare array, and `limit`/`offset` exist in the query type. No default or maximum `perPage` is documented for the generic lists. No cursor on these three lists (only `GET /contacts/:id/media` has one). The SDK has no auto-pager.

## 1. Time-range filters

### Operators — PROVEN (type)

[SDK] `src/core/types.ts`:

```ts
type ComparisonOperators<T = Primitive> = {
  $eq?: T
  $ne?: T
  $gt?: T
  $gte?: T
  $lt?: T
  $lte?: T
  $is?: null | boolean
  $not?: T
}
...
type ArrayOperators<T = Primitive> = {
  $in?: T[]
  $notIn?: T[]
  $between?: [T, T]
  $notBetween?: [T, T]
  ...
}
...
type WhereFields<T> = {
  [K in keyof T]?: WhereValue<T[K]>
}
type LogicalOperators<T> = {
  $and?: WhereClause<T> | WhereClause<T>[]
  $or?: WhereClause<T> | WhereClause<T>[]
}
```

`WhereFields<T>` covers every key of the model, so for `MessagesApi` (`BaseCrudApi<Message, ...>`) `where.timestamp: { $gte: ... }` type-checks. The SDK README's "Supported operators" table lists `$eq, $ne, $gt, $gte, $lt, $lte, $like, $iLike, $in, $notIn, $between, $notBetween, $and, $or`. String operators (`$like`, `$iLike`, `$regexp` and their negations) and Postgres array operators (`$contains`, `$overlap`, `$any`, `$all`) are also in the type.

### A date range on `createdAt` — PROVEN (vendor examples, not on messages)

[SDK] `README.md`, "Querying":

```ts
const result = await people.getMany({
  where: {
    name: { $iLike: '%john%' },
    createdAt: { $gte: '2025-01-01' },
    ...
```

[SDK] `src/apis/campaigns/scopes/getManyViewScope.ts` (the query the web app's campaign list sends):

```ts
if (filters.createdAtFrom) {
  $and.push({ createdAt: { $gte: filters.createdAtFrom } })
}
if (filters.createdAtTo) {
  $and.push({ createdAt: { $lte: filters.createdAtTo } })
}
```

[PM] request "Visualizar quem criou e enviou uma campanha":

```
GET {{URL}}/api/v1/campaigns?query={"where":{"$and":[{"createdAt":{"$gte":"{{2024-05-07T00:00:00.000Z}}"}},{"createdAt":{"$lte":"{{2024-05-07T23:00:00.000Z}}"}}]},"order":[["createdAt","DESC"]],...
```

So the vendor passes ISO 8601 strings (with ms and `Z`) and date-only strings to `$gte`/`$lte`.

### On `/messages`, `/contacts`, `/tickets` — INFERRED

No first-party source shows a time filter on these three. It is inferred because:

- all three use the generic `getMany` of `BaseReadApi` (`src/core/BaseReadApi.ts`), which sends the `ListQuery` unchanged to `GET <basePath>`, the same path the campaign and people examples take;
- the `where` type accepts `timestamp`, `createdAt`, `startedAt` and the other columns of section 2.

What is not known: whether a route rejects or ignores some columns. The SDK documents route-level whitelists for `include` (e.g. `src/apis/tickets/types.ts`: "`lastMessage` is out of the include whitelist") but none for `where` on these three routes. Some routes do ignore `where` entirely (`src/apis/absence/types.ts`: "The backend ignores `where` and `include`"), so a per-route check is needed.

### `/tickets?startPeriod=&endPeriod=` — UNKNOWN (likely not a ticket-list filter)

- [PM] request "Buscar chamados por período" is the only source: `GET {{URL}}/api/v1/tickets?startPeriod={{2024-01-01T23:59:59.999Z}}&endPeriod={{2023-01-02T23:59:59.999Z}}`. It has no description, and its example `endPeriod` is a year before `startPeriod`.
- [SDK] has no such field for tickets. `src/apis/tickets/types.ts`: `export type TicketsListQuery = ListQuery<Ticket>`, and `TicketsApi` does not override `getMany`. The SDK documents route-specific query fields in detail elsewhere, so a missing field is a signal, not proof.
- [SDK] proves `startPeriod`/`endPeriod` only for `/dashboard`. `src/apis/dashboard/types.ts`:

  ```ts
  /** ISO date-time. Default: 7 days ago, 00:00. */
  startPeriod?: string
  /** ISO date-time. Default: the end of the `startPeriod` day (or of today). */
  endPeriod?: string
  /**
   * Which ticket date the period filters: opening (`openDate`, the default) or closing. ...
   */
  periodType?: 'openDate' | 'closeDate'
  ```

  [PM] uses the same parameters on `/dashboard/general` and `/answers/overview`. The Postman ticket example most likely copied them. What `/tickets` does with them (ignore, or filter by some column) is UNKNOWN. Use `where[startedAt]` / `where[createdAt]` instead.

### Syntax: JSON `query=` vs brackets — PROVEN

[SDK] `src/core/queryString.ts`:

```ts
 * - `'json'` — `?query=<JSON>`, merged into `req.query` by the backend `parseQuery` middleware.
 *   Keeps `null`, booleans and numbers typed and has no nesting limit.
 * - `'qs'` — bracket notation (`?where[name]=x&page=2`). Readable, but the backend parses it with
 *   `qs` defaults: `null` arrives as `''`, booleans/numbers as strings, and objects nested deeper
 *   than 5 levels (e.g. an `include` inside an `include` with a `where`) are mangled.
...
export const DEFAULT_QUERY_FORMAT: QueryFormat = 'json'
```

[SDK] `README.md`: "`'json'` (default) ... Same format as the Digisac web app."

So both `?query={"where":{"timestamp":{"$gte":"..."}}}` and `?where[timestamp][$gte]=...` reach the same parser. For dates the string coercion of `qs` does not matter (dates are strings anyway). It matters for `null` (`deletedAt: null` becomes `''` in brackets), booleans, numbers and deep nesting. Bracket serialization is `qs.stringify` with defaults, so `order` becomes `order[0][0]=timestamp&order[0][1]=DESC` (INFERRED from `qs` defaults; the repo's `internal/digisac/client.go` already sends this form).

Which wins when `query=` and top-level parameters disagree (for example `perPage` in both): UNKNOWN. The SDK only says the JSON is "merged into `req.query`".

Route-level quirk, PROVEN: [SDK] `src/apis/campaigns/CampaignsApi.ts`: "`getMany({ paginate: false })` answers 400 `FILTER_PARAM_INVALID` with the default `'json'` query format (the route only takes `paginate` as a string)". So a route may validate parameter types; test each route.

## 2. Time columns and their format

All PROVEN as SDK types (`string` is the declared type). The format is PROVEN only where noted.

| Resource | Column | Declared type | Notes |
|----------|--------|---------------|-------|
| Message (`src/apis/messages/types.ts`) | `timestamp` | `string` | When the message happened on the channel. [CENSUS]: ISO 8601 with ms and `Z` on 1000 of 1000. |
| | `createdAt`, `updatedAt` | `string` | Row times. [CENSUS]: ISO 8601. |
| | `deletedAt` | `string \| null` | |
| Contact (`src/apis/contacts/types.ts`) | `createdAt`, `updatedAt` | `string` | |
| | `deletedAt`, `archivedAt` | `string \| null` | |
| | `lastMessageAt`, `lastContactMessageAt` | `string \| null` | Last message overall, last message from the contact. |
| | `acceptedTermAt`, `hsmExpirationTime` | `string \| null` | |
| Ticket (`src/apis/tickets/types.ts`) | `startedAt`, `endedAt` | `string \| null` | Opening and closing. |
| | `createdAt`, `updatedAt` | `string` | `Ticket` declares no `deletedAt`. |

Format:

- ISO 8601 strings are what the vendor sends as filter values (section 1) and what the dashboard documents ("ISO date-time"). No source uses epoch numbers. PROVEN that ISO is accepted as a filter value on `createdAt` (campaigns); INFERRED for the other columns.
- Response format: [CENSUS] for messages only. For contacts and tickets, INFERRED to be the same (same backend, same Sequelize timestamp columns); UNKNOWN until checked.
- Whether `timestamp` is ever later or earlier than `createdAt` (sync, imports) and which one is indexed: UNKNOWN.

## 3. Ordering

- **Syntax — PROVEN (type and examples).** [SDK] `src/core/types.ts`: `order?: [keyof T & string, 'ASC' | 'DESC' | 'asc' | 'desc'][]`. [SDK] README: `order: [['createdAt', 'DESC']]`. [PM]: `"order":[["updatedAt","DESC"]]` on tickets, `"order":[["name","asc"]]` on services (lower case accepted in a vendor example).
- **Several keys — INFERRED.** The type is an array of pairs, which is Sequelize's multi-key form, so `[["timestamp","DESC"],["id","DESC"]]` is valid input. No source shows two keys on a list. Whether the server keeps all of them: UNKNOWN.
- **Ambiguous columns — PROVEN.** [SDK] `src/apis/tickets/TicketsApi.ts` (`exportHistory`): "`order` must name unambiguous columns (e.g. `startedAt`): when a row fails after the header is sent, the answer never ends." With joined `include`s, a column such as `createdAt` exists in several tables, so ordering by it can fail. Relevant if the CLI orders tickets while including `contact`.
- **Ordering on included columns** — PROVEN for cards only: [SDK] `src/apis/cards/types.ts` `order?: [(keyof Card & string) | 'contact.name', 'ASC' | 'DESC'][]`. Not documented for the three resources.
- **Default order with no `order` — UNKNOWN.** No source states it for messages, contacts or tickets. (The only "default order" in the SDK is for the absence report, a custom route.) Ids are UUIDs (`'ticket-uuid'` in the README), so `id` is a stable tie-breaker but not chronological (INFERRED).

## 4. Pagination

- **Parameters — PROVEN.** [SDK] `src/core/types.ts` `ListQuery`: `page?: number`, `perPage?: number`, `limit?: number`, `offset?: number`, `paginate?: boolean`. README: `getMany({ page: 1, perPage: 20, ... })`. [PM] uses `perPage=40` on almost every list, and `"page":1,"perPage":15` inside JSON `query`. `page` starts at 1: PROVEN for credit movements only (`src/apis/creditMovements/types.ts`: "From 1 (`0` answers 500 `Invalid param`)"), INFERRED for the rest.
- **Envelope — PROVEN (type).** [SDK] `src/core/types.ts`:

  ```ts
  export type Paginated<T> = {
    data: T[]
    total: number
    limit: number
    skip: number
    currentPage: number
    lastPage: number
    from: number
    to: number
  }
  ```

  `getMany` returns it for `/messages`, `/contacts` and `/tickets` (all `BaseCrudApi`). This is a declared type; the SDK tests only feed it mocked values. Our own client (`internal/digisac/client.go`) decodes `data` and `lastPage` from real responses. Whether `total` is an exact count on large tables (vs. estimated or capped): UNKNOWN. One route sends `total` and `currentPage` as strings (`src/apis/creditMovements/types.ts`: `total: string`, `currentPage: string | number`), so decode leniently.
- **`limit` and `skip` in the envelope — INFERRED** to be `perPage` and `(page-1)*perPage`, from the names. Not stated.
- **No pagination — PROVEN.** [SDK] `src/core/types.ts` `HasGetMany`: `getMany(query: TQuery & { paginate: false }): Promise<TResponse[]>`, a bare array. [SDK] `src/core/BaseReadApi.ts` `getOne` sends `{ ...query, limit: 1, paginate: false }`, so `limit` is honoured with `paginate: false`. Some routes ignore it: `src/apis/bots/BotsApi.ts` "Always paginated, even with `paginate: false`". Whether `paginate: false` without `limit` on `/messages` returns the whole table (or is capped): UNKNOWN, and risky.
- **`limit`/`offset` with pages — UNKNOWN** for the generic lists. PROVEN only for a special route: `src/apis/quickReplies/QuickRepliesApi.ts` `loadOnDemand`: "`limit`/`offset` instead of pages, and `{ data, total }` instead of the pagination envelope."
- **Default and maximum `perPage` — UNKNOWN** for `/messages`, `/contacts`, `/tickets`. The SDK documents a default and a cap only for the absence report (`src/apis/absence/types.ts`: "Up to 200 (a larger value is clamped, not refused). Defaults to 15."). The web app's campaign scope and several [PM] examples use 15, which hints at 15 as the usual UI default; that is not proof for these routes.
- **Cursor — PROVEN absent on these three lists, present on one other route.** No cursor field in `ListQuery` or `Paginated`. The only cursor is `GET /contacts/:id/media` (`src/apis/contacts/types.ts`: "Cursor-based: pass the previous page's `nextCursor` as `where.cursor`", answer `{ data, limit, hasNextPage, nextCursor }`).
- **How the SDK pages — PROVEN: it does not.** No loop, iterator or `lastPage` handling in `src/` outside the types. Callers pass `page` themselves. The one place the backend pages internally is `exportHistory` (`src/apis/tickets/TicketsApi.ts`): "the route pages through every match itself (`perPage` only sets the size of each batch)". It also warns that a `page` in that query "is read on every batch, so its rows are repeated", which shows `page` is plain offset paging on the server (INFERRED: rows inserted between page requests shift later pages).

## 5. Other list options in the SDK

All PROVEN from [SDK] `src/core/types.ts` `ListQuery` unless noted:

- `attributes` (and `fields`): pick columns. [PM] uses `attributes` on tickets.
- `include`: string or `{ model, as, attributes, include, required, where }`. `required: true` is an inner join that filters the parent (Sequelize semantics; [PM] uses it to filter tickets by contact).
- `distinct: boolean`: [PM] sends `"distinct":true` on ticket lists with includes, presumably so `total` counts parents, not joined rows (INFERRED from Sequelize).
- `subQuery: boolean`: the campaign scope sends `subQuery: false` when it filters through a required include.
- `paranoid: boolean`: in the type. In Sequelize, `paranoid: false` includes soft-deleted rows. Whether the API honours it: UNKNOWN.
- `through`: join-table options for many-to-many includes.
- Count-only routes, PROVEN: `GET /contacts/count` and `POST /contacts/count` (`{ count }`), `GET /tickets/count` and `POST /tickets/count` (`{ count }`, or `{ counts }` with `queries`), plus `GET /tickets/count-open/:serviceId`, `/count-open-by-department/:id`, `/count-open-by-user/:id`. No count route for messages in the SDK.
- `POST /contacts/list` takes the list query in the body and answers `Paginated<Contact>`, for queries too long for a URL (`src/apis/contacts/ContactsApi.ts` `list`).
- Message-window routes, PROVEN: `GET /messages/:id/around?limit=N` ("Loads messages surrounding a target message (N before and N after)") and `GET /messages/:id/out-of-range?limit=N`.
- `getOne(query)`: first match via `limit: 1, paginate: false`.

## What only a live call can settle

1. Default and maximum `perPage` on `/messages`, `/contacts`, `/tickets`, and whether a larger value is clamped or refused.
2. Default order when no `order` is sent.
3. That `where.timestamp` with `$gte`/`$lt` works on `/messages` (and its speed on a large account).
4. That a two-key `order` (`timestamp`, then `id`) is applied in full.
5. What `/tickets` does with `startPeriod`/`endPeriod`.
6. What `paginate: false` without `limit` does on `/messages`.
7. Whether top-level parameters or the JSON `query` win when both are sent.
8. Time format of `createdAt`/`startedAt` etc. in contact and ticket responses.
