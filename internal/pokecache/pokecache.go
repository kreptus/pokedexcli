package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	Data	map[string]CacheEntry
	mu		sync.Mutex
}

type CacheEntry struct {
	createdAt	time.Time
	val			[]byte
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, entry := range c.Data {
			if interval < now.Sub(entry.createdAt) {
				delete(c.Data, key)
			}
		}
		c.mu.Unlock()
	}
}


func NewCache(interval time.Duration) *Cache {
	cache :=  &Cache{
		Data: make(map[string]CacheEntry),
	}
	go cache.reapLoop(interval)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	c.Data[key] = CacheEntry{
		val: val,
		createdAt: now,
	}

}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.Data[key]
	return entry.val, ok
}



