package web

import (
	"sync"
	"time"

	"github.com/muquit/pqc-probe/probe"
)

const (
	maxCacheEntries = 10000
	errorCacheTTL   = time.Minute // failures are retried sooner than successes
)

// cache is the per-domain rate limit. A repeat check inside the window gets
// the stored result instead of a new probe. Concurrent checks of the same
// key share one probe.
type cache struct {
	mu       sync.Mutex
	ttl      time.Duration
	now      func() time.Time
	entries  map[string]entry
	inflight map[string]*call
}

type entry struct {
	res     probe.Result
	expires time.Time
}

type call struct {
	done chan struct{}
	res  probe.Result
}

func newCache(ttl time.Duration) *cache {
	return &cache{
		ttl:      ttl,
		now:      time.Now,
		entries:  make(map[string]entry),
		inflight: make(map[string]*call),
	}
}

// get returns a live cached result marked Cached.
func (c *cache) get(key string) (probe.Result, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.getLocked(key)
}

func (c *cache) getLocked(key string) (probe.Result, bool) {
	cachedEntry, ok := c.entries[key]
	if !ok {
		return probe.Result{}, false
	}
	if !c.now().Before(cachedEntry.expires) {
		delete(c.entries, key)
		return probe.Result{}, false
	}
	result := cachedEntry.res
	result.Cached = true
	return result, true
}

// do returns the cached result for key, or runs fn and stores its result.
// The bool reports whether the result came from the cache.
func (c *cache) do(key string, fn func() *probe.Result) (probe.Result, bool) {
	c.mu.Lock()
	if r, ok := c.getLocked(key); ok {
		c.mu.Unlock()
		return r, true
	}
	if cl, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-cl.done
		return cl.res, false
	}
	cl := &call{
		done: make(chan struct{}),
		res:  probe.Result{Verdict: probe.VerdictError, Error: "internal error", CheckedAt: c.now().UTC()},
	}
	c.inflight[key] = cl
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.inflight, key)
		c.mu.Unlock()
		close(cl.done)
	}()

	if r := fn(); r != nil {
		cl.res = *r
	}
	c.put(key, cl.res)
	return cl.res, false
}

func (c *cache) put(key string, r probe.Result) {
	ttl := c.ttl
	if r.Verdict == probe.VerdictError && ttl > errorCacheTTL {
		ttl = errorCacheTTL
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= maxCacheEntries {
		c.evictLocked()
	}
	c.entries[key] = entry{res: r, expires: c.now().Add(ttl)}
}

// evictLocked drops expired entries, and one arbitrary entry if the cache
// is still full, so memory stays bounded.
func (c *cache) evictLocked() {
	now := c.now()
	for k, e := range c.entries {
		if !now.Before(e.expires) {
			delete(c.entries, k)
		}
	}
	if len(c.entries) < maxCacheEntries {
		return
	}
	for k := range c.entries {
		delete(c.entries, k)
		return
	}
}
