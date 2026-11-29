# Digisac API read surface

Research for #57 (child of map #56). Collected on 2026-11-29 from docs, public collections and community integrations only. The live API was not called and the `digisac` CLI was not run. Facts that only a live call can settle are listed under [Needs a live check](#needs-a-live-check-via-our-cli).

## Sources

There is no OpenAPI/Swagger spec. The most authoritative public source is the Postman collection that Digisac's integration support team publishes.

| Id | Source | Trust |
|----|--------|-------|
| **[PM]** | Digisac Postman documentation, "Documentação da API Digisac", by the "Suporte Integração" team: <https://documenter.getpostman.com/view/24605757/2sA3BhfaDg> (collection JSON: `https://documenter.gw.postman.com/api/collections/24605757/2sA3BhfaDg?segregateAuth=true&versionTag=latest`) | First party. About 300 requests. Request examples only, no sample responses. |
| **[PM2]** | Second public Postman workspace "Digisac": <https://www.postman.com/universal-zodiac-965186/digisac/documentation/ua9hyq5/digisac> | Unknown owner. Uses `{{host}}/v1/...` paths. |
| **[MAN]** | Manual Digisac (official GitBook), Token e Webhook: <https://digisac.gitbook.io/manual-digisac-2-0/menu-do-usuario/conta/token-e-webhook> | First party, end-user manual. |
| **[NEKT]** | Nekt's Digisac connector docs, with endpoint and field tables: <https://docs.nekt.com/sources/digisac> | Third party. Built against [PM]. Good field descriptions. |
| **[AMCP]** | AnythingMCP Digisac connector: docs <https://github.com/HelpCode-ai/anythingmcp/blob/46f0585238626333d9ef3a7114c36cb722df3e09/docs/catalog/connectors/digisac.md> and adapter <https://github.com/HelpCode-ai/anythingmcp/blob/46f0585238626333d9ef3a7114c36cb722df3e09/packages/backend/src/adapters/br/digisac.json> | Third party. Has notes on the response envelope and errors. |
| **[GEM]** | `douglara/digisac` Ruby gem: <https://github.com/douglara/digisac/blob/HEAD/lib/digisac/messages.rb> | Community, small. |
| **[CODE]** | This repo: `internal/digisac/client.go` | Our own usage, built against a real account. |

## Authentication

- Every request sends `Authorization: Bearer <token>`. In [PM], 297 of the requests inherit a collection-level bearer auth, and only 2 have no auth: `POST /api/v1/oauth/token` and the PDF export. [CODE] does the same.
- Tokens come from the UI: **Menu do Usuário > Conta > (API >) Tokens de acesso pessoal > Gerar token** [MAN]. The token is shown once, can expire after 30, 90 or 180 days or 1 year, or never, and has the permissions of the user who created it. An operator's token is refused on parts of the platform [NEKT], and a supervisor or admin token sees every department [AMCP].
- An alternative is `POST /api/v1/oauth/token` with `{"grant_type":"password","client_id":"api","client_secret":"secret","username":<email>,"password":<password>}` [PM]. Our CLI does not need it.
- Base URL: each account has its own host, such as `https://<company>.digisac.chat`, `.digisac.co` or `.digisac.app`, with `/api/v1` after it [NEKT][AMCP]. [PM2] writes `{{host}}/v1/...`, so its `host` variable most likely already includes `/api`.
- `GET /api/v1/me` returns the token's user [PM][CODE]. [AMCP] says this includes the account, roles and departments.
- [PM] also lists the token's own tokens and webhooks: `GET /api/v1/me/tokens`, `GET /api/v1/me/tokens/{id}`, `GET /api/v1/me/webhooks`, `GET /api/v1/me/webhooks/{id}`.

## Query conventions

Every list endpoint is `GET /api/v1/<resource>`. Each resource also has a single-item `GET /api/v1/<resource>/{id}`, except where the table below says otherwise. The server looks like a Sequelize-backed REST layer: filters use model and column names, the operators use `$` names, and `include` names model associations. This is inferred from the query shapes in [PM]; the docs never say it.

There are two equivalent ways to pass a query.

1. **Bracket params** (this is what [CODE], [GEM] and the [AMCP] adapter use):
   - `where[contactId]=<id>`, `where[serviceId]=<id>`
   - nested column plus operator: `where[data.number][$iLike]=%5511%` [PM][GEM]
   - `order[0][0]=timestamp&order[0][1]=DESC` [CODE][GEM][AMCP]
   - `include[0]=tags`, `include[0]=file`, or a nested include such as `include[0][model]=contact&include[0][include][0]=avatar` [PM]
   - `page=N&perPage=N` [PM][CODE]
2. **One JSON `query` param**, URL-encoded. It holds `where`, `include`, `order`, `attributes`, `page`, `perPage` and `distinct` [PM]. For example:
   ```
   /api/v1/tickets?query={"where":{"isOpen":true,"departmentId":"<id>"},
     "include":[{"model":"contact","required":true,"where":{"visible":true}}],
     "order":[["updatedAt","DESC"]],"page":1,"perPage":15}
   ```
   - `attributes: [...]` picks which columns come back, and also works inside an include [PM].
   - An include entry is a string (`"file"`) or an object `{model, attributes, where, required, include, through}`. `required: true` turns it into an inner join, which filters the parent rows [PM].
   - Operators: `$eq`, `$in`, `$iLike` (with `%` wildcards), `$gt`, `$gte`, `$lt`, `$lte`, `$and`, `$or` [PM][AMCP].
   - [AMCP] says a `perPage` inside `query` wins over the top-level `perPage`.

Some endpoints also take their own top-level params:

- `GET /tickets?startPeriod=<ISO>&endPeriod=<ISO>` [PM][AMCP]
- `GET /contacts/exists?numbers[]=<n>&serviceId=<id>` [PM]
- `GET /absence?filters[createdAt]=...&filters[endedAt]=...` [PM]
- the dashboard and `answers/overview` reports, which take `from`, `to`, `startPeriod`, `endPeriod`, `departmentId`, `userId`, `serviceId`, `periodType`, `status` and `type` [PM]

**Pagination envelope.** A list returns `{data: [...], total, currentPage, lastPage}`, and `page` starts at 1 [AMCP]. [CODE] decodes `data`, `total` and `lastPage`. None of the docs states a default or a maximum `perPage`:

- the examples in [PM] use 15 to 50, most often 40
- [AMCP] advises 20 to 50 because large includes make big responses
- [GEM] sends `limit=20` on messages, which may be another name for the page size

**Errors.** Errors come back as `{"error","message","status"}` [AMCP]:

- 401: bad or deleted token
- 403: the user lacks permission
- 404: unknown id
- 400: bad parameter, or a disconnected connection
- 500: an unknown column in `where`, `order` or `attributes`; the message names the column

**Soft delete.** Most records carry `createdAt`, `updatedAt` and `deletedAt`, and many config records also carry `archivedAt` [NEKT]. [PM] filters active connections with `where: {archivedAt: {$eq: null}}`.

## Resources (read endpoints)

All paths are under `/api/v1` and come from [PM] unless marked otherwise. "Single item" means `GET /<resource>/{id}` is documented. Where a table cell or bullet lists ids, these are the foreign keys each record carries. Every record also carries `accountId` [NEKT].

### Core conversation data

| Resource | List / single item | What it is | Ids it carries |
|----------|--------------------|-----------|----------------|
| `contacts` | list, single item | A conversation partner on **one** connection: a number, an e-mail address or a Telegram user. The same human on two connections is two contacts. Groups and broadcast lists are contacts too (`isGroup`, `isBroadcast`). `data.number` holds the WhatsApp number, with the country code and no `+`. | `serviceId`, `personId`, `defaultDepartmentId`, `defaultUserId`, `lastMessageId` [NEKT] |
| `messages` | list, single item | Every timeline entry in both directions. `type` is one of `chat`, `image`, `audio`, `ptt`, `video` or `document`; or `ticket` or `comment`, which are system entries and internal notes. Also `isFromMe`, `isFromBot`, `isFromSync`, `origin`, `data.ack`, `quotedMessageId` and `visible`. | `contactId`, `serviceId`, `ticketId`, `userId`, `botId`, `campaignId`, `fromId`, `toId`, `ticketUserId`, `ticketDepartmentId`, `quotedMessageId` [NEKT] |
| `tickets` ("chamados") | list, single item | One service session with a contact, from open to close. Fields include `protocol`, `isOpen`, `origin`, `startedAt` and `endedAt`. | `contactId`, `userId`, `departmentId`, `serviceId`, `botId`, `firstMessageId`, `lastMessageId` [NEKT] |
| `services` ("conexões") | list, single item | A connection: one WhatsApp number, WABA line, Telegram bot, Instagram account, e-mail box or webchat. `type` is a value such as `whatsapp` or `whatsapp-business`. Contacts and messages point here through `serviceId`. | `botId`, `defaultDepartmentId` |
| `people` | list, single item | Groups the contacts of one human across connections. Has `name` and `document` (for example a CPF). | (contacts point here via `personId`) |
| `organizations` | list, single item | A grouping of people. | — |

Details for these resources:

- **Messages and files.** There is no separate `files` endpoint. A message's attachment comes with `GET /messages/{id}?include[0]=file` [PM][AMCP]. According to [AMCP], this returns the file name, mimetype and a temporary download URL. [NEKT] instead shows a `files` array on a message. Which shape the API really returns, and whether `include=file` also works on a list, needs a live check.
- **Messages for one contact.** `GET /messages?where[contactId]=<id>` [PM][CODE]. [GEM] also adds `where[visible]=true`. The default order is not documented, so [CODE], [GEM] and [AMCP] all send `order[0][0]=timestamp&order[0][1]=DESC`.
- **Tickets.**
  - Filter with `where[contactId]` or with a JSON `query` on `isOpen`, `departmentId` and so on.
  - Nested includes reach a ticket's related records: `contact` (and through it `service`, `tags`, `person`, `avatar`, `thumbAvatar`), `user`, `department`, `ticketTopics`, `firstMessage`, `account`, and `ticketTransfers` (each with `byUser`) [PM].
  - `ticketTransfers` is the routing history of a ticket, and it is reachable only as an include.
- **Contacts.**
  - Filters seen in the docs: `where[serviceId]`, and `where[data.number][$iLike]` for a search by number.
  - Includes: `tags`, `person`, `customFieldValues.customField`, and `lastMessage` [PM][NEKT].
  - `GET /contacts/exists?numbers[]=...&serviceId=...` checks whether a number is on WhatsApp. It is a read, but it may go out to the channel [PM].
- **WhatsApp groups.** `GET /whatsapp/groups/service/{serviceId}` lists a connection's WhatsApp groups [PM].
- **Ticket PDF.** `GET {base}/pdf/tickets/{ticketId}/pt-BR?pdf=1&lng=pt-BR` exports a ticket's history as a PDF. It sits outside `/api/v1`, and [PM] sends it without auth.

### Organisation and routing

| Resource | List / single item | What it is | Ids |
|----------|--------------------|-----------|-----|
| `users` | list, single item | Agents and admins. Fields include `status` (online, away and so on), `active`, `isSuperAdmin` and `archivedAt`. Includes: `departments`, `roles`. | `timetableId` |
| `departments` | list, single item | A queue that tickets are routed to. | `distributionId` |
| `roles` ("cargos") | list, single item | Permission profiles. Include: `permissions`. | — |
| `distribution` | list, single item | Rules that spread tickets across agents. | — |
| `tags` | list, single item | Contact labels (`label`, `backgroundColor`). Contacts reach them through `include tags`. | — |
| `ticket-topics` ("assuntos") | list, single item | The subjects an agent picks when closing a ticket. Tickets reach them through `include ticketTopics`. | — |
| `custom-fields` | list, single item | Definitions of extra contact fields. A contact's values come through `include customFieldValues`. | — |
| `quick-replies` | list, single item | Canned texts. Include: `departments`. | — |
| `holiday` | list, single item | Non-working dates. | — |
| `absence` | list | Agent absences. Takes `filters[...]` and `include=user`. | `userId` (via include) |

### Automation, campaigns, sales

| Resource | List / single item | What it is | Ids |
|----------|--------------------|-----------|-----|
| `bots` | list, single item | Chatbots. `settings.botCreatedVersion` is `v1`, `v2` or `v3`. | — |
| `campaigns` | list, single item, plus `/{id}/stats` | Bulk-message campaigns. Includes: `service`, `tags`, `messages.file`, `createdBy`, `sentBy`. | `serviceId`, `createdById`, `sentById` [NEKT] |
| `schedule` | list, single item | Scheduled messages or ticket openings. | `contactId`, `departmentId`, `userId` [NEKT] |
| `interactive-messages` | list, single item | Reusable button and list menus. | — |
| `whatsapp-business-templates` | list, single item, plus `/count` | WABA templates (HSM). | `serviceId` |
| `pipelines` | list, single item | Sales funnels, each with `stages`. | — |
| `cards` | list, single item | Sales opportunities. Filter with `where.pipelineId`. Include: `pipelineStage`. | `pipelineId`, `pipelineStageId`, `contactId`, `ownerId`, `statusId`, `reasonId` [NEKT] |
| `kanban-boards`, `kanban-columns`, `kanban-cards` | list | Service kanban boards. Columns are filtered by board, and cards by column. Each card carries a ticket and a contact. | Documented in [AMCP] only. |
| `questions` | list, single item | Satisfaction survey definitions (NPS or CSAT). | — |
| `answers` | list, plus `/overview` (report) | Survey answers. | `questionId`, `contactId`, `ticketId`, `userId`, `departmentId`, `serviceId` [NEKT] |

### Reports and account

These read endpoints return aggregates, not paginated lists:

- `dashboard/general?startPeriod&endPeriod&...`: service statistics for a period.
- `now/resume`, `now/departments-resume`, `now/attendance-resume`: what is happening right now.
- `answers/overview`: survey results.
- `credit-movements` (list, single item, `/balances`): account credits.
- `plans` (list, single item).
- `acceptance-terms` (list, single item).
- `auth-history` (list, single item): a log of logins.
- `notifications` (list).
- `integrations` (list, single item).
- `versions`: the platform version.

These GETs look like reads but are not:

- `GET /notifications/read-all` marks every notification as read [PM]. A read-only CLI must never call it.
- `GET /contacts/exists` may query the channel (see above).

## How the resources relate

```
account ─┬─ services (connection) ──< contacts ──< messages
         │        │                     │  │         │
         │        └─ botId → bots       │  └─ personId → people ── organizations
         │                              │
         │                              └──< tickets ──< messages (ticketId)
         │                                     │  └──< ticketTransfers (include only)
         │                                     ├─ departmentId → departments → distribution
         │                                     ├─ userId → users → roles, departments
         │                                     └─ ticketTopics (M:N)
         ├─ tags  (M:N with contacts)
         ├─ custom-fields ──< customFieldValues (on contacts)
         └─ pipelines ──< cards (contactId, ownerId→users)
```

- A contact belongs to exactly one service, and every message of a contact shares that service.
- A ticket groups a span of a contact's messages. `message.ticketId` links them, and `ticketUserId` and `ticketDepartmentId` snapshot who held the ticket when each message was written.

## Needs a live check via our CLI

These can only be settled by a live call, through `digisac` and only with the user's explicit authorization:

1. The default and maximum `perPage`, and what the API does when a request asks for more than the maximum (clamp it or reject it).
2. The exact envelope keys: is `currentPage` present, is `total` the total across all pages, and is `lastPage` present on every list endpoint? [CODE] assumes `data`, `total` and `lastPage`.
3. The default sort order when no `order` is sent, for each resource.
4. Whether bracket `include[0]=...` and the JSON `query` param work identically on every list endpoint, and which one wins if a request sends both.
5. The shape of a message attachment: is it a `file` object from the include, a `files` array, or both? How long does the temporary download URL last?
6. Whether `GET /messages` with no `where` actually returns messages across the whole account, and how fast. [NEKT] calls it the largest stream.
7. Whether a text search on messages (`where[text][$iLike]=%foo%`) is allowed and fast enough (open question in #56).
8. Whether there are rate limits. None are documented anywhere.
9. What an operator token is refused, compared with an admin token (403 per endpoint).
10. Whether `kanban-*` exists on our account's version (`GET /versions`).
