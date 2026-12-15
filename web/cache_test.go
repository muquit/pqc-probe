package web

import (
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/muquit/pqc-probe/probe"
)

func TestCacheTTL(t *testing.T) {
	now := time.Now()
	c := newCache(30 * time.Minute)
	c.now = func() time.Time { return now }

	calls := 0
	fn := func() *probe.Result {
		calls++
		return &probe.Result{Domain: "a", Verdict: probe.VerdictPQ}
	}

	if _, cached := c.do("a:443", fn); cached {
		t.Fatal("first call must not be cached")
	}
	r, cached := c.do("a:443", fn)
	if !cached || !r.Cached || calls != 1 {
		t.Fatalf("second call: cached=%v r.Cached=%v calls=%d", cached, r.Cached, calls)
	}

	now = now.Add(31 * time.Minute)
	if _, cached := c.do("a:443", fn); cached || calls != 2 {
		t.Fatalf("after expiry: cached=%v calls=%d", cached, calls)
	}
}

func TestCacheErrorsExpireSooner(t *testing.T) {
	now := time.Now()
	c := newCache(30 * time.Minute)
	c.now = func() time.Time { return now }

	calls := 0
	fn := func() *probe.Result {
		calls++
		return &probe.Result{Verdict: probe.VerdictError, Error: "boom"}
	}
	c.do("a:443", fn)
	now = now.Add(2 * time.Minute)
	c.do("a:443", fn)
	if calls != 2 {
		t.Errorf("calls = %d, want the error to be retried after a minute", calls)
	}
}

func TestCacheSharesInflight(t *testing.T) {
	c := newCache(time.Minute)
	var calls atomic.Int32
	release := make(chan struct{})
	fn := func() *probe.Result {
		calls.Add(1)
		<-release
		return &probe.Result{Verdict: probe.VerdictPQ}
	}

	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.do("a:443", fn)
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Errorf("probe ran %d times, want 1", n)
	}
}

func TestCachePanicDoesNotHangWaiters(t *testing.T) {
	c := newCache(time.Minute)
	func() {
		defer func() { _ = recover() }()
		c.do("a:443", func() *probe.Result { panic("boom") })
	}()
	c.mu.Lock()
	n := len(c.inflight)
	c.mu.Unlock()
	if n != 0 {
		t.Errorf("inflight entries left behind: %d", n)
	}
}

func TestLimiter(t *testing.T) {
	now := time.Now()
	l := newLimiter(6) // one token every 10s, burst 6
	l.now = func() time.Time { return now }

	for i := range 6 {
		if ok, _ := l.allow("a"); !ok {
			t.Fatalf("request %d refused inside the burst", i)
		}
	}
	ok, wait := l.allow("a")
	if ok {
		t.Fatal("request over the burst was allowed")
	}
	if wait <= 0 || wait > 11*time.Second {
		t.Errorf("wait = %v, want about 10s", wait)
	}
	if ok, _ := l.allow("b"); !ok {
		t.Error("a different client must have its own bucket")
	}
	now = now.Add(10 * time.Second)
	if ok, _ := l.allow("a"); !ok {
		t.Error("a token should have refilled")
	}
}

func TestLimiterDisabled(t *testing.T) {
	l := newLimiter(0)
	for range 100 {
		if ok, _ := l.allow("a"); !ok {
			t.Fatal("limiter with rate 0 must allow everything")
		}
	}
}

func TestClientKey(t *testing.T) {
	tests := []struct {
		name       string
		remote     string
		xff        []string
		trustProxy bool
		want       string
	}{
		{"direct", "203.0.113.7:5555", nil, false, "203.0.113.7"},
		{"xff ignored without trust", "203.0.113.7:5555", []string{"198.51.100.1"}, false, "203.0.113.7"},
		{"xff last entry with trust", "10.0.0.1:1", []string{"6.6.6.6, 198.51.100.1"}, true, "198.51.100.1"},
		{"xff across header lines", "10.0.0.1:1", []string{"6.6.6.6", "198.51.100.1"}, true, "198.51.100.1"},
		{"bad xff falls back", "203.0.113.7:5555", []string{"not-an-ip"}, true, "203.0.113.7"},
		{"ipv6 grouped by /64", "[2001:db8:1:2:aaaa::1]:1", nil, false, "2001:db8:1:2::/64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &http.Request{RemoteAddr: tt.remote, Header: http.Header{}}
			for _, v := range tt.xff {
				r.Header.Add("X-Forwarded-For", v)
			}
			if got := clientKey(r, tt.trustProxy); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
