# digisac CLI

A read-only command-line interface over the Digisac API (a multichannel support CRM), built mainly for AI agents.

## Language

### Digisac

**Account**:
One company's Digisac, reached at its own address. Every **Service**, **User** and **Contact** lives inside one.
_Avoid_: tenant, workspace, instance

**Service**:
A messaging line that an **Account** has plugged in: one WhatsApp number, one Telegram bot, one e-mail box. Its **Service type** says which kind it is.
_Avoid_: connection, conexão

**Service type**:
The kind of a **Service**, such as `whatsapp`, `whatsapp-business`, `telegram` or `email`. Several types can share one messaging app.
_Avoid_: channel, platform

**Contact**:
Whoever an **Account** talks to on one **Service**: a phone number, an e-mail address, a Telegram user, a group or a broadcast list. The same human on two **Services** is two **Contacts**.
_Avoid_: customer, client, person, cliente

**User**:
Someone who logs in to an **Account** to handle **Contacts**: an attendant, a supervisor or an admin.
_Avoid_: agent, attendant, operator, operador

**Department**:
A queue that **Tickets** sit in, such as Support or Billing.
_Avoid_: queue, fila, sector, setor, team

**Ticket**:
One service case for a **Contact**, from opening to closing. It always sits in a **Department** and is sometimes held by a **User**. A **Contact** has at most one open **Ticket** at a time.
_Avoid_: chamado, atendimento, conversation

**Timeline**:
Every **Activity** of one **Contact**, in time order. A **Ticket**'s **Activities** are a slice of its **Contact**'s **Timeline**. The Digisac API has no such record: it is the CLI's own view over the API's messages.
_Avoid_: conversation, history, chat

**Activity**:
One item of a **Timeline**: a **Message**, a **Comment** or an **Event**. Digisac stores all three as messages.
_Avoid_: entry, timeline item

**Message**:
What an **Account** and a **Contact** send each other, in either direction: a text, a photo, a voice note, a reaction. It has an author: the **Contact**, a **User** or a bot.

**Comment**:
An internal note a **User** writes on a **Contact**'s **Timeline**, which the **Contact** never sees.
_Avoid_: note, nota interna

**Event**:
An **Activity** that Digisac itself writes, such as a **Ticket** being opened, transferred or closed, or a ticket summary. A **User** may have caused it, but nobody wrote it, and the **Contact** never sees it.
_Avoid_: system message

**File**:
The content (a photo, an audio, a document) attached to a **Message**. It can only be reached through its **Message**.
_Avoid_: attachment, media, anexo

### Output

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

### Code

**Wire**:
The Digisac API's JSON as it arrives over the network, mirrored field by field by the structs in `internal/digisac`. The CLI never prints it: the domain packages turn it into their **model** with `fromWire`.
_Avoid_: raw, DTO, API object

**Model**:
The CLI's own type for a resource (a **Contact**, an **Activity**, the current **User**), declared in its domain package. Its fields are the **Detailed view**; it is what the CLI prints.
_Avoid_: view model, output type, schema struct
