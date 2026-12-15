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
