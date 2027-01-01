package ytdlp

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	probeCacheTTL        = 15 * time.Minute
	probeCacheMaxEntries = 8
)

type probeCacheEntry struct {
	data      []byte
	fetchedAt time.Time
}

type probeCache struct {
	mu      sync.Mutex
	entries map[string]probeCacheEntry
	order   []string
}

func newProbeCache() *probeCache {
	return &probeCache{
		entries: make(map[string]probeCacheEntry),
	}
}

func (c *probeCache) store(rawURL string, data []byte, now time.Time) {
	key := strings.TrimSpace(rawURL)
	if key == "" || len(data) == 0 {
		return
	}
	copied := make([]byte, len(data))
	copy(copied, data)

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]probeCacheEntry)
	}
	if _, exists := c.entries[key]; exists {
		c.removeOrderLocked(key)
	}
	c.entries[key] = probeCacheEntry{
		data:      copied,
		fetchedAt: now,
	}
	c.order = append(c.order, key)
	for len(c.order) > probeCacheMaxEntries {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, oldest)
	}
}

func (c *probeCache) removeOrderLocked(key string) {
	for i, existing := range c.order {
		if existing == key {
			c.order = append(c.order[:i], c.order[i+1:]...)
			return
		}
	}
}

func (c *probeCache) get(rawURL string, now time.Time) ([]byte, bool) {
	key := strings.TrimSpace(rawURL)
	if key == "" {
		return nil, false
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if now.Sub(entry.fetchedAt) > probeCacheTTL {
		delete(c.entries, key)
		c.removeOrderLocked(key)
		return nil, false
	}
	if len(entry.data) == 0 {
		return nil, false
	}
	copied := make([]byte, len(entry.data))
	copy(copied, entry.data)
	return copied, true
}

func (c *probeCache) writeTempFile(rawURL string, now time.Time) (string, func(), bool) {
	key := strings.TrimSpace(rawURL)
	if key == "" {
		return "", nil, false
	}

	c.mu.Lock()
	entry, ok := c.entries[key]
	if ok && now.Sub(entry.fetchedAt) > probeCacheTTL {
		delete(c.entries, key)
		c.removeOrderLocked(key)
		ok = false
	}
	data := entry.data
	c.mu.Unlock()

	if !ok || len(data) == 0 {
		return "", nil, false
	}

	f, err := os.CreateTemp("", "dlbits-info-*.json")
	if err != nil {
		return "", nil, false
	}
	path := f.Name()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", nil, false
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", nil, false
	}
	return path, func() { _ = os.Remove(path) }, true
}

func probeCacheKey(rawURL, cookies, proxy, userAgent string) string {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return ""
	}
	c := strings.TrimSpace(cookies)
	p := strings.TrimSpace(proxy)
	ua := strings.TrimSpace(userAgent)
	if c == "" && p == "" && ua == "" {
		return trimmed
	}
	h := sha256.New()
	_, _ = h.Write([]byte(trimmed))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(c))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(p))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(ua))
	return trimmed + "\x00" + hex.EncodeToString(h.Sum(nil))
}

func (r *Runner) cachedProbeJSON(rawURL, cookies, proxy, userAgent string) ([]byte, bool) {
	if r.probeCache == nil {
		return nil, false
	}
	return r.probeCache.get(probeCacheKey(rawURL, cookies, proxy, userAgent), time.Now())
}

func (r *Runner) cacheProbeJSON(rawURL, cookies, proxy, userAgent string, data []byte) {
	if r.probeCache == nil {
		return
	}
	r.probeCache.store(probeCacheKey(rawURL, cookies, proxy, userAgent), data, time.Now())
}

func (r *Runner) writeProbeInfoFile(rawURL, cookies, proxy, userAgent string) (string, func(), bool) {
	if r.probeCache == nil {
		return "", nil, false
	}
	return r.probeCache.writeTempFile(probeCacheKey(rawURL, cookies, proxy, userAgent), time.Now())
}
