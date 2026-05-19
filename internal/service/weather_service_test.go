package service

import (
	"context"
	"http_server/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWeatherService_GetUserWeather(t *testing.T) {
	mockUserRepo := new(MockUserRepository)
	mockCityRepo := new(MockCityRepository)
	mockHistoryRepo := new(MockWeatherHistoryRepository)
	mockWeatherAPI := new(MockWeatherAPI)
	mockGeoAPI := new(MockGeolocationAPI)

	svc := NewWeatherService(mockUserRepo, mockCityRepo, mockHistoryRepo, mockWeatherAPI, mockGeoAPI, zap.NewNop())
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		userID := 1
		mockUserRepo.On("GetByID", ctx, userID).Return(&model.User{ID: userID}, nil).Once()
		mockCityRepo.On("GetByUserID", ctx, userID).Return([]model.City{{Name: "Moscow"}}, nil).Once()

		mockGeoAPI.On("GetLatitudeLongitudeByCity", ctx, "Moscow").Return(55.75, 37.61, nil).Once()
		mockWeatherAPI.On("GetCurrentWeather", ctx, 55.75, 37.61).Return(WeatherResponse{Temperature: 20, WeatherCode: 0}, nil).Once()
		mockHistoryRepo.On("Save", ctx, userID, "Moscow", 20.0, "Ясно").Return(nil).Once()

		results, err := svc.GetUserWeather(ctx, userID)
		assert.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "Moscow", results[0].City)
		assert.Equal(t, 20.0, results[0].Temperature)
	})

	t.Run("user not found", func(t *testing.T) {
		mockUserRepo.On("GetByID", ctx, 999).Return(nil, nil).Once()
		results, err := svc.GetUserWeather(ctx, 999)
		assert.Error(t, err)
		assert.Nil(t, results)
	})
}
