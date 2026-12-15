package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/muquit/pqc-probe/probe"
	"github.com/muquit/pqc-probe/web"
)

// Set at build time with -ldflags "-X main.version=x.y.z".
var (
	me         = "pqc-probe"
	version    = "dev"
	projectURL = "https://github.com/muquit/pqc-probe"
)

const maxWorkers = 8

// Defaults shared by the flag definitions and the help text.
const (
	defaultTimeout    = 10 * time.Second
	defaultBind       = "127.0.0.1"
	defaultPort       = 8080
	defaultCacheTTL   = 30 * time.Minute
	defaultIPRate     = 10
	defaultMaxProbes  = 20
	defaultAllowPorts = "443,8443"
)

// cliOptions holds the command line options for a batch of probes.
type cliOptions struct {
	file         string
	asJSON       bool
	all          bool
	timeout      time.Duration
	sni          string
	noEmoji      bool
	showVersion  bool
	showHelp     bool
	showExamples bool
	serverMode   bool
}

type serverFlags struct {
	bind       string
	port       int
	cacheTTL   time.Duration
	ipRate     int
	trustProxy bool
	maxProbes  int
	allowPorts string
	allowPriv  bool
	certFile   string
	keyFile    string
	timeout    time.Duration
	all        bool
}

func main() {
	os.Exit(run())
}

// defineFlags registers every command line flag on fs. The help text in
// usage.go must document each one, and a test checks that it does.
func defineFlags(fs *flag.FlagSet, opts *cliOptions, sf *serverFlags) {
	fs.StringVar(&opts.file, "f", "", "read targets from `file`, one per line")
	fs.BoolVar(&opts.asJSON, "json", false, "output JSON")
	fs.BoolVar(&opts.all, "all", false, "probe every group individually")
	fs.DurationVar(&opts.timeout, "timeout", defaultTimeout, "dial plus handshake limit")
	fs.StringVar(&opts.sni, "sni", "", "override the server name sent in the handshake")
	fs.BoolVar(&opts.noEmoji, "no-emoji", false, "do not print check and cross marks in text output")
	fs.BoolVar(&opts.showVersion, "version", false, "print version and exit")
	fs.BoolVar(&opts.showVersion, "v", false, "print version and exit (same as -version)")
	fs.BoolVar(&opts.showHelp, "help", false, "show help")
	fs.BoolVar(&opts.showHelp, "h", false, "show help (same as -help)")
	fs.BoolVar(&opts.showExamples, "ex", false, "show examples")
	fs.BoolVar(&opts.serverMode, "server", false, "run as a web service instead of a CLI")
	fs.StringVar(&sf.bind, "bind", defaultBind, "server: address to listen on")
	fs.IntVar(&sf.port, "port", defaultPort, "server: port to listen on")
	fs.DurationVar(&sf.cacheTTL, "cache-ttl", defaultCacheTTL, "server: re-check window per domain")
	fs.IntVar(&sf.ipRate, "ip-rate", defaultIPRate, "server: checks per minute per client IP (0 disables)")
	fs.BoolVar(&sf.trustProxy, "trust-proxy", false, "server: honor X-Forwarded-For for the client IP")
	fs.IntVar(&sf.maxProbes, "max-probes", defaultMaxProbes, "server: maximum concurrent probes")
	fs.BoolVar(&sf.allowPriv, "allow-private", false, "server: allow private, loopback and link-local targets")
	fs.StringVar(&sf.certFile, "cert-file", "", "server: TLS certificate `file` (enables HTTPS, needs -key-file)")
	fs.StringVar(&sf.keyFile, "key-file", "", "server: TLS private key `file` (enables HTTPS, needs -cert-file)")
	fs.StringVar(&sf.allowPorts, "allow-ports", defaultAllowPorts, "server: comma separated target ports allowed")
}

func run() int {
	var opts cliOptions
	var sf serverFlags

	defineFlags(flag.CommandLine, &opts, &sf)
	flag.Usage = func() { printUsage(os.Stderr) }
	flag.Parse()

	if opts.showHelp {
		printUsage(os.Stdout)
		return 0
	}

	if opts.showExamples {
		printExamples(os.Stdout)
		return 0
	}

	if opts.showVersion {
		printVersion()
		return 0
	}

	if opts.serverMode {
		if flag.NArg() > 0 || opts.file != "" {
			fmt.Fprintln(os.Stderr, "pqc-probe: -server does not take targets or -f")
			return 2
		}
		sf.timeout, sf.all = opts.timeout, opts.all
		return runServer(sf)
	}

	targets, err := collectTargets(opts.file, flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, "pqc-probe:", err)
		return 2
	}
	if len(targets) == 0 {
		printUsage(os.Stderr)
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	probeOpts := probe.Options{
		Timeout: opts.timeout,
		SNI:     opts.sni,
		All:     opts.all,
	}
	results := probeAll(ctx, targets, probeOpts)

	if opts.asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		var output any = results
		if len(results) == 1 {
			output = results[0]
		}
		if err := encoder.Encode(output); err != nil {
			fmt.Fprintln(os.Stderr, "pqc-probe:", err)
			return 2
		}
	} else {
		for i, r := range results {
			if i > 0 {
				fmt.Println()
			}
			printText(r, !opts.noEmoji)
		}
	}
	return exitCode(results)
}

func runServer(sf serverFlags) int {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	ports, err := web.ParsePorts(sf.allowPorts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pqc-probe: -allow-ports:", err)
		return 2
	}

	if err := checkTLSFiles(sf.certFile, sf.keyFile); err != nil {
		fmt.Fprintln(os.Stderr, "pqc-probe:", err)
		return 2
	}
	if sf.certFile == "" {
		logger.Warn("serving plain HTTP, use -cert-file and -key-file for HTTPS, or run behind a TLS proxy")
	}

	if ports[web.AnyPort] {
		if !sf.allowPriv {
			fmt.Fprintln(os.Stderr, "pqc-probe: -allow-ports '*' needs -allow-private, it lets anyone who can reach the page scan ports on the targets")
			return 2
		}
		logger.Warn("-allow-ports '*' is set: any port can be probed, so the page can be used to scan ports on reachable hosts. Do not expose this instance publicly")
	}

	if sf.allowPriv {
		logger.Warn("-allow-private is set: internal addresses can be probed, do not expose this instance publicly")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := web.New(web.Config{
		Addr:         net.JoinHostPort(sf.bind, strconv.Itoa(sf.port)),
		CertFile:     sf.certFile,
		KeyFile:      sf.keyFile,
		CacheTTL:     sf.cacheTTL,
		ProbeTimeout: sf.timeout,
		IPRate:       sf.ipRate,
		TrustProxy:   sf.trustProxy,
		MaxProbes:    sf.maxProbes,
		AllowPorts:   ports,
		AllowPrivate: sf.allowPriv,
		All:          sf.all,
		Version:      version,
		Logger:       logger,
	})
	if err := srv.Run(ctx); err != nil {
		logger.Error("server stopped", "err", err)
		return 2
	}
	return 0
}

// checkTLSFiles makes sure -cert-file and -key-file come as a pair and load,
// so a bad pair fails at startup with a clear message.
func checkTLSFiles(certFile, keyFile string) error {
	if certFile == "" && keyFile == "" {
		return nil
	}
	if certFile == "" || keyFile == "" {
		return errors.New("-cert-file and -key-file must be given together")
	}
	if _, err := tls.LoadX509KeyPair(certFile, keyFile); err != nil {
		return fmt.Errorf("load TLS certificate and key: %w", err)
	}
	return nil
}

func printVersion() {
	fmt.Printf("%s %s\n", me, version)
	fmt.Println(projectURL)
	fmt.Println("Compiled with go version:", runtime.Version())
}

func collectTargets(file string, args []string) ([]string, error) {
	var targets []string
	for _, arg := range args {
		targets = append(targets, probe.SplitTargets(arg)...)
	}
	if file == "" {
		return targets, nil
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("open targets file: %w", err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		targets = append(targets, probe.SplitTargets(line)...)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read targets file: %w", err)
	}
	return targets, nil
}

// probeAll runs targets through a bounded worker pool and returns results
// in input order.
func probeAll(ctx context.Context, targets []string, opts probe.Options) []*probe.Result {
	results := make([]*probe.Result, len(targets))
	jobs := make(chan int)
	var wg sync.WaitGroup
	workers := min(maxWorkers, len(targets))
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = probe.Check(ctx, targets[i], opts)
			}
		}()
	}
	for i := range targets {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}

func exitCode(results []*probe.Result) int {
	code := 0
	for _, r := range results {
		switch r.Verdict {
		case probe.VerdictError:
			return 2
		case probe.VerdictNoPQ:
			code = 1
		}
		for _, group := range r.Groups {
			if group.Error != "" {
				return 2
			}
		}
	}
	return code
}

func printText(r *probe.Result, emoji bool) {
	fmt.Printf("Domain:        %s\n", r.Domain)
	if r.Verdict == probe.VerdictError {
		fmt.Printf("Verdict:       ERROR: %s%s\n", r.Error, mark(false, emoji))
		return
	}
	fmt.Printf("Key exchange:  %s\n", r.KeyExchange)
	fmt.Printf("TLS version:   %s\n", r.TLSVersion)
	fmt.Printf("Cipher suite:  %s\n", r.CipherSuite)
	fmt.Printf("Took:          %d ms\n", r.TookMS)
	if r.CertValid != nil {
		if *r.CertValid {
			fmt.Println("Certificate:   valid")
		} else {
			fmt.Printf("Certificate:   NOT verified (%s)\n", r.CertError)
		}
	}
	if r.ServerKey != "" {
		fmt.Printf("Server key:    %s\n", r.ServerKey)
	}
	if len(r.Chain) > 0 {
		fmt.Printf("Chain:         %s\n", formatChain(r.Chain))
		if r.CertValid != nil && !*r.CertValid {
			fmt.Println("ECDSA P-256:   not checked, the chain did not verify to a trusted root")
		} else {
			fmt.Printf("ECDSA P-256:   %s%s\n", p256Status(r.P256CAs), mark(len(r.P256CAs) == 0, emoji))
		}
	}
	for _, g := range r.Groups {
		status := "no"
		if g.Supported {
			status = "yes"
		} else if g.Error != "" {
			status = "error: " + g.Error
		}
		fmt.Printf("  %-20s %s\n", g.Group, status)
	}
	if r.Note != "" {
		fmt.Printf("Note:          %s\n", r.Note)
	}
	if r.PQ {
		fmt.Printf("Verdict:       post-quantum key exchange is supported%s\n", mark(true, emoji))
	} else {
		fmt.Printf("Verdict:       no post-quantum key exchange%s\n", mark(false, emoji))
	}
}

// formatChain renders the chain on one line, leaf first. A root the server
// did not send is marked, as it came from the local trust store.
func formatChain(chain []probe.CertInfo) string {
	parts := make([]string, len(chain))
	for i, c := range chain {
		parts[i] = fmt.Sprintf("%s (%s)", c.Subject, c.Key)
	}
	out := strings.Join(parts, " → ")
	if last := chain[len(chain)-1]; last.Root && !last.Sent {
		out += " (root, not sent)"
	}
	return out
}

// p256Status describes whether any CA certificate in the chain has an ECDSA
// P-256 key. It does not affect the verdict or the exit code.
func p256Status(cas []string) string {
	if len(cas) == 0 {
		return "pass, no CA certificate in the chain uses ECDSA P-256"
	}
	quoted := make([]string, len(cas))
	for i, name := range cas {
		quoted[i] = strconv.Quote(name)
	}
	return "FAIL, " + strings.Join(quoted, ", ") + " in this chain has an ECDSA P-256 key"
}

// mark returns a check mark or cross emoji with a leading space, or an
// empty string when emoji are turned off.
func mark(ok, emoji bool) string {
	switch {
	case !emoji:
		return ""
	case ok:
		return " ✅"
	default:
		return " ❌"
	}
}
