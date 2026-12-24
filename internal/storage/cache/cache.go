package cache

import (
	"sync"
	"sync/atomic"
	"time"
)

type Cache struct {
	mu       sync.RWMutex
	data     map[string]cacheEntry
	maxSize  int
	hits     int64
	misses   int64
	evictions int64
}

type cacheEntry struct {
	Value      interface{}
	Expiration time.Time
}

func NewCache(maxSize int) *Cache {
	c := &Cache{
		data:    make(map[string]cacheEntry),
		maxSize: maxSize,
	}
	
	go c.cleanupLoop()
	
	return c
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	entry, ok := c.data[key]
	c.mu.RUnlock()

	if !ok {
		atomic.AddInt64(&c.misses, 1)
		return nil, false
	}

	if !entry.Expiration.IsZero() && time.Now().After(entry.Expiration) {
		c.mu.Lock()
		delete(c.data, key)
		c.mu.Unlock()
		atomic.AddInt64(&c.misses, 1)
		return nil, false
	}

	atomic.AddInt64(&c.hits, 1)
	return entry.Value, true
}

func (c *Cache) Set(key string, value interface{}) {
	c.SetWithTTL(key, value, 0)
}

func (c *Cache) SetWithTTL(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.data) >= c.maxSize {
		c.evict()
	}

	expiration := time.Time{}
	if ttl > 0 {
		expiration = time.Now().Add(ttl)
	}

	c.data[key] = cacheEntry{
		Value:      value,
		Expiration: expiration,
	}
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = make(map[string]cacheEntry)
}

func (c *Cache) evict() {
	atomic.AddInt64(&c.evictions, 1)
	
	for key := range c.data {
		delete(c.data, key)
		break
	}
}

func (c *Cache) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, entry := range c.data {
			if !entry.Expiration.IsZero() && now.After(entry.Expiration) {
				delete(c.data, key)
			}
		}
		c.mu.Unlock()
	}
}

func (c *Cache) Stats() (hits, misses, evictions int64) {
	hits = atomic.LoadInt64(&c.hits)
	misses = atomic.LoadInt64(&c.misses)
	evictions = atomic.LoadInt64(&c.evictions)
	return
}

func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}
