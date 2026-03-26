package utils

// BlockCache is an LRU cache for decoded SSTable data blocks.
// Keyed by (fileNumber, blockOffset).
type BlockCache struct {
	// TODO: implement LRU eviction with configurable capacity
}

// NewBlockCache creates a BlockCache with the given max capacity in bytes.
func NewBlockCache(capacityBytes int64) *BlockCache {
	panic("not implemented")
}

// Get returns a cached block, or nil if not present.
func (c *BlockCache) Get(fileNum uint64, blockOffset uint64) []byte {
	panic("not implemented")
}

// Insert adds a block to the cache, potentially evicting the LRU entry.
func (c *BlockCache) Insert(fileNum uint64, blockOffset uint64, data []byte) {
	panic("not implemented")
}
