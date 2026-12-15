# Table Of Contents
- [v1.0.2](#v102)
- [v1.0.1](#v101)

# v1.0.2

* Fix the certificate chain for a server whose chain does not verify. It
  listed every certificate the server sent, in order, so repeated and
  unrelated certificates showed up. It now shows one path from the server
  certificate up through the certificates the server sent, following issuer
  signatures.
* Allow `-allow-ports '*'` in server mode to probe any port. It needs
  `-allow-private`, logs a warning at startup, and is documented as a port
  scanning risk: use it only on a LAN instance that untrusted users cannot
  reach.
* Add HTTPS support for server mode with `-cert-file` and `-key-file`. Both
  are needed together, and the server checks them at startup. Without them it
  serves plain HTTP and logs a warning. Add a how-to for generating a
  self-signed certificate, and an example in the systemd unit file that uses
  `LoadCredential=`.
* Add `-allow-private` for server mode. It lets a LAN-only instance probe
  private, loopback, link-local and CGNAT addresses. Cloud metadata,
  multicast and unspecified addresses stay blocked. The server logs a
  warning at startup. It is off by default.
* The SSRF block message now says why a target was refused, and mentions
  `-allow-private`. It does not show the resolved address.
* The web page links to the project, in the header version and in the
  footer.
* Rename the "What does this mean?" section of the web page to
  "Explanation".
* Explain what SSRF is in the docs.
* Show the certificate chain, leaf first, with each key type and size, for
  example `cygnalabs.com (RSA 2048) → YR2 (RSA 2048) → ... (root, not sent)`.
  It appears in text output, in the web page and as the `chain` field in
  JSON. A root taken from the local trust store is marked as not sent.
* Show the server key type and an ECDSA P-256 check, based on Chrome's plan to
  stop trusting P-256 CA keys on March 15, 2027. It fails when a CA
  certificate in the chain has an ECDSA P-256 key, and names it. Roots,
  intermediates and cross-certificates count. The server's own key does not.
  A chain that does not verify to a trusted root is reported as not checked.
  A check mark or cross is shown like the verdict. It does not change the
  verdict or the exit code.
* Add a Verdict line to the web card, like the command line output.
* Explain the ECDSA P-256 check in the web page and in the docs.

(Dec-14-2026)


# v1.0.1

* Initial release.
* Check hosts, `host:port` and URLs from the command line or a file. Use
  `-json` for JSON output and `-all` to check each group separately.
* Internationalized domain names are converted to Punycode, using only the
  standard library.
* Report a handshake refusal as "no PQ" for the PQ-only probe. Other TLS
  alerts are reported as errors.
* Use `-server` for the web page and JSON API. Server mode includes a
  per-domain cache, a per-client rate limit, a cap on concurrent probes
  and an SSRF guard.

(Dec-04-2026)
