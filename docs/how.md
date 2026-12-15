# Details

@ME@ uses the @GO_TLS@ package. It gets the group from
`ConnectionState.CurveID` and reports the TLS version and cipher suite
from the same handshake. The timing measures the call to
`HandshakeContext`.

## Why a single handshake is not enough

A default go client offers both `X25519MLKEM768` and `X25519` and lets the
server choose. If X25519 shows in the output, the server may still
accept PQ groups. @ME@ checks that in a separate handshake.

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

@ME@ also prints the certificate chain the server presented, leaf first, with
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
is "not checked". Also, @ME@ uses the chain that go builds from the local
trust store. When a certificate has several possible paths, this can differ
from the one Chrome picks. The check does not change the verdict or the exit
code.

## Errors are not "no PQ"

During the PQ-only handshake, @ME@ treats `handshake_failure`,
`insufficient_security` and `illegal_parameter` alerts as refusals and sets
the verdict to `no_pq`. DNS failures, refused connections, resets, timeouts
and other TLS alerts such as `internal_error` or `unrecognized_name` set
the verdict to `error`. A DNS lookup failure, for example, exits with 2.

Some servers and middleboxes break on the larger ClientHello that a PQ key
share needs. A reset or a timeout in this case also gives an error verdict.

## TLS 1.2 servers

PQ groups exist only in TLS 1.3. If the default handshake negotiates TLS
1.2, @ME@ sets the verdict to `no_pq` and explains the TLS 1.3 requirement
in the `note` field. Use `-all` to see which classical groups the server
accepts.

## Certificates

Handshakes run with certificate verification off, and the chain is verified
separately afterwards, against the name in the handshake. This way a bad
certificate does not hide the PQ result. Please look at `cert_valid` and
`cert_error` for the certificate check, and at `verdict` for the PQ result.

## HelloRetryRequest

A server may ask the client to retry with a different key share. This is a
normal part of TLS 1.3 and the @GO_TLS@ package handles it, so there is
nothing to do on our side.

## Not covered

* The older `X25519Kyber768Draft00` group (0x6399), from before the final
  standard. It needs a different TLS library than the standard library. The
  probe code has a seam where it can be added.
* Post-quantum certificates and signatures. Only key exchange is checked.
