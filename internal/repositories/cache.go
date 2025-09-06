package repositories

import (
	"cache/internal/repositories/models"
	"sync"
)

type CacheRepository interface {
	Get(key string) (models.Cache, error)
	Set(cache models.Cache) error
}

type cacheRepository struct {
	mu    sync.Mutex
	store *map[string]models.Cache
}

func NewCacheRepository() *cacheRepository {
	newStore := make(map[string]models.Cache)

	newStorage := &cacheRepository{
		store: &newStore,
	}

	return newStorage
}

func (s *cacheRepository) Get(key string) (models.Cache, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cache, exists := (*s.store)[key]
	if !exists {
		return models.Cache{}, ErrKeyNotFound
	}

	return cache, nil
}

func (s *cacheRepository) Set(cache models.Cache) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	(*s.store)[cache.Key] = cache

	return nil
}
