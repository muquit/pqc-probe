# Server mode

Use `-server` to run @ME@ as a web service. It serves a JSON API and a
single embedded HTML page with no external assets. On the page, enter a
domain or paste several domains separated by spaces or commas.

```
pqc-probe -server
```

Then open http://127.0.0.1:8080/ in a browser.

## Flags

| Flag            | Default       | Meaning |
|-----------------|---------------|---------|
| `-bind`         | `127.0.0.1`   | address to listen on |
| `-port`         | `8080`        | port to listen on |
| `-cache-ttl`    | `30m`         | how long a result is reused for the same domain |
| `-ip-rate`      | `10`          | checks per minute per client IP, 0 disables |
| `-trust-proxy`  | off           | take the client IP from `X-Forwarded-For` |
| `-max-probes`   | `20`          | most probes running at the same time |
| `-cert-file`    | none          | TLS certificate (PEM), serves HTTPS together with `-key-file` |
| `-key-file`     | none          | TLS private key (PEM) |
| `-allow-ports`  | `443,8443`    | target ports that may be probed. `*` allows all, see below |
| `-allow-private`| off           | allow private, loopback and link-local targets (LAN use only) |
| `-timeout`      | `10s`         | dial plus handshake limit, per handshake |
| `-all`          | off           | also report every group, not just the verdict |

**Note:** Start `-server` without targets or `-f`. The options `-json`,
`-sni` and `-no-emoji` are for command line checks only.

@[:markdown](cert.md)

## Rate limits

* Per domain: a repeat check of the same domain inside `-cache-ttl`
  returns the stored result with the original `checked_at` and
  `"cached": true`. Several people checking the same domain at
  once share one probe. Failed checks are cached for at most one minute.
* Per client: `-ip-rate` limits how often one client can call the API.
  Over the limit, the API answers 429 with a `Retry-After` header. IPv6
  clients are grouped by /64.
* Global: `-max-probes` caps probes in flight. When all slots are busy, the
  API answers 503. Answers from the cache never need a slot.

## Behind a reverse proxy

When @ME@ runs behind nginx, Caddy or HAProxy, use `-trust-proxy` to rate
limit each visitor by IP. By default, all requests from the proxy share
one limit.

With `-trust-proxy`, @ME@ uses the last address in `X-Forwarded-For`.
Enable this option only if the proxy adds the client address and all
traffic to the server port goes through the proxy.

## SSRF protection

SSRF (server-side request forgery) is when someone tricks a server into
making requests for them, to places they could not reach themselves, such as
internal services or cloud metadata endpoints. A tool that connects to any
host it is given is an obvious candidate, so server mode checks the target
before connecting to keep requests away from internal services.

* It resolves the name itself, and rejects the target if any address is
  loopback, private (RFC1918 and ULA), link-local, CGNAT, multicast,
  unspecified, a cloud metadata address, or another reserved range.
* It connects directly to the checked IP address to prevent DNS rebinding.
  It still sends the hostname as SNI.
* Only ports in `-allow-ports` are allowed.

A blocked target comes back as an error result that says the target
resolves to a private, loopback, link-local or otherwise reserved address. The
resolved address is not shown. The command line tool does not apply this guard.

To check internal hosts through the web interface, start a LAN-only instance
with `-allow-private`. It lets loopback, private, ULA, link-local and CGNAT
addresses through. Cloud metadata, multicast and unspecified addresses stay
blocked, and `-allow-ports` still applies. The server logs a warning at
startup. Do not use it on an instance that is exposed publicly, because anyone
who can reach the page could then probe the internal network.

## Allowing every port

`-allow-ports '*'` lets the server probe any port. It is accepted only
together with `-allow-private`, and the server refuses to start without it.

**Danger:** with a port list, the server cannot be used to find out what is
listening on a host. With `*`, anyone who can reach the page can learn which
ports are open on any host the server can reach, because a refused
connection, a timeout and a TLS answer look different in the result. On a
public instance that means scanning other people's hosts from the server's address.
With `-allow-private` it means scanning the internal network. Use `*` only
on a LAN instance that is not exposed to untrusted users, preferably behind
authentication at a proxy. For a handful of known ports, list them instead,
for example `-allow-ports 443,8443,6790`.

## Running under systemd

Use the hardened unit file in `deploy/pqc-probe.service`. Please look at
the header of the file for the install steps.

```
sudo install -m 0755 pqc-probe /usr/local/bin/pqc-probe
sudo install -m 0644 deploy/pqc-probe.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now pqc-probe
```

To serve HTTPS from the service, add `-cert-file` and `-key-file`. The unit
runs as a throwaway user, so use `LoadCredential=` to hand it the files. The
header of the unit file has a ready example.

The server shuts down cleanly on SIGINT and SIGTERM and lets running checks
finish first.
