package service

import (
	"context"
	"http_server/internal/model"
	"github.com/stretchr/testify/mock"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id int) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetAll(ctx context.Context) ([]model.User, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type MockCityRepository struct {
	mock.Mock
}

func (m *MockCityRepository) Add(ctx context.Context, city *model.City) error {
	args := m.Called(ctx, city)
	return args.Error(0)
}

func (m *MockCityRepository) GetByUserID(ctx context.Context, userID int) ([]model.City, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.City), args.Error(1)
}

func (m *MockCityRepository) Delete(ctx context.Context, userID, cityID int) error {
	args := m.Called(ctx, userID, cityID)
	return args.Error(0)
}

type MockWeatherHistoryRepository struct {
	mock.Mock
}

func (m *MockWeatherHistoryRepository) Save(ctx context.Context, userID int, city string, temp float64, desc string) error {
	args := m.Called(ctx, userID, city, temp, desc)
	return args.Error(0)
}

func (m *MockWeatherHistoryRepository) GetHistory(ctx context.Context, userID int, city string, limit, offset int) ([]model.WeatherHistory, error) {
	args := m.Called(ctx, userID, city, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.WeatherHistory), args.Error(1)
}

type MockWeatherAPI struct {
	mock.Mock
}

func (m *MockWeatherAPI) GetCurrentWeather(ctx context.Context, lat, lon float64) (WeatherResponse, error) {
	args := m.Called(ctx, lat, lon)
	return args.Get(0).(WeatherResponse), args.Error(1)
}

type MockGeolocationAPI struct {
	mock.Mock
}

func (m *MockGeolocationAPI) GetLatitudeLongitudeByCity(ctx context.Context, city string) (float64, float64, error) {
	args := m.Called(ctx, city)
	return args.Get(0).(float64), args.Get(1).(float64), args.Error(2)
}
