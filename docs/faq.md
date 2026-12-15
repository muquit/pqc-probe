# FAQ

**1. What does "post-quantum key exchange" mean?**

When a browser opens an HTTPS connection, both sides first agree on a secret
key, then use it to encrypt everything that follows. Today that usually relies
on elliptic curve math (X25519), which a large enough quantum computer could
break. Someone can record encrypted traffic now and decrypt it years later.
This is called "harvest now, decrypt later".

A post-quantum key exchange is a hybrid. It combines X25519 with @ML_KEM@, a
quantum-resistant algorithm standardized by NIST, as in `X25519MLKEM768`. The key
exchange stays secure as long as either half holds. Certificates, which prove
who the server is, are still classical. See @ECDHE_MLKEM@.

The web page explains this too, under "Explanation". Please look at
[Screenshots](#screenshots-web-server).

**2. A big site shows "no post-quantum key exchange". Is the tool wrong?**

Probably not. The result depends on which server answered the connection. If
the default connection uses TLS 1.3, @ME@ tries a separate handshake with only
PQ groups. You can also try `X25519MLKEM768` yourself with @OPENSSL@ 3.5 or
newer.

```
openssl s_client -connect example.com:443 -servername example.com \
    -groups X25519MLKEM768
```

A `handshake failure` alert means the server refused. Large sites also roll
out changes gradually, so the answer may differ by region or by server.

**3. The key exchange shows X25519, but the verdict says PQ is supported. Why?**

@ME@ runs two handshakes. In the first one, the server picked X25519 from the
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
@OPENSSL@ 3.5 or newer, or put a CDN that supports it, such as @CLOUDFLARE@,
in front of the site. With a CDN, visitors negotiate PQ with the CDN, and the
CDN still talks to the host with classic TLS.

**6. Why does the certificate say "not verified" but the PQ result still shows?**

@ME@ verifies the certificate after the handshake. If verification fails,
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
