package repository

import (
	"sync"

	"mini-crm-api/internal/model"
)

type stageCountCache struct {
	mu      sync.RWMutex
	entries map[string][]model.StageCount
}

func (c *stageCountCache) get(key string) ([]model.StageCount, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	counts, ok := c.entries[key]
	return counts, ok
}

func (c *stageCountCache) set(key string, counts []model.StageCount) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = counts
}
