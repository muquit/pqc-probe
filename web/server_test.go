package web

import (
	"crypto/tls"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/muquit/pqc-probe/probe"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.RemoteAddr = "203.0.113.7:4000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthAndIndex(t *testing.T) {
	h := New(Config{}).Handler()

	if rec := get(t, h, "/healthz"); rec.Code != http.StatusOK {
		t.Errorf("/healthz = %d", rec.Code)
	}

	rec := get(t, h, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("/ = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<title>pqc-probe</title>") {
		t.Error("index page not served")
	}
	csp := rec.Header().Get("Content-Security-Policy")
	if strings.Contains(csp, "'none'; ") && strings.Contains(csp, "script-src 'none'") {
		t.Errorf("CSP hash was not computed: %s", csp)
	}
	if !strings.Contains(csp, "script-src 'sha256-") || !strings.Contains(csp, "style-src 'sha256-") {
		t.Errorf("CSP should pin the inline script and style: %s", csp)
	}

	if rec := get(t, h, "/nope"); rec.Code != http.StatusNotFound {
		t.Errorf("/nope = %d, want 404", rec.Code)
	}
}

func TestIndexShowsVersion(t *testing.T) {
	h := New(Config{Version: "v1.2.3"}).Handler()
	body := get(t, h, "/").Body.String()
	if !strings.Contains(body, `>v1.2.3</a>`) {
		t.Error("version not shown in the page")
	}
	if strings.Contains(body, "{{VERSION}}") {
		t.Error("placeholder left in the page")
	}

	h = New(Config{Version: `<script>alert(1)</script>`}).Handler()
	if body := get(t, h, "/").Body.String(); strings.Contains(body, "<script>alert(1)") {
		t.Error("version was not escaped")
	}
}

func TestPageHasNoExternalAssets(t *testing.T) {
	page := string(indexHTML)
	for _, bad := range []string{"http://", "src=\"http", "href=\"http://", "@import", "url("} {
		if strings.Contains(page, bad) {
			t.Errorf("page contains %q", bad)
		}
	}
}

func TestCheckBadInput(t *testing.T) {
	h := New(Config{}).Handler()
	tests := []struct {
		name, path string
		want       int
	}{
		{"missing domain", "/api/check", http.StatusBadRequest},
		{"empty domain", "/api/check?domain=", http.StatusBadRequest},
		{"bad port value", "/api/check?domain=example.com:abc", http.StatusBadRequest},
		{"port not allowed", "/api/check?domain=example.com:22", http.StatusBadRequest},
		{"too long", "/api/check?domain=" + strings.Repeat("a", 400), http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(t, h, tt.path)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d (%s)", rec.Code, tt.want, rec.Body)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] == "" {
				t.Errorf("want a JSON error body, got %q", rec.Body)
			}
		})
	}
}

// The real guard must refuse loopback targets, which is where the test
// servers live.
func TestCheckBlocksInternalTargets(t *testing.T) {
	h := New(Config{ProbeTimeout: 2 * time.Second}).Handler()
	for _, target := range []string{"127.0.0.1", "127.0.0.1:0443", "[::1]", "localhost", "10.0.0.1", "169.254.169.254"} {
		t.Run(target, func(t *testing.T) {
			rec := get(t, h, "/api/check?domain="+target)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d", rec.Code)
			}
			var r probe.Result
			if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
				t.Fatal(err)
			}
			if r.Port != "443" {
				t.Errorf("port = %q, want 443", r.Port)
			}
			if r.Verdict != probe.VerdictError || !strings.Contains(r.Error, ErrBlocked.Error()) {
				t.Errorf("verdict=%q error=%q, want a blocked error", r.Verdict, r.Error)
			}
		})
	}
}

func startTLS(t *testing.T, curves []tls.CurveID) string {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.NotFoundHandler())
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS13, CurvePreferences: curves}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv.Listener.Addr().String()
}

// newOpenServer returns a Server whose guard is replaced by a plain dialer
// and which allows the test server's random port, so the handler flow can be
// tested against a local TLS server.
func newOpenServer(t *testing.T, addr string, cfg Config) *Server {
	t.Helper()
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AllowPorts = map[string]bool{port: true}
	if cfg.ProbeTimeout == 0 {
		cfg.ProbeTimeout = 5 * time.Second
	}
	s := New(cfg)
	s.dial = (&net.Dialer{}).DialContext
	return s
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) probe.Result {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	var r probe.Result
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCheckAndCache(t *testing.T) {
	addr := startTLS(t, []tls.CurveID{tls.X25519MLKEM768, tls.X25519})
	h := newOpenServer(t, addr, Config{}).Handler()
	path := "/api/check?domain=" + addr

	first := decode(t, get(t, h, path))
	if first.Verdict != probe.VerdictPQ || !first.PQ || first.KeyExchange != "X25519MLKEM768" {
		t.Fatalf("first = %+v", first)
	}
	if first.Cached {
		t.Error("first result must not be cached")
	}

	second := decode(t, get(t, h, path))
	if !second.Cached {
		t.Error("repeat check must be served from the cache")
	}
	if !second.CheckedAt.Equal(first.CheckedAt) {
		t.Errorf("checked_at changed: %v vs %v", first.CheckedAt, second.CheckedAt)
	}
}

func TestCheckClassicalServer(t *testing.T) {
	addr := startTLS(t, []tls.CurveID{tls.X25519})
	h := newOpenServer(t, addr, Config{}).Handler()
	r := decode(t, get(t, h, "/api/check?domain="+addr))
	if r.Verdict != probe.VerdictNoPQ || r.PQ {
		t.Fatalf("got %+v", r)
	}
}

func TestCheckRateLimit(t *testing.T) {
	addr := startTLS(t, []tls.CurveID{tls.X25519MLKEM768})
	h := newOpenServer(t, addr, Config{IPRate: 2}).Handler()
	path := "/api/check?domain=" + addr

	for i := range 2 {
		if rec := get(t, h, path); rec.Code != http.StatusOK {
			t.Fatalf("request %d = %d", i, rec.Code)
		}
	}
	rec := get(t, h, path)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("missing Retry-After")
	}
}

func TestCheckBusy(t *testing.T) {
	addr := startTLS(t, []tls.CurveID{tls.X25519MLKEM768})
	s := newOpenServer(t, addr, Config{MaxProbes: 1})
	s.slots <- struct{}{} // the only slot is taken
	rec := get(t, s.Handler(), "/api/check?domain="+addr)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestCheckBusyStillServesCache(t *testing.T) {
	addr := startTLS(t, []tls.CurveID{tls.X25519MLKEM768})
	s := newOpenServer(t, addr, Config{MaxProbes: 1})
	h := s.Handler()
	path := "/api/check?domain=" + addr
	decode(t, get(t, h, path))

	s.slots <- struct{}{}
	if r := decode(t, get(t, h, path)); !r.Cached {
		t.Error("a cached answer needs no probe slot")
	}
}

func TestIPRateTrustProxy(t *testing.T) {
	addr := startTLS(t, []tls.CurveID{tls.X25519MLKEM768})
	h := newOpenServer(t, addr, Config{IPRate: 1, TrustProxy: true}).Handler()
	path := "/api/check?domain=" + addr

	do := func(xff string) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.RemoteAddr = "10.0.0.1:1"
		req.Header.Set("X-Forwarded-For", xff)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if c := do("198.51.100.1"); c != http.StatusOK {
		t.Fatalf("first = %d", c)
	}
	if c := do("198.51.100.1"); c != http.StatusTooManyRequests {
		t.Errorf("same client behind the proxy = %d, want 429", c)
	}
	if c := do("198.51.100.2"); c != http.StatusOK {
		t.Errorf("different client behind the proxy = %d, want 200", c)
	}
}
