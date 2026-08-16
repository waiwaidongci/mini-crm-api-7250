package repository

import (
	"sync"
	"testing"

	"mini-crm-api/internal/model"
)

func TestStageCountCacheConcurrentAccess(t *testing.T) {
	cache := &stageCountCache{entries: map[string][]model.StageCount{}}
	const workers = 24

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			key := "all"
			for j := 0; j < 100; j++ {
				counts, ok := cache.get(key)
				if !ok {
					counts = []model.StageCount{{StageID: int64(i), Count: int64(j)}}
					cache.set(key, counts)
				}
				_, _ = cache.get(key)
			}
		}(i)
	}
	wg.Wait()
}
