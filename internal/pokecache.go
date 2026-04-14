package internal

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt 	time.Time
	val 		[]byte
}

type Cache struct {
	entry map[string]cacheEntry
	interval time.Duration
	mu sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	new := Cache {
		entry: make(map[string]cacheEntry),
		interval: interval,
		mu: sync.Mutex{},
	}

	go new.reapLoop()

	return &new
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entry[key] = cacheEntry{
		createdAt: time.Now(),
		val: val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock() 
	defer c.mu.Unlock()

	entry, ok := c.entry[key]
	if !ok {
		return nil, false
	}

	return entry.val, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		c.mu.Lock()
		for key, entry := range c.entry {
			if time.Since(entry.createdAt) > c.interval {
				delete(c.entry, key)
			}
		}
		c.mu.Unlock()
	}
}

