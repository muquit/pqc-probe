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

The screenshots were created with @README_SHOTS@ (not published yet).

Please look at [Usage](#usage) for the flags and @CHANGELOG@ for what
has changed in the current version.
