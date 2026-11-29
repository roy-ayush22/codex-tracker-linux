# Codex Usage Monitor --- Codex CLI Build Prompt

You are building a lightweight, local-first **Codex Usage Monitor** for
**Linux Mint Cinnamon**. The goal is to show current Codex rate-limit
information in a Cinnamon panel applet, with a small popup for details.

Use **Go for the background service** because it is well suited to a
small, low-memory, long-running process. Use a **native Cinnamon applet
(JavaScript)** for the panel UI. Do not use Electron, a browser runtime,
or a React application.

Work incrementally. First inspect the environment and verify the
available Codex interfaces; do not assume undocumented response shapes
or invent API fields.

## 1. First: inspect and verify

Before implementing anything:

1.  Check the installed Codex CLI version and available commands.
2.  Check whether `codex app-server` is available and inspect its help
    output.
3.  Read the current official Codex App Server documentation:
    -   https://developers.openai.com/codex/app-server
4.  Verify the current JSON-RPC initialization handshake, transport,
    request envelope, response envelope, and notification format.
5.  Verify the exact current method and response schema for reading
    account rate limits. Check whether the documented method is
    `account/rateLimits/read` and inspect the actual response fields.
6.  Verify how the App Server obtains the existing Codex login. Prefer
    reusing the user's existing Codex CLI authentication; do not
    implement a separate OAuth flow.
7.  Inspect Cinnamon applet examples and the installed Cinnamon version
    to confirm the supported applet APIs.

If any interface differs from assumptions in this brief, follow the
installed CLI and current official documentation. Record the verified
details in `docs/protocol-notes.md` before writing the integration.

Do not scrape the ChatGPT website, inspect browser cookies, extract
OAuth tokens, or read private credential files directly.

## 2. Desired user experience

The applet should:

-   Add a small **Codex** indicator to the Cinnamon panel.
-   Show a compact popup when clicked.
-   Display each available rate-limit bucket separately, such as a short
    session window and a weekly window, if the API returns them.
-   Show **used percentage** and **remaining percentage** clearly.
-   Show the reset time or countdown only when a valid reset timestamp
    is supplied.
-   Show the last successful refresh time.
-   Provide a manual refresh action.
-   Refresh periodically using a configurable interval.
-   Show clear states for loading, unavailable data,
    expired/unauthenticated sessions, and connection errors.
-   Optionally send desktop notifications at configurable usage
    thresholds (for example 75%, 90%, and 95%). Notifications must be
    disabled by default or configurable.
-   Never present sample, cached, or estimated values as live account
    data.

Do not assume every account or plan returns the same buckets. Render the
buckets returned by the API and handle missing optional fields
gracefully.

## 3. Architecture

Use two small components:

### A. Go background service

Responsibilities:

-   Start the Codex App Server using the verified supported command and
    transport.
-   Perform the documented initialization handshake.
-   Send the documented rate-limit request.
-   Parse responses and notifications.
-   Normalize API data into a small stable internal model.
-   Cache the last successful response in memory.
-   Refresh on a configurable interval, and refresh on relevant server
    notifications if supported.
-   Expose read-only data to the applet over a **Unix domain socket**.
-   Shut down the child process and socket cleanly when stopped.
-   Log useful diagnostic messages without logging credentials or
    sensitive account data.

Use the Go standard library wherever practical. Avoid large
dependencies.

### B. Cinnamon applet

Responsibilities:

-   Display a small panel indicator.
-   Connect to the local Unix socket and request the latest normalized
    status.
-   Render a popup with usage bars, reset information, refresh status,
    and a refresh action.
-   Handle daemon-not-running and connection-error states gracefully.
-   Keep the UI lightweight and consistent with the user's Cinnamon
    theme.

Use Cinnamon's native applet APIs and conventions. Do not create a
separate web frontend.

### Communication and security

-   Prefer a Unix domain socket over an open TCP port.
-   Place the socket in an appropriate per-user runtime directory, such
    as `$XDG_RUNTIME_DIR`, and restrict permissions to the current user.
-   Validate every incoming request.
-   The applet must only be able to read status and request a refresh;
    it must not be able to execute arbitrary commands.
-   Do not expose a general-purpose proxy to the Codex App Server.
-   Do not store access tokens or credentials in the app's config,
    database, logs, or IPC messages.
-   If the documented App Server transport makes this architecture
    impractical, explain why and propose the smallest secure alternative
    before changing it.

## 4. Go service design

Suggested structure (adjust if the verified protocol suggests a better
design):

``` text
codex-usage-monitor/
├── cmd/
│   └── codex-monitor/
│       └── main.go
├── internal/
│   ├── appserver/
│   │   ├── process.go
│   │   ├── rpc.go
│   │   └── protocol.go
│   ├── usage/
│   │   ├── types.go
│   │   └── normalize.go
│   ├── ipc/
│   │   └── server.go
│   └── config/
│       └── config.go
├── cinnamon-applet/
│   ├── applet.js
│   ├── metadata.json
│   └── stylesheet.css
├── docs/
│   └── protocol-notes.md
├── go.mod
└── README.md
```

Create a normalized model along these lines, but adapt it to the real
response schema:

``` go
type UsageBucket struct {
    ID                 string     `json:"id"`
    Label              string     `json:"label"`
    UsedPercent        float64    `json:"usedPercent"`
    RemainingPercent   float64    `json:"remainingPercent"`
    WindowDurationMins *int       `json:"windowDurationMins,omitempty"`
    ResetsAt           *time.Time `json:"resetsAt,omitempty"`
}

type UsageStatus struct {
    Available  bool          `json:"available"`
    Buckets    []UsageBucket `json:"buckets"`
    UpdatedAt  *time.Time    `json:"updatedAt,omitempty"`
    Error      string        `json:"error,omitempty"`
}
```

Important normalization rules:

-   If the API reports `usedPercent`, calculate `remainingPercent` as
    `100 - usedPercent`, clamped to the range 0--100.
-   Do not confuse used percentage with remaining percentage.
-   Do not infer a bucket's meaning from its array position.
-   Use documented labels or verified window durations to identify
    buckets.
-   Preserve unknown buckets rather than silently dropping them.
-   Treat reset timestamps as optional.
-   Distinguish a live response from stale cached data.
-   Do not invent token counts or calculate remaining tokens unless the
    API explicitly provides enough information.

## 5. IPC contract

Implement a small, documented Unix-socket protocol. Keep it
intentionally narrow.

For example, the applet may send:

``` json
{"action":"get_status"}
```

And receive the normalized `UsageStatus` JSON.

A manual refresh request may be:

``` json
{"action":"refresh"}
```

Define framing clearly (for example, one JSON request per connection and
one JSON response). Set reasonable read/write deadlines, limit request
sizes, and reject unknown actions.

Do not expose arbitrary App Server methods through this socket.

## 6. Configuration

Support a small user-level configuration file under the standard Linux
config directory, such as:

`~/.config/codex-usage-monitor/config.json`

Possible settings:

-   Refresh interval (with a sensible default, such as 60 seconds).
-   Notification thresholds.
-   Enable/disable desktop notifications.
-   Optional compact/expanded popup preference.

Validate settings and fall back to safe defaults. Do not add
configuration options that are not needed for the MVP.

## 7. Notifications

Use the desktop's native notification mechanism where practical.

-   Notify only when a bucket crosses a configured threshold, not on
    every refresh.
-   Avoid repeated notifications while usage remains above the
    threshold.
-   Reset threshold state when the usage percentage falls below the
    threshold or the relevant usage window changes.
-   Keep notifications opt-in or disabled by default.
-   Do not claim that a limit is exhausted unless the API confirms it.

## 8. Reliability and resource use

-   Keep memory usage low and avoid unnecessary background polling.
-   Reuse the App Server process if the documented protocol supports a
    stable long-running session.
-   Implement graceful shutdown and child-process cleanup.
-   Handle Codex CLI missing, not logged in, App Server exit, malformed
    JSON, unknown fields, socket errors, and temporary failures.
-   Use bounded buffers and avoid unbounded log output.
-   Never spin in a tight retry loop; use bounded backoff.
-   Ensure the applet remains responsive if the daemon is unavailable.
-   Do not require root privileges.

## 9. Testing

Add tests for:

-   Parsing representative, verified App Server responses.
-   Missing optional fields and unknown fields.
-   Percentage normalization and clamping.
-   Reset timestamp handling.
-   IPC request validation and response framing.
-   Threshold-crossing notification logic.
-   App Server process failure and restart behavior where practical.

Use fixture JSON based on the real documented schema or captured
sanitized responses. Clearly label synthetic fixtures as synthetic.

Run:

``` bash
go test ./...
go vet ./...
```

Also validate the applet syntax and test installation/removal on the
detected Cinnamon version if the environment allows it.

## 10. Installation and packaging

Provide:

-   A simple build command.
-   A user-level install script for the Go binary and Cinnamon applet.
-   A user-level systemd service if systemd user services are available;
    otherwise document a suitable Cinnamon autostart fallback.
-   An uninstall script.
-   Clear instructions to enable the applet in Cinnamon.
-   No root requirement unless a platform-specific step genuinely
    requires it.

Do not overwrite existing user configuration during upgrades.

## 11. Development workflow

Build in this order:

1.  Environment inspection and protocol verification.
2.  A minimal Go proof of concept that starts the App Server,
    initializes it, requests rate limits, and prints the verified
    response.
3.  The Go normalization layer and unit tests.
4.  The Unix-socket IPC service.
5.  The Cinnamon applet with basic live values.
6.  Refresh, error states, and notifications.
7.  Installation, documentation, and cleanup.

After each stage:

-   Run relevant tests.
-   Explain what changed.
-   Show the commands used to verify it.
-   Mention any limitations or assumptions.

Do not generate the entire application in one unverified pass. Do not
add unrelated features.

## 12. MVP acceptance criteria

The MVP is complete when:

-   The Go service can use the existing Codex CLI installation and
    authentication.
-   It successfully retrieves real rate-limit data through the verified
    App Server interface.
-   It exposes normalized status over a permission-restricted Unix
    socket.
-   The Cinnamon applet displays the actual returned usage buckets and
    remaining percentages.
-   It clearly indicates stale data, errors, and unavailable status.
-   Manual and periodic refresh work.
-   It does not expose credentials or require root privileges.
-   Tests pass and installation/uninstallation instructions are
    documented.

Start by inspecting the machine and verifying the current Codex App
Server protocol. **Do not start implementing the applet until the data
retrieval proof of concept works.**
