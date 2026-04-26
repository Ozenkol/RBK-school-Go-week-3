package service

import (
	"context"
	"fmt"
	"http_server/internal/domain"
	ext "http_server/internal/external/http"
	"sync"
)

type WeatherService struct {
	userRepo     domain.UserRepository
	cityRepo     domain.CityRepository
	historyRepo  domain.WeatherHistoryRepository
	weatherAPI   *ext.WeatherClient
	geoAPI       *ext.GeolocationClient
}

func NewWeatherService(
	userRepo domain.UserRepository,
	cityRepo domain.CityRepository,
	historyRepo domain.WeatherHistoryRepository,
	weatherAPI *ext.WeatherClient,
	geoAPI *ext.GeolocationClient,
) *WeatherService {
	return &WeatherService{
		userRepo:    userRepo,
		cityRepo:    cityRepo,
		historyRepo: historyRepo,
		weatherAPI:  weatherAPI,
		geoAPI:      geoAPI,
	}
}

func (s *WeatherService) GetUserWeather(ctx context.Context, userID int) ([]domain.WeatherResult, error) {
	// 1. Get user and check if not deleted
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found or deleted")
	}

	// 2. Get cities
	cities, err := s.cityRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get cities: %w", err)
	}

	// 3. Get weather for each city in parallel
	var wg sync.WaitGroup
	resultsChan := make(chan domain.WeatherResult, len(cities))
	errChan := make(chan error, len(cities))

	for _, city := range cities {
		wg.Add(1)
		go func(cityName string) {
			defer wg.Done()

			// Geocode city
			lat, lon, err := s.geoAPI.GetLatitudeLongitudeByCity(ctx, cityName)
			if err != nil {
				errChan <- fmt.Errorf("geocode city %s: %w", cityName, err)
				return
			}

			// Get weather
			resp, err := s.weatherAPI.GetCurrentWeather(ctx, lat, lon)
			if err != nil {
				errChan <- fmt.Errorf("get weather for %s: %w", cityName, err)
				return
			}

			desc := mapWeatherCode(resp.WeatherCode)

			// Save to history
			err = s.historyRepo.Save(ctx, userID, cityName, resp.Temperature, desc)
			if err != nil {
				// We might log this error instead of failing the whole request,
				// but for now let's send it to errChan
				errChan <- fmt.Errorf("save history for %s: %w", cityName, err)
				return
			}

			resultsChan <- domain.WeatherResult{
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
		return nil, <-errChan // Return the first error
	}

	var results []domain.WeatherResult
	for res := range resultsChan {
		results = append(results, res)
	}

	return results, nil
}

func (s *WeatherService) GetWeatherHistory(ctx context.Context, userID int, city string, limit, offset int) (*domain.WeatherHistoryResponse, error) {
	history, err := s.historyRepo.GetHistory(ctx, userID, city, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}

	return &domain.WeatherHistoryResponse{
		UserID:  userID,
		City:    city,
		History: history,
	}, nil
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
