# Protocol and environment verification

Verified on Linux Mint 22.3 (Zena), Cinnamon 6.6.9, Codex CLI 0.172.0,
Go 1.25.1, and Node.js 24.14.1 on 2026-11-29.

## Installed interface

- `codex --help` lists the experimental `app-server` command.
- `codex app-server --help` supports `stdio://` (default), `--stdio`, Unix
  sockets, and WebSockets. The selected integration transport is stdio.
- `codex login status` reports `Logged in using ChatGPT`.
- Cinnamon's built-in applet examples are installed under
  `/usr/share/cinnamon/applets`; the system reports Cinnamon 6.6.9.

## Official App Server protocol

The current [Codex App Server documentation](https://developers.openai.com/codex/app-server)
documents newline-delimited JSON messages over stdio. Requests have a
`method`, numeric or string `id`, and optional `params`; responses carry the
matching `id` with either `result` or `error`. Notifications have a `method`
and `params` and omit `id`.

Each transport connection must send one `initialize` request before any other
method. The request includes `params.clientInfo` with `name`, `title`, and
`version`. After the successful response, the client sends the
`initialized` notification with empty `params`.

The documented read request is:

```json
{"method":"account/rateLimits/read","id":2}
```

The documented response envelope is `{ "id": 2, "result": { ... } }`.
`result.rateLimits` is the backward-compatible single-bucket view;
`result.rateLimitsByLimitId`, when present, is the multi-bucket view keyed by
limit ID. Each limit can have `limitId`, optional `limitName`, `primary`,
`secondary`, and `rateLimitReachedType`. A window contains
`usedPercent`, `windowDurationMins`, and `resetsAt` (Unix seconds); the
documented example also shows these values may be absent or null in optional
fields. The `account/rateLimits/updated` notification carries changed rate
limit data. The client should prefer `rateLimitsByLimitId` when supplied and
otherwise use `rateLimits` without inventing additional buckets.

Codex App Server uses the existing Codex managed authentication; this monitor
does not start a separate login or pass tokens through IPC. The docs list the
rate limit endpoint as requiring authentication backed by Codex services and
note API-key-only and Bedrock auth do not satisfy it.

## Proof-of-concept status

Attempted an authenticated stdio session using `codex app-server --stdio`:

1. Sent the documented `initialize` request with monitor client metadata.
2. Waited for the matching response, then would send `initialized` and
   `account/rateLimits/read`.

The installed process exited before producing an initialize response. Its
stderr ended with `Error: Read-only file system (os error 30)` after a
warning that Codex could not create PATH aliases. The environment's write
permissions exclude the Codex user runtime/config directories, so the live
data response and its exact installed-server shape remain unverified here.
The example rate limit response in the documentation is therefore treated as
documentation, not as a captured account response. Implementation proceeded
at the user's request; live account values still need confirmation in a
normal writable desktop session.

## Cinnamon checks

- Installed Cinnamon version: 6.6.9.
- Built-in applets are present in `/usr/share/cinnamon/applets` and use the
  native JavaScript applet convention.
- `gnome-extensions` is not installed; Cinnamon's own installed applets are
  the relevant local examples. Applet installation and activation have not
  been exercised.
