package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	stored   map[string]cacheEntry
	mu       sync.RWMutex
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	nCache := &Cache{
		stored:   map[string]cacheEntry{},
		interval: interval,
	}
	go nCache.reapLoop()
	return nCache
}

func (c *Cache) Add(key string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.stored[key] = cacheEntry{
		createdAt: time.Now(),
		val:       data,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	data, ok := c.stored[key]
	if !ok {
		return nil, false
	}
	return data.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		c.mu.Lock()
		for key, storedCache := range c.stored {
			if time.Since(storedCache.createdAt) > c.interval {
				delete(c.stored, key)
			}
		}
		c.mu.Unlock()
	}
}
