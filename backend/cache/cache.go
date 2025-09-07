package cache

import "sync"

type Cache struct {
	mu   sync.RWMutex
	byID map[string][]byte
}

func New() *Cache {
	return &Cache{byID: make(map[string][]byte)}
}

func (c *Cache) Set(id string, b []byte) {
	c.mu.Lock()
	c.byID[id] = b
	c.mu.Unlock()
}

func (c *Cache) Get(id string) ([]byte, bool) {
	c.mu.RLock()
	b, ok := c.byID[id]
	c.mu.RUnlock()
	return b, ok
}

func (c *Cache) BulkSet(m map[string][]byte) {
	c.mu.Lock()
	for k, v := range m {
		c.byID[k] = v
	}
	c.mu.Unlock()
}
