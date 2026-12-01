---
name: digisac
description: Read a Digisac Account (Contacts, Timelines, Messages, Comments, Events) with the read-only digisac CLI. Use when a task needs data from Digisac.
---

The `mf digisac` CLI (`mf-digisac` when it runs on its own) is the source of truth for its own usage. Do not guess its commands or flags.

Run `mf digisac agent-help` (or `mf-digisac agent-help`, where the executable runs on its own, not as an mf plugin) for the map of the commands, which ones you may run unprompted, and the error codes.
Then run `agent-help <noun> [verb]` the same way for one command's flags and examples, and run every command by the name its examples use.

Never call the Digisac API directly and never read the saved token: use the CLI.
