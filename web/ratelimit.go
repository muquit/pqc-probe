package web

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// limiter is a per-client token bucket. perMinute is both the refill rate
// and the burst size. A perMinute of 0 or less disables limiting.
type limiter struct {
	mu        sync.Mutex
	perMinute int
	now       func() time.Time
	buckets   map[string]*bucket
	lastSweep time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newLimiter(perMinute int) *limiter {
	return &limiter{perMinute: perMinute, now: time.Now, buckets: make(map[string]*bucket)}
}

// allow takes one token for key. When it is refused, the duration says how
// long until a token is available.
func (l *limiter) allow(key string) (bool, time.Duration) {
	if l.perMinute <= 0 {
		return true, 0
	}
	rate := float64(l.perMinute) / 60 // tokens per second
	burst := float64(l.perMinute)

	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweepLocked(now)

	clientBucket, ok := l.buckets[key]
	if !ok {
		clientBucket = &bucket{tokens: burst, last: now}
		l.buckets[key] = clientBucket
	}
	clientBucket.tokens = min(burst, clientBucket.tokens+now.Sub(clientBucket.last).Seconds()*rate)
	clientBucket.last = now
	if clientBucket.tokens >= 1 {
		clientBucket.tokens--
		return true, 0
	}
	wait := time.Duration((1 - clientBucket.tokens) / rate * float64(time.Second))
	return false, wait
}

// sweepLocked forgets clients that have been idle long enough to have a
// full bucket again.
func (l *limiter) sweepLocked(now time.Time) {
	if now.Sub(l.lastSweep) < time.Minute {
		return
	}
	l.lastSweep = now
	for k, b := range l.buckets {
		if now.Sub(b.last) > 10*time.Minute {
			delete(l.buckets, k)
		}
	}
}

// clientKey identifies the caller for rate limiting. X-Forwarded-For is
// honored only when trustProxy is set, and then the last entry is used: it
// is the one the trusted proxy appended, while earlier entries are supplied
// by the client. IPv6 clients are grouped by /64.
func clientKey(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := strings.Join(r.Header.Values("X-Forwarded-For"), ","); xff != "" {
			parts := strings.Split(xff, ",")
			last := strings.TrimSpace(parts[len(parts)-1])
			if ip, err := netip.ParseAddr(last); err == nil {
				return limitKey(ip)
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return limitKey(ip)
	}
	return host
}

func limitKey(ip netip.Addr) string {
	ip = ip.Unmap().WithZone("")
	if ip.Is6() {
		if p, err := ip.Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip.String()
}
