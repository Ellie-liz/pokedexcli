package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	CacheEntries map[string]CacheEntry
	Mutex			 sync.Mutex
	Interval 	 time.Duration
}

type CacheEntry struct {
	CreatedAt time.Time
	Val 	  []byte
}

func NewCache(interval time.Duration) *Cache {
	entries := make(map[string]CacheEntry)
	var mu sync.Mutex

	newCache_ptr := &Cache{
		CacheEntries: entries,
		Mutex: mu,
		Interval: interval,
	}

	go reapLoop(newCache_ptr)
	return newCache_ptr
}

func (c *Cache) Add(k string, v []byte) {
	c.Mutex.Lock()
	defer c.Mutex.Unlock()

	now := time.Now()
	entry := CacheEntry{
		CreatedAt: now,
		Val: v,
	}
	c.CacheEntries[k] = entry
}

func (c *Cache) Get(k string) ([]byte, bool) {
	c.Mutex.Lock()
	defer c.Mutex.Unlock()

	entry, ok := c.CacheEntries[k]
	return entry.Val, ok
}

func reapLoop(c *Cache) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for range ticker.C{
		c.Mutex.Lock()
		
		for url, entry := range c.CacheEntries {
			time_passed := time.Since(entry.CreatedAt)
			if time_passed > c.Interval {
				delete(c.CacheEntries, url)
			}
		}
		c.Mutex.Unlock()
	}
}