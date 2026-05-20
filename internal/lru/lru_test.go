package lru

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestCache_Concurrency(t *testing.T) {
	t.Parallel()

	t.Run("RaceCondition", func(t *testing.T) {
		const (
			capacity    = 10
			goroutines  = 100
			opsPerGo    = 500
			keyRangeMax = 20
		)

		cache := NewCache(capacity)
		var wg sync.WaitGroup

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()

				for j := 0; j < opsPerGo; j++ {
					key := fmt.Sprintf("key_%d", j%keyRangeMax)

					switch j % 4 {
					case 0:
						cache.Set(key, workerID, 0)
					case 1:
						cache.Set(key, workerID, 1*time.Millisecond)
					case 2:
						_, _ = cache.Get(key)
					case 3:
						cache.Delete(key)
					}
				}
			}(i)
		}
		wg.Wait()
	})

	t.Run("CapacityEnforcement", func(t *testing.T) {
		const (
			capacity   = 50
			goroutines = 40
			opsPerGo   = 1000
		)

		cache := NewCache(capacity)
		var wg sync.WaitGroup

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for j := 0; j < opsPerGo; j++ {
					key := fmt.Sprintf("w_%d_k_%d", workerID, j)
					cache.Set(key, j, 0)
				}
			}(i)
		}
		wg.Wait()

		cache.mu.Lock()
		defer cache.mu.Unlock()

		if len(cache.items) > capacity {
			t.Errorf("Размер мапы (%d) превысил емкость кеша (%d)", len(cache.items), capacity)
		}

		if cache.list.Len() != len(cache.items) {
			t.Errorf("Рассинхронизация: длина списка (%d) не равна размеру мапы (%d)", cache.list.Len(), len(cache.items))
		}
	})

	t.Run("ExpiredTTLCleanup", func(t *testing.T) {
		const (
			capacity   = 100
			goroutines = 50
		)

		cache := NewCache(capacity)

		for i := 0; i < capacity; i++ {
			cache.Set(fmt.Sprintf("key_%d", i), i, 1*time.Millisecond)
		}

		time.Sleep(5 * time.Millisecond)

		var wg sync.WaitGroup
		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < capacity; j++ {
					key := fmt.Sprintf("key_%d", j)
					val, found := cache.Get(key)
					if found {
						t.Errorf("Элемент %s не должен был быть найден, получен: %v", key, val)
					}
				}
			}()
		}
		wg.Wait()

		if cache.list.Len() != 0 || len(cache.items) != 0 {
			t.Errorf("Кеш не очистился после параллельного чтения протухших элементов. Список: %d, Мапа: %d", cache.list.Len(), len(cache.items))
		}
	})
}

func TestCache_ClearExpiredWithTimer(t *testing.T) {
	t.Parallel()

	t.Run("TimerEviction", func(t *testing.T) {
		cache := NewCache(10)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		cache.StartClearTimer(ctx, 5*time.Millisecond)

		cache.Set("expired_key", "value1", 2*time.Millisecond)
		cache.Set("permanent_key", "value2", 0)

		time.Sleep(15 * time.Millisecond)

		cache.mu.Lock()
		_, expiredExists := cache.items["expired_key"]
		_, permanentExists := cache.items["permanent_key"]
		listLen := cache.list.Len()
		mapLen := len(cache.items)
		cache.mu.Unlock()

		if expiredExists {
			t.Error("Фоновый очиститель пропустил протухший элемент")
		}
		if !permanentExists {
			t.Error("Фоновый очиститель ошибочно удалил элемент без TTL")
		}
		if listLen != mapLen {
			t.Errorf("Размеры структуры разъехались: список = %d, мапа = %d", listLen, mapLen)
		}
	})

	t.Run("ConcurrentTimerAndSet", func(t *testing.T) {
		cache := NewCache(100)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		cache.StartClearTimer(ctx, 1*time.Millisecond)

		var wg sync.WaitGroup
		const goroutines = 10
		const ops = 100

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for j := 0; j < ops; j++ {
					key := fmt.Sprintf("w_%d_k_%d", workerID, j)
					ttl := time.Duration(j%3) * time.Millisecond
					cache.Set(key, j, ttl)

					if j%5 == 0 {
						_, _ = cache.Get(key)
					}
				}
			}(i)
		}

		wg.Wait()
		time.Sleep(10 * time.Millisecond)

		cache.mu.Lock()
		listLen := cache.list.Len()
		mapLen := len(cache.items)
		cache.mu.Unlock()

		if listLen != mapLen {
			t.Errorf("Конкурентная работа таймера нарушила консистентность: список = %d, мапа = %d", listLen, mapLen)
		}
	})
}
