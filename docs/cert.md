## HTTPS

By default @ME@ serves plain HTTP. To serve HTTPS directly, give the server
a certificate and a private key in PEM format:

```bash
pqc-probe -server -cert-file cert.pem -key-file key.pem
```

Both flags are needed together. The files are read at startup, so please
restart the server after renewing a certificate. The flags are not needed when
@ME@ runs behind a reverse proxy that terminates TLS.

### How to generate a self-signed certificate

For personal use or testing, a self-signed certificate can be created with the
@OPENSSL@ command line tool. It is installed on macOS and most Linux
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
