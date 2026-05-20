package lru_test

import (
	"math/rand/v2"
	"strconv"
	"testing"
	"time"

	"github.com/vlad/go-cache/internal/lru"
)

func BenchmarkCache_Set(b *testing.B) {
	cache := lru.NewCache(1000)

	keys := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		keys[i] = strconv.Itoa(i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Set(keys[i], i, time.Duration(i%1000)*10*time.Millisecond)
	}
}

func BenchmarkCache_Get(b *testing.B) {
	cache := lru.NewCache(1000)

	const cacheSize = 1000
	keys := make([]string, cacheSize)
	for i := range cacheSize {
		key := strconv.Itoa(i)
		keys[i] = key
		cache.Set(key, i, time.Duration(i)*10*time.Millisecond)
	}

	pcg := rand.NewPCG(42, 1337)
	r := rand.New(pcg)

	for b.Loop() {
		keyNum := r.IntN(cacheSize)
		key := keys[keyNum]

		_, _ = cache.Get(key)
	}
}

func BenchmarkCache_GetParallel(b *testing.B) {
	cache := lru.NewCache(1000)

	const cacheSize = 1000
	keys := make([]string, cacheSize)
	for i := range cacheSize {
		key := strconv.Itoa(i)
		keys[i] = key
		cache.Set(key, i, time.Duration(i)*10*time.Millisecond)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		pcg := rand.NewPCG(uint64(time.Now().UnixNano()), 42)
		r := rand.New(pcg)

		for pb.Next() {
			keyNum := r.IntN(cacheSize)
			key := keys[keyNum]

			_, _ = cache.Get(key)
		}
	})
}
