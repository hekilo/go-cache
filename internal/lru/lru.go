package lru

import (
	"context"
	"sync"
	"time"
)

type Cache struct {
	mu       sync.Mutex
	capacity int
	items    map[string]*Node
	list     *List
}

func NewCache(capacity int) *Cache {
	return &Cache{
		capacity: capacity,
		items:    make(map[string]*Node),
		list:     NewList(),
	}
}

func (c *Cache) Set(key string, value any, ttl time.Duration) {
	if c.capacity <= 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	var expiration int64
	if ttl > 0 {
		expiration = time.Now().Add(ttl).UnixNano()
	}

	if node, exists := c.items[key]; exists {
		c.list.MoveToFront(node)
		node.Value = value
		node.Expiration = expiration
		return
	}

	if c.list.Len() >= c.capacity {
		del := c.list.RemoveTail()
		if del != nil {
			delete(c.items, del.Key)
		}
	}

	newNode := &Node{
		Key:        key,
		Value:      value,
		Expiration: expiration,
	}

	c.items[key] = newNode
	c.list.PushFront(newNode)
}

func (c *Cache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if node, exists := c.items[key]; exists {
		if node.Expiration > 0 && time.Now().UnixNano() > node.Expiration {
			c.list.Remove(node)
			delete(c.items, key)
			return nil, false
		}

		c.list.MoveToFront(node)
		return node.Value, true
	}

	return nil, false
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if node, exists := c.items[key]; exists {
		c.list.Remove(node)
		delete(c.items, key)
	}
}

func (c *Cache) clearExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now().UnixNano()
	for _, node := range c.items {
		if node.Expiration > 0 && node.Expiration < now {
			delete(c.items, node.Key)
			c.list.Remove(node)
		}
	}
}

func (c *Cache) StartClearTimer(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}
	
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.clearExpired()
			case <-ctx.Done():
				return
			}
		}
	}()
}
