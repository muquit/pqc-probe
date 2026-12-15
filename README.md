# Table Of Contents
- [Introduction](#introduction)
- [Background](#background)
- [Version v1.0.2 (Dec-14-2026)](#version-v102-dec-14-2026)
- [Features](#features)
- [Usage](#usage)
- [Example](#example)
  - [CLI](#cli)
  - [Screenshots (Web server)](#screenshots-web-server)
- [Downloading and Installing](#downloading-and-installing)
  - [Download pre-built binaries](#download-pre-built-binaries)
  - [Installing using Homebrew on Mac/Linux](#installing-using-homebrew-on-maclinux)
    - [Install](#install)
    - [Upgrade](#upgrade)
    - [Uninstall](#uninstall)
    - [Remove the tap](#remove-the-tap)
  - [Build from source](#build-from-source)
- [Server mode](#server-mode)
  - [Flags](#flags)
  - [HTTPS](#https)
    - [How to generate a self-signed certificate](#how-to-generate-a-self-signed-certificate)
      - [Options used](#options-used)
      - [Dump the certificate](#dump-the-certificate)
  - [Rate limits](#rate-limits)
  - [Behind a reverse proxy](#behind-a-reverse-proxy)
  - [SSRF protection](#ssrf-protection)
  - [Allowing every port](#allowing-every-port)
  - [Running under systemd](#running-under-systemd)
- [API](#api)
  - [Fields](#fields)
  - [Status codes](#status-codes)
  - [Other routes](#other-routes)
- [Details](#details)
  - [Why a single handshake is not enough](#why-a-single-handshake-is-not-enough)
  - [The probes](#the-probes)
  - [Certificate chain and the ECDSA P-256 check](#certificate-chain-and-the-ecdsa-p-256-check)
  - [Errors are not "no PQ"](#errors-are-not-no-pq)
  - [TLS 1.2 servers](#tls-12-servers)
  - [Certificates](#certificates)
  - [HelloRetryRequest](#helloretryrequest)
  - [Not covered](#not-covered)
- [FAQ](#faq)
- [License (MIT)](#license-mit)
- [Credits](#credits)

# Introduction

`pqc-probe` is a tool to check if a web server (any TLS server) is protected against
"harvest now, decrypt later" attacks. An attacker can record encrypted traffic
today, store it, and then decrypt it years later when a quantum computer is
available. The key exchange that protects most HTTPS traffic today could be
broken that way. The defense is a post-quantum (PQ) hybrid key exchange, which
adds a quantum-resistant algorithm, [ML-KEM](https://csrc.nist.gov/pubs/fips/203/final), to classic X25519. The
best known group is `X25519MLKEM768`. If a server negotiates it, the
key exchange of traffic recorded now is, in theory, protected against a quantum
computer.

`pqc-probe` checks if a server supports it. It can be run as a command line tool,
or as a web service with `-server`. It is a cross-platform binary written in
[go](https://go.dev/) with only the standard library, and can be cross-compiled for any platform
[go](https://go.dev/) supports (47+ platforms). Pre-built binaries are provided for the most
common platforms for convenience.

Both modes use the same probe code. `pqc-probe` checks for PQ support by offering
only PQ groups in a separate handshake. It reports the certificate check
separately, so the PQ result is still reported if the certificate fails
verification.

# Background

I saw a post [Got PQC?](https://news.ycombinator.com/item?id=50759568) on [Hacker News](https://news.ycombinator.com/) and wanted to understand how it
works. I was mostly interested in probing the hosts on my local network, hence
the project was born. Hope you will find it useful as well. Bug reports, suggestions are always welcome.



# Version v1.0.2 (Dec-14-2026)

The current stable version of `pqc-probe` is v1.0.2, released on Dec-14-2026.

Please look at [ChangeLog.md](ChangeLog.md) for what has changed in the current version.


# Features

* Simple cross-platform single binary written in [go](https://go.dev/), only uses go standard libs
* Command line tool and web service (`-server`)
* Verdict probe that offers only post-quantum key exchange groups
* Also does a normal handshake, to show the key exchange, TLS version and cipher suite a browser would get
* Test every group with `-all`
* Connection problems (DNS failure, timeout, refused) are reported as errors, never as "no post-quantum"
* Certificate verified separately, chain shown with key types
* Warns if a CA certificate in the chain uses an ECDSA P-256 key, which Chrome plans to stop trusting on March 15, 2027 ([details](#certificate-chain-and-the-ecdsa-p-256-check))
* Supports multiple targets, as `host`, `host:port` or URL. Supports IPv6 as well
* Supports international domain names, converted with [Punycode](https://en.wikipedia.org/wiki/Punycode) for DNS, SNI and certificate checks
* JSON output with `-json`, same as the web API. Exit codes (0, 1, 2) tell scripts if all targets negotiated PQ, some did not, or some had errors
* Web server mode has built-in protections: a result cache per domain, rate limits per client and for concurrent probes, and a guard against [SSRF](https://owasp.org/www-community/attacks/Server_Side_Request_Forgery) (see [details](#ssrf-protection))
* The web server can serve HTTPS itself with `-cert-file` and `-key-file`, or run as plain HTTP behind a TLS proxy (see [details](#https))
* The CLI can probe local hosts directly. The web server can too, with `-allow-private` (for LAN-only instances, see [details](#ssrf-protection))
* Can run as a [systemd](https://systemd.io/) service on Linux, a hardened unit file is provided (see [details](#running-under-systemd))
etc.


# Usage

<!-- BEGIN GENERATED USAGE: DO NOT EDIT BY HAND, run scripts/gen_usage.sh -->
```
 Version: @($) pqc-probe v1.0.2
 https://github.com/muquit/pqc-probe
 Compiled with go version: go1.27.5

 pqc-probe [options] target [target ...]
 pqc-probe -f file [options]
 pqc-probe -server [options]
  A target is a host, host:port or URL. Separate targets with spaces or commas.
  Where the options are:
  -f file                - read targets from file, one or more per line.
                           Blank lines and lines starting with # are ignored
  -all                   - probe every group individually. Also used by -server
  -json                  - output JSON, the same schema the web API returns
  -timeout duration      - dial plus handshake limit, per handshake. Also used by
                           -server. Default is 10s
  -sni name              - server name to send in the handshake.
                           Default is the target host
  -no-emoji              - do not print the check and cross marks
  -ex                    - show examples
  -help, -h              - show this help
  -version, -v           - show version and exit
  -server                - run as a web service. Takes no targets or -f
   -bind address         - address to listen on. Default is 127.0.0.1
   -port port            - port to listen on. Default is 8080
   -cache-ttl duration   - how long a result is reused for the same domain.
                           Default is 30m
   -ip-rate n            - checks per minute per client IP, 0 disables.
                           Default is 10
   -trust-proxy          - take the client IP from X-Forwarded-For. Use only
                           behind a trusted proxy
   -max-probes n         - most probes running at once. Default is 20
   -cert-file file       - TLS certificate (PEM) to serve HTTPS. Needs -key-file.
                           Without both, the server uses plain HTTP
   -key-file file        - TLS private key (PEM) for -cert-file
   -allow-ports list     - comma separated target ports that may be probed.
                           Default is 443,8443. '*' allows every port,
                           needs -allow-private. It lets anyone who can reach the
                           page scan ports, so use it only on a private LAN
   -allow-private        - let the server probe private, loopback and link-local
                           addresses. Cloud metadata stays blocked. Use only on a
                           LAN instance that is not exposed publicly

Exit codes:
   0  every target negotiated PQ
   1  at least one target did not negotiate PQ
   2  at least one target errored (DNS, connect, timeout, protocol)
```
<!-- END GENERATED USAGE -->


# Example

## CLI

Run `pqc-probe -ex` to print these examples.

<!-- BEGIN GENERATED USAGE: DO NOT EDIT BY HAND, run scripts/gen_usage.sh -->
```

Examples

Each example is a single command. Flags must come before the targets. In
Unix, use single quotes around anything the shell would expand.

Check one host

$ pqc-probe cloudflare.com
Domain:        cloudflare.com
Key exchange:  X25519MLKEM768
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          10 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         cloudflare.com (ECDSA P-256) → WE1 (ECDSA P-256) → GTS Root R4 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "WE1" in this chain has an ECDSA P-256 key ❌
Verdict:       post-quantum key exchange is supported ✅

Check several targets

Targets can be hosts, host:port or URLs, separated by spaces or commas. The
scheme and path are ignored and the port defaults to 443. Results are printed
in the order given.

$ pqc-probe cloudflare.com, github.com https://example.org:8443/path
Domain:        cloudflare.com
Key exchange:  X25519MLKEM768
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          10 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         cloudflare.com (ECDSA P-256) → WE1 (ECDSA P-256) → GTS Root R4 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "WE1" in this chain has an ECDSA P-256 key ❌
Verdict:       post-quantum key exchange is supported ✅

Domain:        github.com
Key exchange:  X25519
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          33 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         github.com (ECDSA P-256) → Sectigo Public Server Authentication CA DV E36 (ECDSA P-256) → Sectigo Public Server Authentication Root E46 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "Sectigo Public Server Authentication CA DV E36" in this chain has an ECDSA P-256 key ❌
Verdict:       no post-quantum key exchange ❌

Domain:        example.org
Key exchange:  X25519MLKEM768
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          15 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         example.org (ECDSA P-256) → Cloudflare TLS Issuing ECC CA 3 (ECDSA P-256) → SSL.com TLS Transit ECC CA R2 (ECDSA P-384) → SSL.com TLS ECC Root CA 2022 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "Cloudflare TLS Issuing ECC CA 3" in this chain has an ECDSA P-256 key ❌
Verdict:       post-quantum key exchange is supported ✅

Show every group the server accepts

The verdict comes from a handshake that offers only PQ groups. With -all, each
group is also tried on its own handshake.

$ pqc-probe -all google.com
Domain:        google.com
Key exchange:  X25519MLKEM768
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          21 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         *.google.com (ECDSA P-256) → WE2 (ECDSA P-256) → GTS Root R4 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "WE2" in this chain has an ECDSA P-256 key ❌
  X25519MLKEM768       yes
  SecP256r1MLKEM768    no
  SecP384r1MLKEM1024   no
  X25519               yes
  P-256                yes
  P-384                no
  P-521                no
Verdict:       post-quantum key exchange is supported ✅

Leave out the check and cross marks

$ pqc-probe -no-emoji github.com
Domain:        github.com
Key exchange:  X25519
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          28 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         github.com (ECDSA P-256) → Sectigo Public Server Authentication CA DV E36 (ECDSA P-256) → Sectigo Public Server Authentication Root E46 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "Sectigo Public Server Authentication CA DV E36" in this chain has an ECDSA P-256 key
Verdict:       no post-quantum key exchange

Print JSON

One target prints an object, several targets print an array. The server API
returns the same schema.

$ pqc-probe -json cloudflare.com
{
  "domain": "cloudflare.com",
  "port": "443",
  "verdict": "pq",
  "pq": true,
  "key_exchange": "X25519MLKEM768",
  "tls_version": "TLS 1.3",
  "cipher_suite": "TLS_AES_128_GCM_SHA256",
  "took_ms": 12,
  "cert_valid": true,
  "server_key": "ECDSA P-256",
  "chain": [
    {
      "subject": "cloudflare.com",
      "key": "ECDSA P-256",
      "sent": true
    },
    {
      "subject": "WE1",
      "key": "ECDSA P-256",
      "sent": true
    },
    {
      "subject": "GTS Root R4",
      "key": "ECDSA P-384",
      "sent": false,
      "root": true
    }
  ],
  "ecdsa_p256_cas": [
    "WE1"
  ],
  "checked_at": "2026-12-15T00:56:26.417419Z",
  "cached": false
}

List the verdict of many hosts with jq

$ pqc-probe -json cloudflare.com github.com | jq -r '.[] | "\(.domain) \(.verdict)"'
cloudflare.com pq
github.com no_pq

Read targets from a file

One or more targets per line. Blank lines and lines starting with # are
ignored.

$ cat targets.txt
# my sites
example.com
example.org:8443, example.net

$ pqc-probe -f targets.txt
Domain:        example.com
Key exchange:  X25519MLKEM768
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          25 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         example.com (ECDSA P-256) → Cloudflare TLS Issuing ECC CA 3 (ECDSA P-256) → SSL.com TLS Transit ECC CA R2 (ECDSA P-384) → SSL.com TLS ECC Root CA 2022 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "Cloudflare TLS Issuing ECC CA 3" in this chain has an ECDSA P-256 key ❌
Verdict:       post-quantum key exchange is supported ✅

Domain:        example.org
Key exchange:  X25519MLKEM768
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          25 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         example.org (ECDSA P-256) → Cloudflare TLS Issuing ECC CA 3 (ECDSA P-256) → SSL.com TLS Transit ECC CA R2 (ECDSA P-384) → SSL.com TLS ECC Root CA 2022 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "Cloudflare TLS Issuing ECC CA 3" in this chain has an ECDSA P-256 key ❌
Verdict:       post-quantum key exchange is supported ✅

Domain:        example.net
Key exchange:  X25519MLKEM768
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          18 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         example.net (ECDSA P-256) → Cloudflare TLS Issuing ECC CA 3 (ECDSA P-256) → SSL.com TLS Transit ECC CA R2 (ECDSA P-384) → SSL.com TLS ECC Root CA 2022 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "Cloudflare TLS Issuing ECC CA 3" in this chain has an ECDSA P-256 key ❌
Verdict:       post-quantum key exchange is supported ✅

Use it in a script

The exit code is 0 if every target negotiated PQ, 1 if at least one did not,
and 2 if at least one could not be checked.

$ pqc-probe -no-emoji github.com || echo "github.com has no PQ, or failed"
Domain:        github.com
Key exchange:  X25519
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          23 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         github.com (ECDSA P-256) → Sectigo Public Server Authentication CA DV E36 (ECDSA P-256) → Sectigo Public Server Authentication Root E46 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "Sectigo Public Server Authentication CA DV E36" in this chain has an ECDSA P-256 key
Verdict:       no post-quantum key exchange
github.com has no PQ, or failed

Test an internal host

The command line tool does not apply the SSRF guard of the server mode, so it
can reach private addresses. Use -sni when connecting by address but the
server expects a name.

$ pqc-probe -sni www.example.com 10.0.0.5

Give up sooner on slow hosts

The limit applies to the dial plus handshake, for each handshake.

$ pqc-probe -timeout 3s example.com
Domain:        example.com
Key exchange:  X25519MLKEM768
TLS version:   TLS 1.3
Cipher suite:  TLS_AES_128_GCM_SHA256
Took:          25 ms
Certificate:   valid
Server key:    ECDSA P-256
Chain:         example.com (ECDSA P-256) → Cloudflare TLS Issuing ECC CA 3 (ECDSA P-256) → SSL.com TLS Transit ECC CA R2 (ECDSA P-384) → SSL.com TLS ECC Root CA 2022 (ECDSA P-384) (root, not sent)
ECDSA P-256:   FAIL, "Cloudflare TLS Issuing ECC CA 3" in this chain has an ECDSA P-256 key ❌
Verdict:       post-quantum key exchange is supported ✅

Run as a web service

Then open http://127.0.0.1:8080/ in a browser.

$ pqc-probe -server
time=2026-12-14T19:56:21.870-05:00 level=WARN msg="serving plain HTTP, use -cert-file and -key-file for HTTPS, or run behind a TLS proxy"
time=2026-12-14T19:56:21.871-05:00 level=INFO msg=listening addr=127.0.0.1:8080 https=false cache_ttl=30m0s ip_rate=10 max_probes=20 trust_proxy=false

Run behind a reverse proxy

Use -trust-proxy only if the proxy sets X-Forwarded-For itself and nobody can
reach the port directly.

$ pqc-probe -server -port 8080 -trust-proxy -ip-rate 20
time=2026-12-14T19:56:23.195-05:00 level=WARN msg="serving plain HTTP, use -cert-file and -key-file for HTTPS, or run behind a TLS proxy"
time=2026-12-14T19:56:23.195-05:00 level=INFO msg=listening addr=127.0.0.1:8080 https=false cache_ttl=30m0s ip_rate=20 max_probes=20 trust_proxy=true

Call the API

$ curl 'http://127.0.0.1:8080/api/check?domain=cloudflare.com'
{"domain":"cloudflare.com","port":"443","verdict":"pq","pq":true,"key_exchange":"X25519MLKEM768","tls_version":"TLS 1.3","cipher_suite":"TLS_AES_128_GCM_SHA256","took_ms":14,"cert_valid":true,"server_key":"ECDSA P-256","chain":[{"subject":"cloudflare.com","key":"ECDSA P-256","sent":true},{"subject":"WE1","key":"ECDSA P-256","sent":true},{"subject":"GTS Root R4","key":"ECDSA P-384","sent":false,"root":true}],"ecdsa_p256_cas":["WE1"],"checked_at":"2026-12-15T00:56:25.540633Z","cached":false}
```
<!-- END GENERATED USAGE -->

## Screenshots (Web server)

The web page, started with `-server`, shows the same results. Several domains can be
entered at once.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/web-multi-dark.png">
  <img src="docs/web-multi-light.png" alt="The pqc-probe web page showing results for google.com, which supports post-quantum key exchange, and amazon.com, which does not" width="640">
</picture>

The Explanation section at the bottom of the page covers the result in plain
language.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/web-multi-expanded-dark.png">
  <img src="docs/web-multi-expanded-light.png" alt="The pqc-probe web page with the Explanation section open, explaining key exchange, why it matters now, and how to read the result" width="640">
</picture>

The screenshots were created with [readme-shots](https://github.com/muquit/readme-shots) (not published yet).

Please look at [Usage](#usage) for the flags and [ChangeLog.md](ChangeLog.md) for what
has changed in the current version.


# Downloading and Installing

## Download pre-built binaries

Please download the binaries from the [releases](https://github.com/muquit/pqc-probe/releases) page.

To compile it from source, see [Build from source](#build-from-source).

## Installing using Homebrew on Mac/Linux

You will need to install [Homebrew](https://brew.sh/) first.

### Install

```
brew tap muquit/pqc-probe https://github.com/muquit/pqc-probe.git
brew install muquit/pqc-probe/pqc-probe
```

### Upgrade
```
brew upgrade pqc-probe
```

### Uninstall
```
brew uninstall pqc-probe
```

### Remove the tap
```
brew untap muquit/pqc-probe
```

<hr width="200" align="left">

<sub>Brew install instructions and formula automatically generated by [go-xbuild-go](https://github.com/muquit/go-xbuild-go) v1.0.13 on Dec-14-2026</sub>

<sub>[go-xbuild-go](https://github.com/muquit/go-xbuild-go) writes the formula into the project's own `Formula/project.rb` rather than a central Homebrew tap repo. This keeps the formula version-controlled and committed alongside the code.</sub>

<hr width="200" align="left">


## Build from source

[go](https://go.dev/) 1.27 or newer is needed to build from source. The probe uses
`tls.SecP256r1MLKEM768` and `tls.SecP384r1MLKEM1024` from the standard
library. There are no other dependencies.

```bash
git clone https://github.com/muquit/pqc-probe.git
cd pqc-probe
make build_native
./pqc-probe -version
```

`make build_native` sets the version from the `VERSION` file. Compiling with
`go build` shows the version as `dev`.

Cross-platform binaries and the Homebrew formula are built with
[go-xbuild-go](https://github.com/muquit/go-xbuild-go). Run `make build` to build all platforms listed in
`platforms.txt`.


# Server mode

Use `-server` to run `pqc-probe` as a web service. It serves a JSON API and a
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

## HTTPS

By default `pqc-probe` serves plain HTTP. To serve HTTPS directly, give the server
a certificate and a private key in PEM format:

```bash
pqc-probe -server -cert-file cert.pem -key-file key.pem
```

Both flags are needed together. The files are read at startup, so please
restart the server after renewing a certificate. The flags are not needed when
`pqc-probe` runs behind a reverse proxy that terminates TLS.

### How to generate a self-signed certificate

For personal use or testing, a self-signed certificate can be created with the
[OpenSSL](https://www.openssl.org/) command line tool. It is installed on macOS and most Linux
distributions, and is available in Windows Subsystem for Linux (WSL). A real
certificate (from Let's Encrypt, for example) can be used instead.

The following command generates a private key and a certificate valid for 10
years:

```bash
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 3650 -nodes
```

It asks a few questions, such as the country, state and organization name. For
a local certificate it is fine to press Enter and accept the defaults.

Two files are created in the current directory:

* `key.pem` is the private key. Please keep it private.
* `cert.pem` is the certificate. It is public and can be shared.

#### Options used

| Option             | Meaning |
|--------------------|---------|
| `req`              | create a certificate or a certificate signing request (CSR) |
| `-x509`            | create a self-signed certificate instead of a CSR |
| `-newkey rsa:4096` | generate a new 4096-bit RSA private key |
| `-keyout key.pem`  | file name for the new private key |
| `-out cert.pem`    | file name for the new certificate |
| `-days 3650`       | validity period, 10 years |
| `-nodes`           | do not encrypt the private key with a passphrase. A server that starts on its own has nobody to type the passphrase |

#### Dump the certificate

To see what is in the certificate:

```bash
openssl x509 -text -noout -in cert.pem
```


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

When `pqc-probe` runs behind nginx, Caddy or HAProxy, use `-trust-proxy` to rate
limit each visitor by IP. By default, all requests from the proxy share
one limit.

With `-trust-proxy`, `pqc-probe` uses the last address in `X-Forwarded-For`.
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


# API

Use `GET /api/check?domain=...` to check one domain in server mode. Pass a
hostname, `host:port` or a URL, the same as on the command line. For example,
`example.com`, `example.com:443` and `https://example.com/path` all check
`example.com:443`.

```
$ curl -s 'http://127.0.0.1:8080/api/check?domain=cloudflare.com' | jq .
{
  "domain": "cloudflare.com",
  "port": "443",
  "verdict": "pq",
  "pq": true,
  "key_exchange": "X25519MLKEM768",
  "tls_version": "TLS 1.3",
  "cipher_suite": "TLS_AES_128_GCM_SHA256",
  "took_ms": 14,
  "cert_valid": true,
  "server_key": "ECDSA P-256",
  "chain": [
    {
      "subject": "cloudflare.com",
      "key": "ECDSA P-256",
      "sent": true
    },
    {
      "subject": "WE1",
      "key": "ECDSA P-256",
      "sent": true
    },
    {
      "subject": "GTS Root R4",
      "key": "ECDSA P-384",
      "sent": false,
      "root": true
    }
  ],
  "ecdsa_p256_cas": [
    "WE1"
  ],
  "checked_at": "2026-12-15T01:01:51.49381Z",
  "cached": false
}
```

The command line option `-json` uses the same fields. The field names
are stable.

## Fields

| Field          | Meaning |
|----------------|---------|
| `domain`       | normalized host |
| `port`         | normalized port |
| `verdict`      | `pq`, `no_pq` or `error` |
| `pq`           | `true` when the server accepted a hybrid PQ group |
| `key_exchange` | group negotiated by a default client, for example `X25519MLKEM768` |
| `tls_version`  | negotiated TLS version |
| `cipher_suite` | negotiated cipher suite |
| `took_ms`      | handshake time in milliseconds |
| `cert_valid`   | whether the certificate chain verified. Omitted if no handshake completed |
| `cert_error`   | why verification failed, when it did |
| `chain`        | the certificate chain, leaf first. Each entry has `subject`, `key` (for example `RSA 2048`), `sent` and `root`. `sent` is `false` for a root taken from the local trust store. If verification failed, only the certificates the server presented are listed |
| `server_key`   | key type of the server (leaf) certificate, for example `ECDSA P-256` |
| `ecdsa_p256_cas` | names of CA certificates in the chain that have an ECDSA P-256 key. The leaf is not counted. Roots, intermediates and cross-certificates all count. Only checked when `cert_valid` is `true`, because the rule applies to chains that lead to a trusted root. Omitted when there are none, so a result with `cert_valid` true, a `chain` and no `ecdsa_p256_cas` is a pass. It does not change `verdict` |
| `groups`       | per-group results, only with `-all`. Each has `group`, `pq`, `supported` and `error` |
| `note`         | extra explanation, for example when a server only does TLS 1.2 |
| `error`        | what went wrong, when `verdict` is `error` |
| `checked_at`   | when the probe ran, UTC |
| `cached`       | `true` when this is a stored result |

**Note:** Use `verdict` to tell whether the server supports PQ.
`key_exchange` shows what the default client negotiated, which can be
X25519 even if the server accepts PQ groups.

## Status codes

| Status | Meaning |
|--------|---------|
| 200    | a result, including `"verdict": "error"` for an unreachable or blocked target |
| 400    | missing or invalid `domain`, or a port that is not allowed. Body: `{"error": "..."}` |
| 429    | client rate limit. See the `Retry-After` header |
| 503    | too many probes running. See the `Retry-After` header |

## Other routes

* `GET /` is the web page.
* `GET /healthz` returns `200` and `ok`, for load balancers and monitoring.


# Details

`pqc-probe` uses the [crypto/tls](https://pkg.go.dev/crypto/tls) package. It gets the group from
`ConnectionState.CurveID` and reports the TLS version and cipher suite
from the same handshake. The timing measures the call to
`HandshakeContext`.

## Why a single handshake is not enough

A default go client offers both `X25519MLKEM768` and `X25519` and lets the
server choose. If X25519 shows in the output, the server may still
accept PQ groups. `pqc-probe` checks that in a separate handshake.

## The probes

* The default probe is one handshake with default settings, the same thing a
  modern browser would do. It gives the key exchange, TLS version, cipher
  suite and timing.
* The verdict probe is one handshake that offers only the PQ groups
  (`X25519MLKEM768`, `SecP256r1MLKEM768`, `SecP384r1MLKEM1024`). If it
  completes, the server supports PQ. If the server answers with a handshake
  alert such as `handshake_failure` or `insufficient_security`, it does not.
* With `-all`, there is one handshake per group, including X25519, P-256,
  P-384 and P-521, so you can see everything the server accepts.

## Certificate chain and the ECDSA P-256 check

`pqc-probe` also prints the certificate chain the server presented, leaf first, with
the key type and size of each certificate. If the root came from the local
trust store and the server did not send it, it is marked as not sent.

The ECDSA P-256 line has nothing to do with the PQ verdict. I added it because
Chrome has announced that from March 15, 2027 it will stop trusting CA keys
that use ECDSA P-256, and will show a full-page warning for sites whose chain
includes one.

The check fails when a CA certificate in the chain has an ECDSA P-256 key, and
it names that certificate. Roots, intermediates and cross-certificates all
count. The server's own key does not.

Chrome applies the rule only to chains that lead to a root in its root store.
So if the chain does not verify, for example one from a private CA, the result
is "not checked". Also, `pqc-probe` uses the chain that go builds from the local
trust store. When a certificate has several possible paths, this can differ
from the one Chrome picks. The check does not change the verdict or the exit
code.

## Errors are not "no PQ"

During the PQ-only handshake, `pqc-probe` treats `handshake_failure`,
`insufficient_security` and `illegal_parameter` alerts as refusals and sets
the verdict to `no_pq`. DNS failures, refused connections, resets, timeouts
and other TLS alerts such as `internal_error` or `unrecognized_name` set
the verdict to `error`. A DNS lookup failure, for example, exits with 2.

Some servers and middleboxes break on the larger ClientHello that a PQ key
share needs. A reset or a timeout in this case also gives an error verdict.

## TLS 1.2 servers

PQ groups exist only in TLS 1.3. If the default handshake negotiates TLS
1.2, `pqc-probe` sets the verdict to `no_pq` and explains the TLS 1.3 requirement
in the `note` field. Use `-all` to see which classical groups the server
accepts.

## Certificates

Handshakes run with certificate verification off, and the chain is verified
separately afterwards, against the name in the handshake. This way a bad
certificate does not hide the PQ result. Please look at `cert_valid` and
`cert_error` for the certificate check, and at `verdict` for the PQ result.

## HelloRetryRequest

A server may ask the client to retry with a different key share. This is a
normal part of TLS 1.3 and the [crypto/tls](https://pkg.go.dev/crypto/tls) package handles it, so there is
nothing to do on our side.

## Not covered

* The older `X25519Kyber768Draft00` group (0x6399), from before the final
  standard. It needs a different TLS library than the standard library. The
  probe code has a seam where it can be added.
* Post-quantum certificates and signatures. Only key exchange is checked.


# FAQ

**1. What does "post-quantum key exchange" mean?**

When a browser opens an HTTPS connection, both sides first agree on a secret
key, then use it to encrypt everything that follows. Today that usually relies
on elliptic curve math (X25519), which a large enough quantum computer could
break. Someone can record encrypted traffic now and decrypt it years later.
This is called "harvest now, decrypt later".

A post-quantum key exchange is a hybrid. It combines X25519 with [ML-KEM](https://csrc.nist.gov/pubs/fips/203/final), a
quantum-resistant algorithm standardized by NIST, as in `X25519MLKEM768`. The key
exchange stays secure as long as either half holds. Certificates, which prove
who the server is, are still classical. See [ECDHE-MLKEM key agreement for TLS 1.3](https://datatracker.ietf.org/doc/draft-ietf-tls-ecdhe-mlkem/).

The web page explains this too, under "Explanation". Please look at
[Screenshots](#screenshots-web-server).

**2. A big site shows "no post-quantum key exchange". Is the tool wrong?**

Probably not. The result depends on which server answered the connection. If
the default connection uses TLS 1.3, `pqc-probe` tries a separate handshake with only
PQ groups. You can also try `X25519MLKEM768` yourself with [OpenSSL](https://www.openssl.org/) 3.5 or
newer.

```
openssl s_client -connect example.com:443 -servername example.com \
    -groups X25519MLKEM768
```

A `handshake failure` alert means the server refused. Large sites also roll
out changes gradually, so the answer may differ by region or by server.

**3. The key exchange shows X25519, but the verdict says PQ is supported. Why?**

`pqc-probe` runs two handshakes. In the first one, the server picked X25519 from the
default offer, and that is the value shown in `key_exchange`. In the second
one, the client offered only PQ groups and the server accepted one. That is why
`verdict` says PQ is supported.

**4. Does a "yes" mean the whole connection is quantum safe?**

Not quite. The verdict covers the key exchange only. The certificate chain is
verified separately, and the result shows whether it passed. Also, a site
behind a CDN or load balancer can give a different PQ result depending on
which server answers.

**5. My site is on shared hosting and shows "no". How do I enable it?**

On shared hosting the TLS software belongs to the host, so you cannot turn it
on yourself. You can ask the host, move to a VPS running software built on
[OpenSSL](https://www.openssl.org/) 3.5 or newer, or put a CDN that supports it, such as [Cloudflare](https://www.cloudflare.com/),
in front of the site. With a CDN, visitors negotiate PQ with the CDN, and the
CDN still talks to the host with classic TLS.

**6. Why does the certificate say "not verified" but the PQ result still shows?**

`pqc-probe` verifies the certificate after the handshake. If verification fails,
for example with an expired or self-signed certificate, the output includes
the certificate error and the PQ verdict.

**7. Why is there a rate limit on the web page?**

Every check opens connections to the target. The cache and rate limits stop
repeated checks from overloading the service or the target. Please look at
[Server mode](#server-mode) for the settings.

**8. Can the command line tool check servers on my private network?**

Yes. The SSRF guard is only in server mode, so the command line tool connects
to whatever target it is given. The web interface blocks private addresses
unless the server is started with `-allow-private`.


# License (MIT)

pqc-probe is distributed under the MIT license. Please look at
[LICENSE.txt](LICENSE.txt) for details.

# Credits

* With assistance from [Claude Code](https://claude.com/claude-code) (Sonnet 5.5)


---
<sub>TOC/glossary expansion by https://github.com/muquit/markdown-toc-go v1.0.6 on Dec-14-2026</sub>
