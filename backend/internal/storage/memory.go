// Package storage provides the in-memory TTL cache used to avoid hammering
// the MEXC API.
package storage

import (
	"sync"
	"time"
)

// Cache is the minimal cache contract used across the app.
type Cache interface {
	Get(key string) (any, bool)
	Set(key string, value any, ttl time.Duration)
}

type item struct {
	value     any
	expiresAt time.Time
}

// MemoryCache is a thread-safe TTL cache with lazy expiration.
type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]item
	now   func() time.Time
}

var _ Cache = (*MemoryCache)(nil)

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{items: make(map[string]item), now: time.Now}
}

func (c *MemoryCache) Get(key string) (any, bool) {
	c.mu.RLock()
	it, ok := c.items[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if c.now().After(it.expiresAt) {
		c.mu.Lock()
		// Re-check under the write lock before deleting.
		if cur, stillThere := c.items[key]; stillThere && c.now().After(cur.expiresAt) {
			delete(c.items, key)
		}
		c.mu.Unlock()
		return nil, false
	}
	return it.value, true
}

func (c *MemoryCache) Set(key string, value any, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.items) > 4096 {
		c.purgeExpiredLocked()
	}
	c.items[key] = item{value: value, expiresAt: c.now().Add(ttl)}
}

func (c *MemoryCache) purgeExpiredLocked() {
	now := c.now()
	for k, it := range c.items {
		if now.After(it.expiresAt) {
			delete(c.items, k)
		}
	}
}
