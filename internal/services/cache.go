package services

import (
	"cache/internal/repositories"
	"cache/internal/repositories/models"
)

type CacheService interface {
	GetCache(key string) (models.Cache, error)
	SetCache(cache models.Cache) error
}

type cacheService struct {
	cacheRepository repositories.CacheRepository
}

func NewCacheService(cacheRepository repositories.CacheRepository) CacheService {
	return &cacheService{cacheRepository: cacheRepository}
}

func (s *cacheService) GetCache(key string) (models.Cache, error) {
	return s.cacheRepository.Get(key)
}

func (s *cacheService) SetCache(cache models.Cache) error {
	return s.cacheRepository.Set(cache)
}
