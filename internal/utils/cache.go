package utils

import (
	"container/list"
	"sync"
)

// BlockCache is an LRU cache for decoded SSTable data blocks.
// Keyed by (fileNumber, blockOffset).
type BlockCache struct {
	mu       sync.Mutex
	capacity int64
	size     int64
	lru      *list.List
	items    map[cacheKey]*list.Element
}

type cacheKey struct {
	fileNum uint64
	offset  uint64
}

type cacheEntry struct {
	key  cacheKey
	data []byte
}

// NewBlockCache creates a BlockCache with the given max capacity in bytes.
func NewBlockCache(capacityBytes int64) *BlockCache {
	return &BlockCache{
		capacity: capacityBytes,
		lru:      list.New(),
		items:    make(map[cacheKey]*list.Element),
	}
}

// Get returns a cached block, or nil if not present.
func (c *BlockCache) Get(fileNum uint64, blockOffset uint64) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := cacheKey{fileNum, blockOffset}
	if elem, ok := c.items[key]; ok {
		c.lru.MoveToFront(elem)
		return elem.Value.(*cacheEntry).data
	}
	return nil
}

// Insert adds a block to the cache, potentially evicting the LRU entry.
func (c *BlockCache) Insert(fileNum uint64, blockOffset uint64, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := cacheKey{fileNum, blockOffset}
	if elem, ok := c.items[key]; ok {
		old := elem.Value.(*cacheEntry)
		c.size += int64(len(data)) - int64(len(old.data))
		old.data = data
		c.lru.MoveToFront(elem)
	} else {
		c.items[key] = c.lru.PushFront(&cacheEntry{key, data})
		c.size += int64(len(data))
	}
	for c.capacity > 0 && c.size > c.capacity && c.lru.Len() > 0 {
		elem := c.lru.Back()
		if elem != nil {
			ent := elem.Value.(*cacheEntry)
			c.size -= int64(len(ent.data))
			delete(c.items, ent.key)
			c.lru.Remove(elem)
		}
	}
}
