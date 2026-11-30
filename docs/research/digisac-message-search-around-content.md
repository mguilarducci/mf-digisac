# Digisac messages: text search, `around`, rich content and Event sub-kinds

Research for #95 (child of map #56). Four questions, answered from docs and the first-party SDK only:

1. Can a read route search message text?
2. What does `GET /messages/:id/around` return?
3. What do `hsm`, `email` and `data.interactive` messages look like?
4. Can `where` filter `ticket` messages by sub-kind (`data.ticketOpen` / `ticketClose` / `ticketTransfer`)?

No live API call was made, no token was read and the `digisac` binary was not run. The SDK was downloaded with `npm pack` and read, never executed. Read on 2026-11-30.

This note builds on, and does not repeat:

- `docs/research/digisac-message-fields.md` (branch `research/digisac-message-fields`): message fields, `type` values, census of 1000 messages.
- `docs/research/digisac-api-paging-and-filtering.md` (branch `research/digisac-api-paging-and-filtering`): `where` operators, query syntaxes, paging.
- `docs/research/digisac-api-read-surface.md` (branch `research/digisac-api-read-surface`): open question 7, "Whether a text search on messages (`where[text][$iLike]=%foo%`) is allowed and fast enough".
- `docs/adr/0004-timeline-over-messages.md`: the typed lists depend on `where` on `type`, `isComment`, `isFromMe`, `isFromBot`.

Each claim is marked as in the paging note: **PROVEN** (a first-party source states it), **INFERRED** (follows from a source; the reason is given), **UNKNOWN** (only a live call can settle it).

## Sources

| Id | Source |
|----|--------|
| **[SDK]** | `@ikatec/digisac-api-sdk` 4.17.2 from npm (<https://www.npmjs.com/package/@ikatec/digisac-api-sdk>). Paths and line numbers below are inside the tarball (`package/`). Its `package.json` has no `repository`, so the tarball is the only public copy of the source. First party (Ikatec builds Digisac; see the paging note for the evidence). |
| **[PM]** | Official Postman collection "Digisac": <https://documenter.getpostman.com/view/24605757/2sA3BhfaDg>, JSON at `https://documenter.gw.postman.com/api/collections/24605757/2sA3BhfaDg?segregateAuth=true&versionTag=latest`. Request names are quoted. Requests only, no response bodies. |
| **[MAN]** | Official manual (GitBook), page "Ferramentas disponíveis no Chat do APP": <https://digisac.gitbook.io/manual-digisac-2-0/aplicativo-app/inicio-aba-atendimento/ferramentas-disponiveis-no-chat-do-app> |
| **[CENSUS]** | The 1000-message census reported in `digisac-message-fields.md`. Our own observation, not public. |

## Short answer

1. **Text search:** no search route for messages exists in the SDK or Postman. The generic `where` accepts `$like`, `$iLike`, `$regexp`, `$iRegexp` and their negations on any column, so `where.text.$iLike` is valid input, but nobody shows it on `/messages`. A per-account feature flag `search-messages` ("full-text search over messages") exists, and the app has a "search in chat" box, so the backend has some search; its route is undocumented.
2. **`around`:** `GET /messages/:id/around?limit=N` returns a bare `Message[]` (no page envelope). The SDK says "N before and N after", so `limit` is per side. Order, whether the anchor is included, the default `limit` and the scope (Contact, Ticket, type) are not documented.
3. **Rich content:** a template is sent as `type: "chat"` + `hsmId` + `parameters` (Meta's component format). Stored, the message has `hsmId`, `data.hsmParameters` (untyped) and the includes `hsm` (the template), `hsmFile` and `interpolatedHsmMessage` (`{header, body, footer, buttons}`, the rendered text). An e-mail has `data.subject`, `data.mail`, `data.textFromMail` and the `files` include; cc exists only on the send payload (`ccs`). `data.interactive` is not typed on `Message`, but the `InteractiveMessage` resource types its content: `list`, `button`, `cta_url`, `request_contact_info`, each with `header`, `body`, `footer`, `action`.
4. **Event sub-kind:** the SDK does not type `data.ticketOpen/Close/Transfer`. Filtering a JSON key with dotted notation is proven on contacts (`where[data.number][$iLike]`), so `where["data.ticketOpen"]` is very likely accepted on messages. The value of these keys is not recorded anywhere we have. Keep it server-side if the live check passes; otherwise filter client-side inside `events list`, which ADR 0004 already pushes to `where[type]=ticket`.

## 1. Text search on messages

### No search route — PROVEN (absence in both first-party sources)

- [SDK] `src/apis/messages/MessagesApi.ts` (whole file, 187 lines) defines the routes `GET/POST/PATCH /messages`, `/forward`, `/:id/revoke`, `/:id/revoke-reaction`, `/send-vcards`, `/:id/send-reaction`, `/magic-text`, `/check-summary`, `DELETE /many`, `/:id/summarize`, `/:id/out-of-range`, `/:id/sync-file`, `/:id/around`. None searches.
- `grep -i search` over the whole SDK `src/` finds only `src/apis/accounts/types.ts:76-77` (the flag below), `src/apis/campaigns/types.ts:278,305` (`title`, `search`) and `src/apis/bots/types.ts:535` (search fields of other routes). So where a route has a search parameter, the SDK documents it; messages have none.
- [PM] has three message reads only: "Listar mensagens" `GET /api/v1/messages?perPage=40`, "Buscar total de mensagens do contato" `GET /api/v1/messages?where[contactId]=...`, "Buscar mensagem include=file" `GET /api/v1/messages/{{messageId}}?include[0]=file`. No text filter.

### A search feature exists, route unknown — PROVEN (flag), UNKNOWN (route)

- [SDK] `src/apis/accounts/types.ts:76-77`: `/** Enables full-text search over messages and conversation history. */ 'search-messages'?: boolean`. It is a per-account setting, so search may be off on some accounts.
- [MAN] "**Pesquisar no chat:** Para pesquisar mensagens dentro da conversa, selecione os **três pontinhos** e clique em **Pesquisar** e digite as **palavras-chave** desejadas." So the app searches inside one conversation by keywords.
- Which request the app sends for that search (a `where.text` on `/messages`, a dedicated route, or a full-text index) is UNKNOWN. "Full-text" in the flag description hints at a database text index rather than `ILIKE`, but that is a reading of one comment.

### `where` operators on `text` — PROVEN (type), INFERRED (on `/messages`)

- [SDK] `src/core/types.ts:18-27` `StringOperators` (lines 19-26): `$like`, `$notLike`, `$iLike`, `$notILike`, `$regexp`, `$notRegexp`, `$iRegexp`, `$notIRegexp`. Lines 43-47: `WhereFields<T>` maps every key of the model to a value or these operators, so `where: { text: { $iLike: '%boleto%' } }` type-checks for `MessagesApi` (`BaseCrudApi<Message, ...>`, `MessagesApi.ts:23`).
- [SDK] `README.md:163-170` lists `$like`, `$iLike` as "Pattern matching (case-sensitive / insensitive)". The README example uses `name: { $iLike: '%john%' }` on people (`README.md:149`).
- Vendor examples of `$iLike` exist on other routes: campaigns `src/apis/campaigns/scopes/getManyViewScope.ts:27` (`where.title = { $iLike: \`%${filters.title}%\` }`), contacts [PM] "Buscar contato por número de uma conexão específica" `where[data.number][$iLike]=%{{number}}%`.
- On `/messages` it is INFERRED: same generic `getMany`, and no SDK note says `/messages` ignores `where` (unlike `src/apis/absence/types.ts:37`, which says that route does).
- Speed: UNKNOWN. A leading `%` defeats a normal B-tree index; whether `messages.text` has a trigram or full-text index is not documented.

## 2. `GET /messages/:id/around`

### What the SDK states — PROVEN

- [SDK] `src/apis/messages/MessagesApi.ts:178-186`:

  ```ts
  /** Loads messages surrounding a target message (N before and N after), useful for jumping to a specific point in a conversation. */
  around(id: string, query?: LoadAroundQuery, headers?): Promise<Message[]> {
    const queryString = query ? `?${qs.stringify(query)}` : ''
    return this.client.get<Message[]>(`${this.basePath}/${id}/around${queryString}`, headers)
  }
  ```

- [SDK] `src/apis/messages/types.ts:308-310`: `LoadAroundQuery = { limit?: number }`. No other parameter: no `where`, `include`, `order` or page.
- The answer is typed as a bare `Message[]`, not the `Paginated` envelope of `getMany`.
- `limit` is optional: the SDK sends no query when it is omitted (`MessagesApi.test.ts:450-455`).
- Not in [PM]. The only first-party source is the SDK.

### Sibling route — PROVEN

[SDK] `MessagesApi.ts:157-168`: `GET /messages/:id/out-of-range?limit=N` answers `{ outOfRange: boolean }` (`types.ts:304-306`), "whether a message is out of the visible range (i.e. there are more than `limit` messages after it)". The web app most likely calls it first, then `around` when the target is older than what it has loaded (INFERRED from "useful for jumping to a specific point in a conversation").

### What follows — INFERRED

- **`limit` is per side.** "N before and N after" with `N` = `limit`: up to `2 * limit` messages, plus the anchor if it is included.
- **Scope is the anchor's conversation.** "Surrounding ... in a conversation" and the chat use case point to the anchor's Contact. Nothing says Ticket.
- **All types.** No filter parameter exists, so `ticket` rows and comments are very likely included, like the unfiltered chat view.

### Not documented — UNKNOWN

- Order of the array (ascending by `timestamp`, or "before" in descending then "after" in ascending).
- Whether the anchor itself is in the array.
- The default `limit` and its maximum.
- Scope: Contact, Ticket, or the whole service; and whether hidden (`visible: false`) or soft-deleted rows are skipped.
- Whether `include` is honoured (no parameter in the type, but the backend may still read `req.query`), and which relations come by default (e.g. `file`).
- Tie-breaking when several messages share a `timestamp`.

## 3. Message content not yet modelled

The prior note lists the keys. This section gives their shapes.

### `hsm` (WhatsApp Business template)

**How it is sent — PROVEN ([PM], [SDK]).** [PM] "Envio de template com dois parâmetros", "Enviar template com URL no botão", "Enviar template com botão": `POST /api/v1/messages` with

```json
{
  "type": "chat",
  "contactId": "...", "hsmId": "<template id>",
  "files": [], "uploadingFiles": false, "replyTo": null, "file": {},
  "parameters": [
    { "type": "body", "parameters": [ { "type": "text", "text": "..." }, { "type": "text", "text": "..." } ] },
    { "type": "button", "sub_type": "url", "index": 0, "parameters": [ { "type": "text", "text": "..." } ] }
  ]
}
```

`parameters` is Meta's Cloud API component-parameter format. [SDK] `src/apis/messages/types.ts:203-205,221-224`: `hsmId`, `hsm`, `hsmFileId`, `parameters` ("Template parameters of a WhatsApp Business HSM"), `fileTemplate` ("Header media of a WhatsApp Business HSM").

**Stored message — PROVEN (types), shapes partly UNKNOWN.**

| Where | Type [SDK] | Meaning |
|---|---|---|
| `hsmId` | `string \| null` (`types.ts:120`) | Template id. |
| `data.hsmParameters` | `unknown` (`types.ts:30`) | The parameters. Most likely the `parameters` array sent (INFERRED from the name); shape UNKNOWN. |
| `data.hsmDecremented` | `boolean` (`types.ts:44`) | A template credit was spent. |
| `hsm` include | `WhatsappBusinessTemplate \| null` (`types.ts:149`) | The template: `id`, `name`, `internalName`, `language`, `category`, `status`, `messageType` (`'text_only' \| 'interactive'`), `components[]` (`src/apis/whatsappBusinessTemplates/types.ts:1-53`). |
| `components[]` | `{type: 'HEADER'\|'BODY'\|'FOOTER'\|'BUTTONS', format?: 'TEXT'\|'IMAGE'\|'VIDEO'\|'DOCUMENT', text?, params?, buttons?[]}` (`whatsappBusinessTemplates/types.ts:7-27`) | Template text with `{{1}}` placeholders. |
| `hsmFile` include | `File \| null` (`types.ts:150`) | Header media. |
| `interpolatedHsmMessage` include | `{ header: unknown; body: string; footer: string; buttons: unknown[] }` (`types.ts:154-159`) | The template rendered with the parameters: the readable text. `header` and `buttons` are untyped. |

Not documented:

- Stored `type`. The send uses `type: "chat"` and the SDK lists `hsm` as a type (`types.ts:23`). Whether the backend rewrites it to `hsm` is UNKNOWN. So the CLI should detect a template by `hsmId != null`, not only by `type`.
- `text`: whether it holds the rendered body or stays empty.
- Whether `interpolatedHsmMessage` is a real include accepted by the route or a computed field (it is in `MessageRelationships`, `types.ts:179`, but has no model).

[CENSUS]: `hsmId` was `null` on all 1000 messages, so no sample exists.

### `email`

| Where | Type [SDK] | Meaning |
|---|---|---|
| `type` | `'email'` (`types.ts:17`) | |
| `data.subject` | `unknown` (`types.ts:62`) | Subject. Most likely a string (the send payload types it `string`, `types.ts:229`). |
| `data.mail` | `string` (`types.ts:60`) | Undocumented. Possibly the raw mail or the address (UNKNOWN). |
| `data.textFromMail` | `boolean` (`types.ts:28`) | Undocumented; most likely "`text` was taken from the mail body" (INFERRED). |
| `files` include | `File[]` (`types.ts:143`) | Several attachments. The send payload says: "`attachments`: Files attached to an e-mail. The other connections send a single `file`." (`types.ts:200-201`). |
| `ccs` | send payload only, `unknown[]` (`types.ts:230`) | Copies. **No cc field on the stored `Message` or `MessageData`.** Whether cc is stored (in `data.mail`, or not at all) is UNKNOWN. |

Not documented: the from/to addresses (the contact's address is on the Contact, `src/apis/contacts/types.ts:332`: "Phone number with country code, or the e-mail address for e-mail connections"), HTML vs plain body, whether `file` is also set on an e-mail. [PM] has no e-mail send or read example. [CENSUS]: no `email` message.

### `data.interactive`

- Not typed on `Message` (`MessageData`, `types.ts:27-96`, has no `interactive`). [CENSUS] saw one: `type: "chat"`, `data.interactive = {type: "button", header: {type: "text", text}, body: {text}}`.
- Sent as `interactiveMessage: { interactive: {...} }` on `POST /messages` with `type: "chat"` ([PM] "Enviar mensagem interativa", "Enviar mensagem interativa com botão"; [SDK] `types.ts:212` `interactiveMessage?: unknown`).
- The content type is the one of the `InteractiveMessage` resource, `src/apis/interactiveMessages/types.ts:63-114` (`InteractiveMessageContent`). INFERRED to be what lands in `data.interactive`, because the [CENSUS] sample matches its `button` variant key for key:

| `type` | `header` | `body` / `footer` | `action` |
|---|---|---|---|
| `list` (`:63-76`) | `{type: 'text', text?: string \| {body}}` | `string \| {text}` | `{button: string, sections: [{title, rows: [{id, title, description?}]}]}` |
| `button` (`:78-92`) | `{type: 'text'\|'document'\|'image'\|'video', text?, document?, image?, video?: {id?, link?, filename?}}` | same | `{buttons: [{type: 'reply', reply: {id, title}}]}` |
| `cta_url` (`:94-101`) | as `button` | same | `{name: 'cta_url', parameters: {display_text, url}}`, plus Digisac's own `channelRedirect` (`:23-32`) |
| `request_contact_info` (`:103-108`) | none | `body` only | `{name?}` |

- `body` and `footer` can be a plain string or `{text}` (`:11`), so decode both.
- The contact's answer (a tapped button or list row) is not typed anywhere. wwebjs names `buttons_response` / `list_response` types, but no Digisac source says how a reply is stored (UNKNOWN; likely a `chat` with the title as `text`).
- Bots also send interactive content (`src/apis/bots/types.ts:125-126`, `interactive?: unknown`), so it can appear with `isFromBot: true`.

## 4. Filtering Events by sub-kind

### What the sources say

- **The keys are not in the SDK.** `MessageData` (`types.ts:27-96`) has no `ticketOpen`, `ticketClose`, `ticketTransfer` or `ticketTransferSnapshot`. They are known only from [CENSUS] (149 / 157 / 49, exactly one per `ticket` row). Their value type was not recorded.
- **Dotted JSON paths work in `where` — PROVEN on contacts.** [PM] "Buscar contato por número de uma conexão específica": `GET /api/v1/contacts?where[data.number][$iLike]=%{{number}}%&where[serviceId]={{serviceId}}`. This is Sequelize's nested-JSON key syntax on a JSON column named `data`, the same column name as on messages.
- **Nested object form type-checks.** `WhereFields<Message>` (`src/core/types.ts:45-47`) gives `data` the type `MessageData | operators`, so `where: { data: { softRevoked: true } }` type-checks; `data: { ticketOpen: ... }` would not (excess property), only because the key is missing from the type.
- **No vendor example filters messages by a `data` key.** (`bulkDestroy` takes `where: Record<string, unknown>`, `types.ts:300-302`, so any key is passed through, but that route is a write.)
- **Ticket history has its own typed sub-kind.** [SDK] `src/apis/tickets/types.ts:38-62`: `TicketTransfer.action: 'opened' | 'transferred' | 'closed' | null`, with `transferredMessageId` linking a step to its message. It is reached only as the `ticketTransfers` include of `GET /tickets/:id` (`types.ts:40-46`), and [PM] "Buscar pelo contactid todos os chamados do cliente trazendo quem encerrou/transferiu" reads it that way. This is not a message list, so it does not help paging Events in timestamp order.

### Answer — INFERRED

`where` on `data.ticketOpen` (dotted, or nested `{"data":{"ticketOpen":...}}` in the JSON `query=` form) is very likely accepted by `/messages`, for three reasons: the same generic list route, the same Sequelize parser, and a proven dotted path on a column of the same name. What is not known is the value to match. If the keys are booleans, `where[data.ticketOpen]=true` (bracket form sends `"true"` as a string, see the paging note, which may not match a JSON boolean; prefer `query=` JSON). If they are objects, use `$ne: null` or a key-exists test.

Recommendation: push it down if the live check passes, because a client-side filter returns short pages (the reason ADR 0004 gives for pushing `type` down). If it fails, the CLI can still filter client-side inside `events list`: `where[type]=ticket` already narrows the rows to Events, and the sub-kind is a cheap check on `data`.

## Needs live check via our CLI

Each item needs the user's explicit authorization; none was run. Report only counts, key names and JSON types, not message content.

**Text search**

1. `GET /api/v1/messages?query={"where":{"contactId":"<id>","text":{"$iLike":"%<word>%"}},"perPage":5}`: accepted or 400; do all rows contain the word; is it case-insensitive; response time on a large Contact and without `contactId` (whole account).
2. Same with `$like`, `$iRegexp`: accepted or not.
3. Whether the account has the `search-messages` flag (`GET /api/v1/me/account` settings), and whether results differ with it off.
4. Accent handling: `%acao%` vs `%ação%`.

**`around`**

5. `GET /api/v1/messages/<id>/around?limit=3`: array length (7 = 3+1+3 with anchor, 6 without), position of the anchor, order of `timestamp`.
6. Same without `limit`: the default.
7. `limit=500`: clamped, refused, or honoured.
8. Anchor near the start of a Contact's history: fewer "before" rows, or rows from another Contact or Ticket? Compare `contactId` and `ticketId` of all rows with the anchor's.
9. Types in the result: are `ticket` rows and comments included?
10. `&include[0]=file`: honoured or ignored.
11. `GET /api/v1/messages/<id>/out-of-range?limit=3` on the same anchor, to confirm "messages after it" semantics.

**Rich content**

12. `GET /api/v1/messages?query={"where":{"hsmId":{"$ne":null}},"perPage":1}`: stored `type` (`hsm` or `chat`), whether `text` is set, the key set and JSON type of `data.hsmParameters`.
13. Same message with `include` of `hsm`, `hsmFile`, `interpolatedHsmMessage`: which come back, and the key set of `interpolatedHsmMessage.header` and `buttons[]`.
14. `GET /api/v1/messages?where[type]=email&perPage=1&include[0]=files`: key set of `data` (`subject` type, `mail` content kind), number of `files`, whether `file` is also set, any cc anywhere.
15. `GET /api/v1/messages?query={"where":{"data.interactive":{"$ne":null}},"perPage":5}` (this also tests a dotted-path filter on messages): `data.interactive.type` values and key sets, compared with the table above.
16. A contact's reply to an interactive message: its `type`, `text` and `data` keys (find one right after a row from item 15, e.g. with `around`).

**Event sub-kind**

17. On one `ticket` row, the JSON type and value shape of `data.ticketOpen`, `data.ticketClose`, `data.ticketTransfer`.
18. `GET /api/v1/messages?query={"where":{"type":"ticket","data.ticketClose":<value from 17>},"perPage":20}`: accepted; every row has `data.ticketClose`; compare the count with `where[type]=ticket` alone.
19. The same in bracket form `where[data.ticketClose]=true`, to see whether string coercion breaks the match.
20. The nested JSON form `{"where":{"data":{"ticketClose":...}}}`, in case the dotted form is refused.
