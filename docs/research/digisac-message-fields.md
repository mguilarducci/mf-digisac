# The fields of a Digisac message

Research for #58 (child of map #56). Question: what is the full shape of a message object (every top-level and `data.*` field, every `type` value, every relation reachable through `include`), what does the `file` object hold, how long does its URL stay valid, and which fields are Digisac's own vs mirrored from WhatsApp?

No live API call was made for this note. Read on 2026-11-29.

## Sources

- **[SDK]** `@ikatec/digisac-api-sdk` 4.17.2, the TypeScript SDK published on npm by Ikatec staff (Ikatec builds Digisac; maintainers use `@ikatec.com.br` addresses). Treated as first-party. Paths are inside the package tarball: https://www.npmjs.com/package/@ikatec/digisac-api-sdk
  - `src/apis/messages/types.ts` (`Message`, `MessageData`, `MessageType`, `MessageRelationships`)
  - `src/apis/messages/MessagesApi.ts` (edit, revoke, sync-file routes)
  - `src/apis/files/types.ts`, `src/apis/files/FilesApi.ts` (`File`)
  - `src/apis/tickets/types.ts` (`TicketTransfer`)
  - `src/incommingWebhooks/index.ts` (webhook events)
- **[Postman]** The official Postman collection "Digisac", by Digisac's "Suporte Integração" team (Ikatec logo): https://documenter.getpostman.com/view/24605757/2sA3BhfaDg. It has request examples and no response bodies.
- **[Census]** Our own field census of 1000 real messages (first page of `GET /api/v1/messages` for 25 contacts, one account), taken earlier through our CLI. Only field names, types, counts and enum values are used here; the samples are not committed.
- **[wwebjs]** whatsapp-web.js `src/util/Constants.js` (`MessageTypes`, `MessageAck`), for the WhatsApp Web naming that Digisac mirrors: https://github.com/pedroslopez/whatsapp-web.js/blob/main/src/util/Constants.js
- **[wacli]** openclaw/wacli `internal/store/types.go` (`Message`), for what a raw WhatsApp message carries: https://github.com/openclaw/wacli/blob/main/internal/store/types.go
- **[webhook]** A third-party Go client with captured webhook payloads, used only to confirm value shapes: https://github.com/pericles-luz/go-base/blob/main/pkg/digisac/message_webhook.go

## Answer

- A message is a flat row with about 35 top-level fields, a free-form `data` object whose keys depend on `type` and channel, and up to 17 relations that come only through `include`.
- `type` is an open string. The SDK names 16 values: `chat`, `audio`, `ptt`, `video`, `image`, `document`, `vcard`, `location`, `email`, `sticker`, `comment`, `ticket`, `summary`, `reaction`, `hsm`, `bot_action`, then `| string` [SDK]. The census saw 8: `chat` 482, `ticket` 355, `document` 61, `image` 55, `reaction` 35, `ptt` 8, `sticker` 3, `vcard` 1.
- There is no `revoked` type. A revoked message keeps its row and type and gets `data.softRevoked: true` [SDK `MessagesApi.revoke`]. In the census `deletedAt` was `null` on all 1000.
- In the census, internal comments came as `type: "chat"` with `isComment: true` (27 messages; all `isFromMe`, `sent: false`, `fromId: null`). No message had `type: "comment"`, although the SDK lists it and the Postman "Enviar comentário" request sends `type: "comment"`. The CLI should test `isComment`, not only `type`.
- `file` (from `include[0]=file`) holds `id`, `url`, `name`, `publicFilename`, `checksum`, `mimetype`, `extension`, `data.audioMetadata`, `accountId`, `createdAt`, `updatedAt` [SDK `File`]. **There is no size field.** `url` is a signed storage URL. **No source states how long it stays valid**; this needs a live check.
- Naming that comes from WhatsApp Web: the `type` values `chat`, `ptt`, `vcard`, `sticker`, `location`, `reaction`, `hsm`, and the `data.ack` scale. Everything about tickets, users, departments, bots, origin, comments, visibility and file download is Digisac's own.

## Top-level fields

"Census" is how many of the 1000 messages had the key. "SDK" is the type in `Message` [SDK]. Relations are listed in the next section.

| Field | SDK type | Census (types seen) | Meaning | Own / WA |
|---|---|---|---|---|
| `id` | string | 1000 string | Digisac UUID of the message. | own |
| `type` | MessageType | 1000 string | Kind of message; see "Type values". | WA names + own |
| `text` | string | 537 string; key absent on 463 | Body, caption of a media message, or the emoji of a `reaction`. The key is left out when there is no text (never `null` or `""` in the census): all `ticket`, `ptt`, `sticker`, `vcard`; 6/61 `document` and 14/55 `image` had a caption. | WA body |
| `timestamp` | string | 1000 string (ISO 8601, ms, `Z`) | When the message happened on the channel. | WA |
| `createdAt` / `updatedAt` | string | 1000 string (ISO 8601) | Row timestamps in Digisac. | own |
| `deletedAt` | string \| null | 1000 null | Soft delete of the row. Never set in the census. | own |
| `isFromMe` | boolean | 1000 | Sent from the account's side (agent, bot, comment). `false` on every `ticket` row. | WA `fromMe` |
| `isFromBot` | boolean | 1000 (22 true) | Sent by a bot. In the census the 22 true ones were also the 22 with `data.dontOpenTicket: true`. | own |
| `isComment` | boolean (optional) | 1000 (27 true, all `chat`) | Internal note between agents, never delivered to the contact. | own |
| `sent` | boolean | 1000 (382 false: all `ticket` + all comments) | Delivered to the channel. | own |
| `visible` | boolean | 1000 (all true) | Shown in the chat. | own |
| `obfuscated` | boolean | 1000 (all false) | Content masked (LGPD/privacy feature). | own |
| `origin` | string \| null | 1000: `null`, `bot`, `ticket`, `user` | Who produced it on the account side: `user` (agent), `bot`, `ticket` (internal ticket event), `null` (received, or synced from the phone). Send payloads accept `user` \| `bot` [SDK `CreateMessagePayload`]. | own |
| `accountId` | string | 1000 | Account (tenant). | own |
| `serviceId` | string | 1000 | Connection (service) the message went through. | own |
| `contactId` | string | 1000 | Contact (the conversation). | own |
| `fromId` | string \| null | 1000 (null on 382) | "The contact that sent the message; `null` when it is from the account" [SDK]. In the census it was set on every received message and on 205 of the 232 `isFromMe` `chat` rows, so it is not a reliable direction flag: use `isFromMe`. | own |
| `toId` | string \| null | 1000 null | Recipient contact. Never set in the census. | own |
| `userId` | string \| null | 1000 (set on 318) | "The user that sent the message; `null` for a received one" [SDK]. Never set on `reaction`, `ticket`, `sticker`, `vcard`. | own |
| `ticketId` | string \| null | 1000 (null on 215) | Ticket the message belongs to; `null` when no ticket was open. | own |
| `ticketUserId` | string \| null | 1000 | User assigned to the ticket at the time. | own |
| `ticketDepartmentId` | string \| null | 1000 | Department of the ticket at the time. | own |
| `quotedMessageId` | string \| null | 1000 (set on 70) | The message this one replies to. | WA quoted msg |
| `reactionParentMessageId` | string \| null | 1000 (set on the 35 `reaction`) | The message a `reaction` reacts to. | WA reaction target |
| `isRevokedReaction` | (not in SDK) | 35, all `reaction`, all false | Whether the reaction was later removed. | own |
| `hsmId` | string \| null | 1000 null | WhatsApp Business template used. | own (WABA) |
| `isTranscribing` | boolean (optional) | 1000 null | Audio transcription in progress. | own |
| `transcribeError` | boolean (optional) | 1000 null | Audio transcription failed. | own |
| `quotedMessage` | relation | 1000 null | Always `null` without `include`, even on the 70 with `quotedMessageId`. | relation |
| `reactionParentMessage` | relation | 35 null (the `reaction` rows) | Same: `null` unless included. | relation |
| `mentionedList` | relation | 48 array of `{id, idFromService, name, numberToRender}` | Contacts mentioned in a group message. Came without `include` on the messages that mention someone. | WA mentions |

The Postman ticket requests select message attributes that the census never saw: `isFromSync`, `botId`, `campaignId` [Postman "Buscar todos os chamados da plataforma"]. They exist on the model but the list route did not return them (needs live check).

## `data.*` fields

`MessageData` in the SDK is a long optional list; most keys only appear on some types and channels.

| Field | SDK type | Census | Meaning | Carried by |
|---|---|---|---|---|
| `ack` | number \| `'error'` | 618 number: 1, 2, 3 | Delivery state, WhatsApp scale: -1 error, 0 pending, 1 server, 2 device, 3 read, 4 played [wwebjs `MessageAck`]. The webhook sample shows `-1` and the string `"3"` [webhook], so decode it as number or string. | every non-`ticket` type |
| `isNew` | boolean | 618 (582 true) | Arrived live (not from history sync). | non-`ticket` |
| `isFirst` | boolean | 618 (all false) | First message of the contact. | non-`ticket` |
| `isFromSync` / `isFromFirstSync` | boolean | not seen | Came from a phone history sync. | WhatsApp |
| `dontOpenTicket` | boolean | 22 (all true) | Sent without opening a ticket. | bot sends |
| `dontTransferTicket` / `dontCallBot` | boolean | not seen | Send options echoed back. | sends |
| `edited` | boolean | 13 (all true) | The connection reported a text edit (contact edits included on WhatsApp) [SDK]. | `chat`, `document` |
| `softRevoked` | boolean | 11 (all true) | Message revoked ("deleted for everyone"); the row stays [SDK]. 6 of the 11 kept `text`. | any |
| `hasReaction` | boolean | 29 (all true) | Someone reacted to it; the reactions are the `reactions` include. | any |
| `mentionedList` | `{id}[]` | 48: `{id, isMe, serviceId}[]` | Raw mentions; the SDK type misses `isMe` and `serviceId`. | `chat` in groups |
| `fileDownload` | `{startedAt, endedAt?, isDownloading, error?}` | 46: all four keys; `error` always false | State of Digisac copying the media from the channel to its storage. | `image`, `document`, `ptt`, `sticker` |
| `hasAudioMetadata` | boolean | 6 | The `file.data.audioMetadata` (duration, peaks) is filled. | `ptt` |
| `mediaFilehash` | string | 3 | WhatsApp media file hash. | `sticker` |
| `mediaId` | string | not seen | Channel media id (WhatsApp Business). | WABA media |
| `vcard` | string | 1: array of `{vcard: string}` | Contact card(s). The census shape (array of objects) differs from the SDK's `string`. | `vcard` |
| `location` | `{lat, lng, previewUrl}` | not seen | Shared location. | `location` |
| `interactive` | (not in SDK) | 1: `{type, header{type, text}, body{text}}`, values `type: "button"`, `header.type: "text"` | Interactive (button/list) message content. | `chat` |
| `ticketOpen` / `ticketClose` / `ticketTransfer` | (not in SDK) | 149 / 157 / 49, exactly one per `ticket` row | Which ticket event the row records. | `ticket` |
| `ticketTransferSnapshot` | (not in SDK) | 355: `{byUserId, comments, createdAt, fromDepartmentId, fromDistribution, fromUserId, toDepartmentId, toUserId}` (ids and `comments` nullable) | Copy of the `TicketTransfer` step [SDK `tickets/types.ts`]: who acted, from/to user and department, comment, whether the distribution did it. | `ticket` |
| `whatsappMessageId` | string | not seen | The WhatsApp message id. | WhatsApp |
| `ctwaReferral` | object | not seen | Click-to-WhatsApp ad that started the chat (`sourceUrl`, `headline`, `ctwaClid`, ...). | WhatsApp |
| `hsmParameters`, `hsmDecremented` | unknown, boolean | not seen | Template parameters, template credit spent. | `hsm` |
| `textFromMail`, `mail`, `subject` | boolean, string, unknown | not seen | E-mail channel. | `email` |
| `RAInteractionTypeId`, `resourceId` | number, string | not seen | Reclame Aqui channel. | RA channel |
| `isSurveyResponse`, `surveyExpired` | boolean | not seen | Answer to a satisfaction survey. | `chat` |
| `error`, `errorDescription` | unknown, string | not seen | Send failure. | failed sends |
| `blockedFile` | `{fileName, extension, mimetype, reason, blockedAt}` | not seen | Media refused by the account's blocked-extension rule. | media |
| `startBlockedAt`, `endBlockedAt`, `unblockUntilAt` | string | not seen | Contact blocking window. | any |
| `showMessage`, `transcriptionOrigin`, `scheduleId`, `contact` | boolean, string, string, Contact | not seen | Display flag, transcription source, schedule that sent it, embedded contact. | various |

## Type values

| `type` | Source | Census | Notes |
|---|---|---|---|
| `chat` | SDK, wwebjs `TEXT` | 482 | Text. Also internal comments (`isComment: true`) and interactive messages (`data.interactive`). |
| `image` | SDK, wwebjs | 55 | `file`; `text` is the caption. |
| `video` | SDK, wwebjs | 0 | `file`. |
| `audio` | SDK, wwebjs | 0 | Audio sent as a file. |
| `ptt` | SDK, wwebjs `VOICE` | 8 | Voice note; `data.hasAudioMetadata`. |
| `document` | SDK, wwebjs | 61 | `file`; `text` is the caption. |
| `sticker` | SDK, wwebjs | 3 | `file`; `data.mediaFilehash`. |
| `vcard` | SDK, wwebjs `CONTACT_CARD` | 1 | `data.vcard`. |
| `location` | SDK, wwebjs | 0 | `data.location`. |
| `reaction` | SDK, wwebjs | 35 | `text` = emoji; `reactionParentMessageId`; `isRevokedReaction`. |
| `hsm` | SDK, wwebjs | 0 | WhatsApp Business template; `hsmId`, `hsm`, `hsmFile`, `interpolatedHsmMessage`. |
| `email` | SDK | 0 | E-mail channel; `files`, `data.mail`, `data.subject`. |
| `ticket` | SDK | 355 | Internal ticket event: `origin: "ticket"`, `sent: false`, no `text`, no `ack`; `data.ticketOpen/Close/Transfer` + `data.ticketTransferSnapshot`. |
| `comment` | SDK, Postman send | 0 | See the comment note in "Answer". |
| `summary` | SDK | 0 | AI summary of a ticket [SDK `MessagesApi.summarize`]. |
| `bot_action` | SDK | 0 | Bot step record. |
| others | SDK `\| string` | 0 | wwebjs has more types (`revoked`, `call_log`, `e2e_notification`, `multi_vcard`, `poll_creation`, `list_response`, `buttons_response`...). No source says Digisac stores them; Digisac uses `data.softRevoked` instead of `revoked`. Treat any unknown value as a plain message. |

## Relations (`include`)

`MessageRelationships` [SDK]. The REST form is `include[0]=<name>` (as in Postman "Buscar mensagem include=file") or a `query={"include":[...]}` JSON parameter with nested includes and `attributes` (as in the Postman ticket requests).

| Include | Type | What it is |
|---|---|---|
| `file` | File \| null | The media of the message. |
| `files` | File[] | Several files (e-mail attachments). |
| `thumbnail` | File \| null | Thumbnail of an image/video. |
| `preview` | File \| null | Preview (e.g. a document's first page). |
| `contact` | Contact | The conversation's contact. |
| `from` | Contact | The contact that sent it. |
| `user` | User \| null | The agent who sent it. |
| `ticket` | Ticket \| null | Its ticket. |
| `ticketUser` | User \| null | User assigned to the ticket. |
| `ticketDepartment` | Department \| null | Ticket's department. |
| `quotedMessage` | Message \| null | The message replied to. |
| `reactions` | Message[] | The `reaction` messages on this one. |
| `reactionParentMessage` | Message \| null | What a `reaction` reacts to. |
| `mentionedList` | MessageMention[] | Mentioned contacts (already present without include in the census). |
| `hsm` | WhatsappBusinessTemplate \| null | The template. |
| `hsmFile` | File \| null | The template header media. |
| `interpolatedHsmMessage` | `{header, body, footer, buttons}` | The template rendered with its parameters. |

There is no `service` or `to` include on messages in the SDK; reach the service through `contact` (`contact.service`), as the Postman ticket requests do. Webhook payloads (`message.created`, `message.updated`) carry the message without any relation [SDK `incommingWebhooks`]; captured payloads show a `files: null` key there [webhook].

## The `file` object

From `File` [SDK `files/types.ts`]:

| Field | Type | Meaning |
|---|---|---|
| `id` | string | File UUID. |
| `url` | string | "Signed URL to download the content." |
| `name` | string \| null | Original file name. |
| `publicFilename` | string \| null | Name in storage, `<id>.<extension>`. |
| `checksum` | string \| null | Content checksum (algorithm not stated). |
| `mimetype` | string | e.g. `image/jpeg`, `application/pdf`. |
| `extension` | string | File extension. |
| `data.audioMetadata` | `{duration?, bitRate?, sampleRate?, channels?, peaks?}` | Audio only. |
| `accountId`, `createdAt`, `updatedAt` | string | Row fields. |

- There is no size field. The SDK lists `isEncrypted`, `iv`, `attachedId`, `attachedType`, `storage` (`s3`, `oracle`, `fs`, ...), `serviceId` and `deletedAt` as "never answered: the file transformer leaves it out".
- The download is "the signed download `GET /files/:accountId/:filename`"; there is no `GET /files/:id` (404) [SDK `FilesApi`]. So a file can only be reached through its message (`include=file`), and a fresh signed URL means reading the message again.
- The URL is signed by the storage, which refuses an `Authorization` header [SDK `FilesApi.upload`, for the upload URL; assumed the same for the download].
- **Validity:** no source states an expiry. One third-party catalog calls it "a temporary download url" (https://github.com/HelpCode-ai/anythingmcp/blob/main/docs/catalog/connectors/digisac.md) without a number. Treat it as short-lived: fetch the message right before downloading and never store the URL.
- When the media is not yet in Digisac's storage, `data.fileDownload.isDownloading` is true. `POST /messages/:id/sync-file` re-downloads it from the channel [SDK], but that is a write and out of scope for a read-only CLI.

## Digisac vs WhatsApp

Compared with what WhatsApp carries [wacli `Message`]:

- **Mirrored (renamed):** `timestamp`, `isFromMe` (FromMe), `text` (Text/MediaCaption), `type` (MediaType + wwebjs type names), `quotedMessageId` (QuotedMsgID, but as a Digisac UUID), `reactionParentMessageId` + `text` (ReactionToID + ReactionEmoji), `data.edited` (Edited), `data.softRevoked` (Revoked), `data.ack` (DeliveredTo/ReadBy as one scale), `mentionedList`, `data.vcard`, `data.location`, `data.mediaFilehash` (FileSHA256), `data.whatsappMessageId` (MsgID), `file.mimetype` / `file.name` (MimeType / Filename).
- **WhatsApp fields with no Digisac counterpart seen:** IsForwarded / ForwardingScore, Starred, DeletedForMe, Buttons as structured data (Digisac has `data.interactive` for its own sent messages), the raw JIDs (Digisac exposes contact UUIDs; the phone number lives on the contact), media keys and direct paths (Digisac stores its own copy).
- **Digisac's own:** everything about tickets (`ticketId`, `ticketUserId`, `ticketDepartmentId`, the `ticket` type and its `data`), `userId`, `isFromBot`, `origin`, `isComment`, `sent`, `visible`, `obfuscated`, `accountId`, `serviceId`, `contactId`, `hsmId`, transcription fields, `data.fileDownload`, `data.dontOpenTicket`, `isRevokedReaction`, and the `file` record.

## What this means for our decoding

`internal/digisac/client.go` today:

- `MessageTypeComment = "comment"` and `Sender()` test `type`. The census shows comments as `chat` + `isComment: true`, so `Sender()` should also test `isComment`.
- `IsDeleted()` reads `deletedAt`, which was never set. A revoked message is `data.softRevoked: true`; decide whether the CLI shows that as deleted.
- `data.ack` must accept a number or a string.
- `text` is absent (not `null`) on media without caption, on `ticket` and on voice notes.

## Needs live check via our CLI

Each item would need the user's explicit authorization; none was run. Today the CLI only has `auth`, `contacts list` and `messages list`, so most items need a read it does not have yet (a message by id with `include`, or a raw read such as a future `digisac api GET <path>`). The API path is given for each.

1. **How long `file.url` stays valid.** Read one media message twice, some minutes apart, and compare the signed query (look for an `Expires`/`X-Amz-Expires`-style parameter): `GET /api/v1/messages/<id>?include[0]=file`, then report only the query parameter names and the expiry value, not the URL.
2. **The real `file` shape.** Same request: list the keys of `file` and their JSON types, to confirm the SDK list and that there is no size field.
3. **Whether `type: "comment"` exists in stored messages.** `GET /api/v1/messages?where[type]=comment&perPage=1` and `GET /api/v1/messages?where[isComment]=true&perPage=1`, comparing counts/types only.
4. **Types never seen in the sample** (`audio`, `video`, `location`, `hsm`, `email`, `summary`, `bot_action`, and wwebjs-only ones such as `revoked`, `call_log`, `multi_vcard`): `GET /api/v1/messages?where[type]=<t>&perPage=1` for each, reporting only whether one exists and its key set.
5. **Hidden attributes** `isFromSync`, `botId`, `campaignId`: `GET /api/v1/messages/<id>?query={"attributes":["id","isFromSync","botId","campaignId"]}`.
6. **Which includes the route accepts.** For each name in the relations table, `GET /api/v1/messages/<id>?include[0]=<name>` and note whether the key appears, is ignored, or errors (the SDK says the tickets route silently drops some includes, so messages may too).
7. **`data.ack` value range in REST** (the census saw 1-3 as numbers; webhooks showed `-1` and `"3"`): a filter such as `where[data.ack]=-1` if supported, otherwise a larger census.
8. **`thumbnail` / `preview` content** on an `image` and a `document`: key set only.
