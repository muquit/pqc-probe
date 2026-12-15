package main

import (
	"fmt"
	"io"
	"runtime"
	"strconv"
	"time"
)

// Help text in the style of mailsend-go: a version header, then each option
// as "-name arg   - description", with the options of -server indented under
// it. The descriptions start in one column, so continuation lines line up.
const (
	flagWidth = 25 // the "- " of every description starts at this column
	descIndex = flagWidth + 2
)

type usageRow struct {
	flag string   // already indented
	desc []string // one entry per output line
}

func usageRows() []usageRow {
	return []usageRow{
		{"  -f file", []string{
			"read targets from file, one or more per line.",
			"Blank lines and lines starting with # are ignored"}},
		{"  -all", []string{"probe every group individually. Also used by -server"}},
		{"  -json", []string{"output JSON, the same schema the web API returns"}},
		{"  -timeout duration", []string{
			"dial plus handshake limit, per handshake. Also used by",
			"-server. Default is " + defaultTimeout.String()}},
		{"  -sni name", []string{
			"server name to send in the handshake.",
			"Default is the target host"}},
		{"  -no-emoji", []string{"do not print the check and cross marks"}},
		{"  -ex", []string{"show examples"}},
		{"  -help, -h", []string{"show this help"}},
		{"  -version, -v", []string{"show version and exit"}},
		{"  -server", []string{"run as a web service. Takes no targets or -f"}},
		{"   -bind address", []string{"address to listen on. Default is " + defaultBind}},
		{"   -port port", []string{"port to listen on. Default is " + strconv.Itoa(defaultPort)}},
		{"   -cache-ttl duration", []string{
			"how long a result is reused for the same domain.",
			"Default is " + shortDuration(defaultCacheTTL)}},
		{"   -ip-rate n", []string{
			"checks per minute per client IP, 0 disables.",
			"Default is " + strconv.Itoa(defaultIPRate)}},
		{"   -trust-proxy", []string{
			"take the client IP from X-Forwarded-For. Use only",
			"behind a trusted proxy"}},
		{"   -max-probes n", []string{"most probes running at once. Default is " + strconv.Itoa(defaultMaxProbes)}},
		{"   -cert-file file", []string{
			"TLS certificate (PEM) to serve HTTPS. Needs -key-file.",
			"Without both, the server uses plain HTTP"}},
		{"   -key-file file", []string{"TLS private key (PEM) for -cert-file"}},
		{"   -allow-ports list", []string{
			"comma separated target ports that may be probed.",
			"Default is " + defaultAllowPorts + ". '*' allows every port,",
			"needs -allow-private. It lets anyone who can reach the",
			"page scan ports, so use it only on a private LAN"}},
		{"   -allow-private", []string{
			"let the server probe private, loopback and link-local",
			"addresses. Cloud metadata stays blocked. Use only on a",
			"LAN instance that is not exposed publicly"}},
	}
}

// shortDuration prints 30m for 30 minutes, where Duration.String gives 30m0s.
func shortDuration(d time.Duration) string {
	switch {
	case d%time.Hour == 0:
		return fmt.Sprintf("%dh", d/time.Hour)
	case d%time.Minute == 0:
		return fmt.Sprintf("%dm", d/time.Minute)
	default:
		return d.String()
	}
}

// usageBody is the help text without the version header.
func usageBody() string {
	body := fmt.Sprintf(` %[1]s [options] target [target ...]
 %[1]s -f file [options]
 %[1]s -server [options]
  A target is a host, host:port or URL. Separate targets with spaces or commas.
  Where the options are:
`, me)

	for _, row := range usageRows() {
		for i, line := range row.desc {
			if i == 0 {
				body += fmt.Sprintf("%-*s- %s\n", flagWidth, row.flag, line)
			} else {
				body += fmt.Sprintf("%*s%s\n", descIndex, "", line)
			}
		}
	}

	body += `
Exit codes:
   0  every target negotiated PQ
   1  at least one target did not negotiate PQ
   2  at least one target errored (DNS, connect, timeout, protocol)
`
	return body
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, " Version: @($) %s %s\n %s\n Compiled with go version: %s\n\n%s",
		me, version, projectURL, runtime.Version(), usageBody())
}
