package service

import (
	"context"
	"http_server/internal/model"
)

type CityService struct {
	repo CityRepository
}

func NewCityService(repo CityRepository) *CityService {
	return &CityService{repo: repo}
}

func (s *CityService) Add(ctx context.Context, userID int, name string) (*model.City, error) {
	city := &model.City{
		UserID: userID,
		Name:   name,
	}
	if err := s.repo.Add(ctx, city); err != nil {
		return nil, err
	}
	return city, nil
}

func (s *CityService) GetByUserID(ctx context.Context, userID int) ([]model.City, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *CityService) Delete(ctx context.Context, userID, cityID int) error {
	return s.repo.Delete(ctx, userID, cityID)
}
