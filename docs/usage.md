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
