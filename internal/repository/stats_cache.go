package repository

import (
	"sync"

	"mini-crm-api/internal/model"
)

type stageCountCache struct {
	mu      sync.Mutex
	entries map[string][]model.StageCount
}

func newStageCountCache() *stageCountCache {
	return &stageCountCache{entries: map[string][]model.StageCount{}}
}

func (c *stageCountCache) get(key string) ([]model.StageCount, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	counts, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	return model.CloneStageCounts(counts), true
}

func (c *stageCountCache) set(key string, counts []model.StageCount) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = model.CloneStageCounts(counts)
}
