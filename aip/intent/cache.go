package intent

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

// Cache 意图识别多级缓存
type Cache struct {
	results *ttlCache[*Intent]
	spans   *ttlCache[[]float64]
}

// NewCache 创建缓存实例
func NewCache(resultTTL, spanTTL time.Duration, maxSize int) *Cache {
	return &Cache{
		results: newTTLCache[*Intent](resultTTL, maxSize),
		spans:   newTTLCache[[]float64](spanTTL, maxSize*10),
	}
}

func (c *Cache) GetResult(query string) (*Intent, bool) {
	return c.results.Get(hashKey(query))
}

func (c *Cache) SetResult(query string, intent *Intent) {
	c.results.Set(hashKey(query), intent)
}

func (c *Cache) GetSpanVec(span string) ([]float64, bool) {
	return c.spans.Get(hashKey(span))
}

func (c *Cache) SetSpanVec(span string, vec []float64) {
	c.spans.Set(hashKey(span), vec)
}

func hashKey(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:16])
}

// ttlCache 简单 TTL 缓存（线程安全）
type ttlCache[V any] struct {
	mu      sync.RWMutex
	items   map[string]cacheEntry[V]
	ttl     time.Duration
	maxSize int
}

type cacheEntry[V any] struct {
	value     V
	expiresAt time.Time
}

func newTTLCache[V any](ttl time.Duration, maxSize int) *ttlCache[V] {
	return &ttlCache[V]{
		items:   make(map[string]cacheEntry[V]),
		ttl:     ttl,
		maxSize: maxSize,
	}
}

func (c *ttlCache[V]) Get(key string) (V, bool) {
	c.mu.RLock()
	entry, ok := c.items[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		var zero V
		return zero, false
	}
	return entry.value, true
}

func (c *ttlCache[V]) Set(key string, value V) {
	c.mu.Lock()
	if len(c.items) >= c.maxSize {
		c.evictExpired()
	}
	c.items[key] = cacheEntry[V]{value: value, expiresAt: time.Now().Add(c.ttl)}
	c.mu.Unlock()
}

func (c *ttlCache[V]) evictExpired() {
	now := time.Now()
	for k, v := range c.items {
		if now.After(v.expiresAt) {
			delete(c.items, k)
		}
	}
}
