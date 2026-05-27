package service

import (
	"context"
	"http_server/internal/model"
	"go.uber.org/zap"
)

type CityServiceImpl struct {
	repo   CityRepository
	logger *zap.Logger
}

func NewCityService(repo CityRepository, logger *zap.Logger) *CityServiceImpl {
	return &CityServiceImpl{
		repo:   repo,
		logger: logger,
	}
}

func (s *CityServiceImpl) Add(ctx context.Context, userID int, name string) (*model.City, error) {
	city := &model.City{
		UserID: userID,
		Name:   name,
	}
	if err := s.repo.Add(ctx, city); err != nil {
		s.logger.Error("failed to add city", zap.Int("user_id", userID), zap.String("city", name), zap.Error(err))
		return nil, err
	}
	return city, nil
}

func (s *CityServiceImpl) GetByUserID(ctx context.Context, userID int) ([]model.City, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *CityServiceImpl) Delete(ctx context.Context, userID, cityID int) error {
	return s.repo.Delete(ctx, userID, cityID)
}
