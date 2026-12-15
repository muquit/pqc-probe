// Package web serves the pqc-probe HTML page and JSON API.
package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "embed"

	"github.com/muquit/pqc-probe/probe"
)

//go:embed static/index.html
var indexHTML []byte

const (
	maxDomainLen = 300
	// A full -all probe is one default handshake, one verdict handshake
	// and one handshake per group.
	handshakesDefault = 2
	handshakesAll     = 2 + 7
)

// Config controls the server.
type Config struct {
	Addr         string        // listen address, host:port
	CertFile     string        // TLS certificate file, with KeyFile enables HTTPS
	KeyFile      string        // TLS private key file
	CacheTTL     time.Duration // per-domain re-check window
	ProbeTimeout time.Duration // dial plus handshake limit per handshake
	IPRate       int           // checks per minute per client, 0 disables
	TrustProxy   bool          // honor X-Forwarded-For
	MaxProbes    int           // global cap on concurrent probes
	AllowPorts   map[string]bool
	AllowPrivate bool   // let probes reach private and loopback addresses
	All          bool   // probe every group, not just the verdict
	Version      string // shown at the top of the page
	Logger       *slog.Logger
}

func (c *Config) setDefaults() {
	if c.CacheTTL <= 0 {
		c.CacheTTL = 30 * time.Minute
	}
	if c.ProbeTimeout <= 0 {
		c.ProbeTimeout = 10 * time.Second
	}
	if c.MaxProbes <= 0 {
		c.MaxProbes = 20
	}
	if len(c.AllowPorts) == 0 {
		c.AllowPorts = map[string]bool{"443": true, "8443": true}
	}
	if c.Logger == nil {
		c.Logger = slog.Default()
	}
}

// Server is the HTTP service.
type Server struct {
	cfg   Config
	log   *slog.Logger
	cache *cache
	limit *limiter
	slots chan struct{}
	dial  probe.DialFunc
	ctx   context.Context
	page  []byte // index.html with the version filled in
	csp   string
}

// New builds a Server. Probes always go through the SSRF guard.
func New(cfg Config) *Server {
	cfg.setDefaults()
	guard := NewGuard(cfg.AllowPorts)
	guard.AllowPrivate = cfg.AllowPrivate
	return &Server{
		cfg:   cfg,
		log:   cfg.Logger,
		cache: newCache(cfg.CacheTTL),
		limit: newLimiter(cfg.IPRate),
		slots: make(chan struct{}, cfg.MaxProbes),
		dial:  guard.DialContext,
		ctx:   context.Background(),
		page:  renderPage(indexHTML, cfg.Version),
		csp:   contentSecurityPolicy(indexHTML),
	}
}

// Handler returns the routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /api/check", s.handleCheck)
	mux.HandleFunc("GET /healthz", s.handleHealth)
	return mux
}

// Run serves until ctx is canceled, then shuts down cleanly, letting
// in-flight probes finish.
func (s *Server) Run(ctx context.Context) error {
	// Probes outlive a shutdown signal so Shutdown can drain them.
	s.ctx = context.WithoutCancel(ctx)

	server := &http.Server{
		Addr:              s.cfg.Addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      s.budget() + 5*time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),
	}

	serveErr := make(chan error, 1)
	useTLS := s.cfg.CertFile != "" && s.cfg.KeyFile != ""
	go func() {
		if useTLS {
			serveErr <- server.ListenAndServeTLS(s.cfg.CertFile, s.cfg.KeyFile)
			return
		}
		serveErr <- server.ListenAndServe()
	}()
	s.log.Info("listening", "addr", s.cfg.Addr, "https", useTLS, "cache_ttl", s.cfg.CacheTTL,
		"ip_rate", s.cfg.IPRate, "max_probes", s.cfg.MaxProbes, "trust_proxy", s.cfg.TrustProxy)

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	s.log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.budget()+5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
}

// budget is the longest one check may take.
func (s *Server) budget() time.Duration {
	handshakes := handshakesDefault
	if s.cfg.All {
		handshakes = handshakesAll
	}
	return s.cfg.ProbeTimeout * time.Duration(handshakes)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}

func (s *Server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", s.csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	_, _ = w.Write(s.page)
}

// renderPage fills the version placeholder. The version is escaped, and the
// placeholder sits outside the script and style blocks, so the CSP hashes
// computed from the template stay valid.
func renderPage(page []byte, version string) []byte {
	return bytes.ReplaceAll(page, []byte("{{VERSION}}"), []byte(html.EscapeString(version)))
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	domain := strings.TrimSpace(r.URL.Query().Get("domain"))
	if domain == "" {
		apiError(w, http.StatusBadRequest, "domain is required")
		return
	}
	if len(domain) > maxDomainLen {
		apiError(w, http.StatusBadRequest, "domain is too long")
		return
	}
	host, port, err := probe.Normalize(domain)
	if err != nil {
		apiError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !PortAllowed(s.cfg.AllowPorts, port) {
		apiError(w, http.StatusBadRequest, "port "+port+" is not allowed")
		return
	}

	client := clientKey(r, s.cfg.TrustProxy)
	if ok, wait := s.limit.allow(client); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		apiError(w, http.StatusTooManyRequests, "too many requests, slow down")
		return
	}

	key := net.JoinHostPort(host, port)
	if result, ok := s.cache.get(key); ok {
		s.log.Info("check", "target", key, "verdict", result.Verdict, "cached", true, "client", client)
		writeJSON(w, http.StatusOK, result)
		return
	}

	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		w.Header().Set("Retry-After", "5")
		apiError(w, http.StatusServiceUnavailable, "server is busy, try again shortly")
		return
	}

	result, cached := s.cache.do(key, func() *probe.Result { return s.runProbe(host, port) })
	s.log.Info("check", "target", key, "verdict", result.Verdict, "cached", cached, "client", client)
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) runProbe(host, port string) *probe.Result {
	ctx, cancel := context.WithTimeout(s.ctx, s.budget())
	defer cancel()
	return probe.Check(ctx, net.JoinHostPort(host, port), probe.Options{
		Timeout: s.cfg.ProbeTimeout,
		All:     s.cfg.All,
		Dial:    s.dial,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil && !errors.Is(err, context.Canceled) {
		slog.Debug("write response", "err", err)
	}
}

func apiError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// contentSecurityPolicy allows only the page's own inline script and style,
// identified by hash, and requests back to the same origin.
func contentSecurityPolicy(page []byte) string {
	return "default-src 'none'; " +
		"script-src " + inlineHash(page, "script") + "; " +
		"style-src " + inlineHash(page, "style") + "; " +
		"connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
}

// inlineHash returns the CSP source for the contents of the page's single
// <tag>...</tag> block, which must have no attributes.
func inlineHash(page []byte, tag string) string {
	pageText := string(page)
	start := strings.Index(pageText, "<"+tag+">")
	end := strings.Index(pageText, "</"+tag+">")
	if start < 0 || end < start {
		return "'none'"
	}
	body := pageText[start+len(tag)+2 : end]
	sum := sha256.Sum256([]byte(body))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}
