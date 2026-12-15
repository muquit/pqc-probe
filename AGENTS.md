# pqc-probe

A single go binary that checks whether a TLS endpoint negotiates post-quantum
(hybrid ML-KEM) key exchange. It runs as a CLI by default and as a small web
service with `-server`. Both modes use the same probe package, so a given
target produces identical results either way.

Module path: `github.com/muquit/pqc-probe`

Look at pqc.png, an existing checker

## Requirements

- go 1.26 or newer. Needed for `tls.SecP256r1MLKEM768` and
  `tls.SecP384r1MLKEM1024`. `tls.X25519MLKEM768` (1.24) and
  `ConnectionState.CurveID` (1.25) are older.
- v1 uses the standard library only. Do not add dependencies without asking.

## How detection works

- A successful handshake reports the negotiated group in
  `tls.ConnectionState.CurveID`, along with the TLS version and cipher suite.
  Measure the handshake time around `HandshakeContext`.
- Default go clients offer both X25519MLKEM768 and X25519 key shares, and
  the server picks one. If the server picks X25519, that does NOT prove the
  server lacks PQ support. Never treat it as proof.
- **Verdict probe:** set `Config.CurvePreferences` to the PQ groups only.
  A completed handshake means PQ is supported. A handshake alert
  (handshake_failure / insufficient_security) means it isn't. Report network
  errors, DNS failures, and timeouts as errors, not as "no PQ".
- **Default probe:** one handshake with default curve preferences. It shows
  what a modern client actually gets.
- **`-all` mode:** one handshake per group (X25519MLKEM768,
  SecP256r1MLKEM768, SecP384r1MLKEM1024, X25519, P-256, P-384, P-521). Report
  every group the server accepts.
- PQ groups are TLS 1.3 only. Set `MinVersion` to TLS 1.3 for PQ probes. If a
  server only does TLS 1.2, report that clearly instead of a bare "no PQ".
- A HelloRetryRequest is normal. crypto/tls handles it.
- Certificates: verify normally, but a verification failure must not hide the
  PQ result. Probe with verification off, verify the chain separately, and
  report both outcomes.
- Out of scope for v1: the legacy X25519Kyber768Draft00 codepoint (0x6399),
  which needs utls. Leave a clean seam in `probe/` so it can be added later.

## CLI

```
pqc-probe [flags] target [target ...]
pqc-probe -f targets.txt [flags]
pqc-probe -server [-bind 127.0.0.1] [-port 8080] [flags]
```

- Targets can be `host`, `host:port`, or a URL (`https://host/path`).
  Normalize all three the same way: strip the scheme and path, and default
  the port to 443. Accept IPv6 literals (`[::1]:443`).
- `-f file`: one target per line. Ignore blank lines and `#` comments.
- `-json`: output JSON (the same schema the web API returns).
- `-all`: per-group enumeration.
- `-timeout`: dial plus handshake limit (default 10s).
- `-sni`: override the server name sent in the handshake.
- `-version`: print version and exit.
- `-port` and `-bind` are for server mode only. A target's port always comes
  from the target string.

Default text output is a short block per target: domain, key exchange, TLS
version, cipher suite, time taken, and a verdict line.

Exit codes:
- 0: every target negotiated PQ
- 1: at least one target did not negotiate PQ
- 2: at least one target errored (DNS, connect, timeout, protocol)

Probe batch targets concurrently with a bounded worker pool. Print results in
input order.

## Server mode

- `GET /`: a single HTML page embedded with `embed`, with no external assets.
  It is a domain input and a result card.
- `GET /api/check?domain=...`: JSON result. Uses the same normalization and
  the same `probe.Result` as the CLI.
- `GET /healthz`: plain 200.
- Per-domain rate limiting is implemented as a result cache. A repeat check
  within the window (`-cache-ttl`, default 30m) returns the cached result with
  `checked_at` and `cached: true`, not an error.
- Per-client-IP rate limit (`-ip-rate`). Honor `X-Forwarded-For` only with
  `-trust-proxy`.
- Global cap on concurrent probes (`-max-probes`).
- SSRF guard (server mode only): resolve the name yourself. Reject loopback,
  private (RFC1918 and ULA), link-local, CGNAT, multicast, unspecified, and
  cloud metadata addresses. Then dial the exact IP that passed the check, so a
  DNS rebind can't swap in an internal address. Still send the hostname as SNI.
  Only ports 443 and 8443 are allowed unless `-allow-ports` says otherwise.
- SSRF (server-side request forgery) is when someone makes the server send
  requests on their behalf to places they cannot reach themselves, such as
  internal services or cloud metadata endpoints. A probe service is a natural
  target because it connects to any host it is given. The guard above exists
  to prevent that.
- `-allow-private` (server mode only, off by default) relaxes the guard for a
  LAN-only instance. It lets loopback, private, ULA, link-local and CGNAT
  addresses through. Cloud metadata, multicast and unspecified addresses stay
  blocked, and the pinned-IP dial and `-allow-ports` still apply. Log a
  warning at startup when it is set. Never recommend it for a public instance.
- The blocked-target error explains the reason and names `-allow-private`, but
  must not include the resolved address, which would leak internal DNS.
- The CLI does NOT apply the SSRF guard, so internal hosts can be tested.
- Set server timeouts (read header, read, write, idle). Shut down cleanly on
  SIGINT and SIGTERM.

## Layout

```
main.go          flag parsing, mode selection, exit codes
probe/           target normalization, handshakes, Result type, group names
web/             handlers, cache, rate limiting, SSRF dialer, embedded page
web/static/      index.html (embedded)
docs/            notes, screenshots
```

`probe` must not import `web`. Keep `probe.Result` JSON tags stable, since
it is the public API schema.

## Conventions

- Keep it simple and readable. Use small functions and plain error wrapping
  with `fmt.Errorf("...: %w", err)`. Do not use panics for control flow.
- Pass `context.Context` through every network call.
- Use `log/slog` for server logs. The CLI writes results to stdout and
  diagnostics to stderr.
- Run `gofmt` and `go vet` before calling anything done.
- Tests: table tests for target normalization and the SSRF IP filter. Handshake
  tests run against local `httptest.NewTLSServer` instances with restricted
  `CurvePreferences`. No tests that hit the network.
- README: the H1 heading is the project name (`# pqc-probe`), not
  "Introduction". In prose, write "go" in lowercase when referring to the
  language, and avoid em dashes.
- Releases are built with go-xbuild-go (cross-platform binaries plus Homebrew
  formula). Version is injected with `-ldflags "-X main.version=..."`.
- Do not commit or push unless asked.
