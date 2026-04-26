package service

import (
	"context"
	"http_server/internal/domain"
)

type CityService struct {
	repo domain.CityRepository
}

func NewCityService(repo domain.CityRepository) *CityService {
	return &CityService{repo: repo}
}

func (s *CityService) Add(ctx context.Context, city *domain.City) error {
	return s.repo.Add(ctx, city)
}

func (s *CityService) GetByUserID(ctx context.Context, userID int) ([]domain.City, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *CityService) Delete(ctx context.Context, userID, cityID int) error {
	return s.repo.Delete(ctx, userID, cityID)
}
