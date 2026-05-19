package service

import (
	"context"
	"http_server/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestCityService_Add(t *testing.T) {
	mockRepo := new(MockCityRepository)
	svc := NewCityService(mockRepo, zap.NewNop())
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockRepo.On("Add", ctx, mock.AnythingOfType("*model.City")).Return(nil).Once()
		city, err := svc.Add(ctx, 1, "Moscow")
		assert.NoError(t, err)
		assert.Equal(t, "Moscow", city.Name)
	})
}

func TestCityService_GetByUserID(t *testing.T) {
	mockRepo := new(MockCityRepository)
	svc := NewCityService(mockRepo, zap.NewNop())
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mockCities := []model.City{{ID: 1, Name: "Moscow"}}
		mockRepo.On("GetByUserID", ctx, 1).Return(mockCities, nil).Once()
		cities, err := svc.GetByUserID(ctx, 1)
		assert.NoError(t, err)
		assert.Equal(t, mockCities, cities)
	})
}
