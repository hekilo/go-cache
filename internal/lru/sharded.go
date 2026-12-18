package lru

import (
	"context"
	"hash/fnv"
	"time"
)

type ShardedCache struct {
	shards     []*Cache
	shardCount int
}

func NewShardedCache(shardCount, totalCapacity int) *ShardedCache {
	if shardCount <= 0 {
		shardCount = 1
	}

	if totalCapacity < 0 {
		totalCapacity = 0
	}

	cap := totalCapacity / shardCount
	rem := totalCapacity % shardCount

	shards := make([]*Cache, shardCount)

	for ind := range shards {
		if rem > 0 {
			shards[ind] = NewCache(cap+1)
			rem--
		} else {
			shards[ind] = NewCache(cap)
		}
	}

	shardedCache := ShardedCache{
		shards:     shards,
		shardCount: shardCount,
	}

	return &shardedCache
}

func (shardedCache *ShardedCache) getShard(key string) *Cache {
	if shardedCache.shardCount == 1 {
		return shardedCache.shards[0]
	}
	
	h := fnv.New32a()

	h.Write([]byte(key))
	hashCode := h.Sum32()

	i := hashCode % uint32(shardedCache.shardCount)
	return shardedCache.shards[i]
}

func (shardedCache *ShardedCache) Get(key string) (any, bool) {
	shard := shardedCache.getShard(key)
	return shard.Get(key)
}

func (shardedCache *ShardedCache) Delete(key string) {
	shard := shardedCache.getShard(key)
	shard.Delete(key)
}

func (shardedCache *ShardedCache) Set(key string, value any, ttl time.Duration) {
	shard := shardedCache.getShard(key)
	shard.Set(key, value, ttl)
}

func (shardedCache *ShardedCache) StartClearTimer(ctx context.Context, interval time.Duration) {
	for _, shard := range shardedCache.shards {
		shard.StartClearTimer(ctx, interval)
	}
}
