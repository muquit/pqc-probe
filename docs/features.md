# Features

* Simple cross-platform single binary written in @GO@, only uses go standard libs
* Command line tool and web service (`-server`)
* Verdict probe that offers only post-quantum key exchange groups
* Also does a normal handshake, to show the key exchange, TLS version and cipher suite a browser would get
* Test every group with `-all`
* Connection problems (DNS failure, timeout, refused) are reported as errors, never as "no post-quantum"
* Certificate verified separately, chain shown with key types
* Warns if a CA certificate in the chain uses an ECDSA P-256 key, which Chrome plans to stop trusting on March 15, 2027 ([details](#certificate-chain-and-the-ecdsa-p-256-check))
* Supports multiple targets, as `host`, `host:port` or URL. Supports IPv6 as well
* Supports international domain names, converted with @PUNYCODE@ for DNS, SNI and certificate checks
* JSON output with `-json`, same as the web API. Exit codes (0, 1, 2) tell scripts if all targets negotiated PQ, some did not, or some had errors
* Web server mode has built-in protections: a result cache per domain, rate limits per client and for concurrent probes, and a guard against @SSRF@ (see [details](#ssrf-protection))
* The web server can serve HTTPS itself with `-cert-file` and `-key-file`, or run as plain HTTP behind a TLS proxy (see [details](#https))
* The CLI can probe local hosts directly. The web server can too, with `-allow-private` (for LAN-only instances, see [details](#ssrf-protection))
* Can run as a @SYSTEMD@ service on Linux, a hardened unit file is provided (see [details](#running-under-systemd))
etc.
