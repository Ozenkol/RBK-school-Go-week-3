package service

import (
	"context"
	"fmt"
	"http_server/internal/model"
	"sync"
	"go.uber.org/zap"
)

type WeatherAPI interface {
	GetCurrentWeather(ctx context.Context, lat, lon float64) (WeatherResponse, error)
}

type GeolocationAPI interface {
	GetLatitudeLongitudeByCity(ctx context.Context, city string) (float64, float64, error)
}

type WeatherResponse struct {
	Temperature float64 `json:"temperature"`
	WeatherCode int     `json:"weather_code"`
}

type WeatherServiceImpl struct {
	userRepo    UserRepository
	cityRepo    CityRepository
	historyRepo WeatherHistoryRepository
	weatherAPI  WeatherAPI
	geoAPI      GeolocationAPI
	logger      *zap.Logger
}

func NewWeatherService(
	userRepo UserRepository,
	cityRepo CityRepository,
	historyRepo WeatherHistoryRepository,
	weatherAPI WeatherAPI,
	geoAPI GeolocationAPI,
	logger *zap.Logger,
) *WeatherServiceImpl {
	return &WeatherServiceImpl{
		userRepo:    userRepo,
		cityRepo:    cityRepo,
		historyRepo: historyRepo,
		weatherAPI:  weatherAPI,
		geoAPI:      geoAPI,
		logger:      logger,
	}
}

func (s *WeatherServiceImpl) GetUserWeather(ctx context.Context, userID int) ([]model.WeatherResult, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found or deleted")
	}

	cities, err := s.cityRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get cities: %w", err)
	}

	var wg sync.WaitGroup
	resultsChan := make(chan model.WeatherResult, len(cities))
	errChan := make(chan error, len(cities))

	for _, city := range cities {
		wg.Add(1)
		go func(cityName string) {
			defer wg.Done()

			lat, lon, err := s.geoAPI.GetLatitudeLongitudeByCity(ctx, cityName)
			if err != nil {
				errChan <- fmt.Errorf("geocode city %s: %w", cityName, err)
				return
			}

			resp, err := s.weatherAPI.GetCurrentWeather(ctx, lat, lon)
			if err != nil {
				errChan <- fmt.Errorf("get weather for %s: %w", cityName, err)
				return
			}

			desc := mapWeatherCode(resp.WeatherCode)

			err = s.historyRepo.Save(ctx, userID, cityName, resp.Temperature, desc)
			if err != nil {
				errChan <- fmt.Errorf("save history for %s: %w", cityName, err)
				return
			}

			resultsChan <- model.WeatherResult{
				City:        cityName,
				Temperature: resp.Temperature,
				Description: desc,
			}
		}(city.Name)
	}

	wg.Wait()
	close(resultsChan)
	close(errChan)

	if len(errChan) > 0 {
		return nil, <-errChan
	}

	var results []model.WeatherResult
	for res := range resultsChan {
		results = append(results, res)
	}

	return results, nil
}

func (s *WeatherServiceImpl) GetWeatherHistory(ctx context.Context, userID int, city string, limit, offset int) ([]model.WeatherHistory, error) {
	history, err := s.historyRepo.GetHistory(ctx, userID, city, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}

	return history, nil
}

func mapWeatherCode(code int) string {
	switch code {
	case 0:
		return "Ясно"
	case 1, 2, 3:
		return "Переменная облачность"
	case 45, 48:
		return "Туман"
	case 51, 53, 55:
		return "Морось"
	case 61, 63, 65:
		return "Дождь"
	case 71, 73, 75:
		return "Снег"
	case 95:
		return "Гроза"
	default:
		return "Неизвестно"
	}
}
