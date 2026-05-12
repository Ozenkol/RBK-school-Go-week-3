package external

import (
	"context"
	"encoding/json"
	"fmt"
	"http_server/internal/service"
	"net/http"
	"net/url"
)

type WeatherClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewWeatherClient(httpClient *http.Client) *WeatherClient {
	return &WeatherClient{
		httpClient: httpClient,
		baseURL:    "https://api.open-meteo.com/v1/forecast",
	}
}

type openMeteoWeatherResponse struct {
	CurrentWeather struct {
		Temperature float64 `json:"temperature"`
		Weathercode int     `json:"weathercode"`
	} `json:"current_weather"`
}

func (c *WeatherClient) GetCurrentWeather(ctx context.Context, lat, lon float64) (service.WeatherResponse, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return service.WeatherResponse{}, fmt.Errorf("parse base url: %w", err)
	}

	q := u.Query()
	q.Set("latitude", fmt.Sprintf("%.4f", lat))
	q.Set("longitude", fmt.Sprintf("%.4f", lon))
	q.Set("current_weather", "true")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return service.WeatherResponse{}, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return service.WeatherResponse{}, fmt.Errorf("call external weather api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return service.WeatherResponse{}, fmt.Errorf("external weather api returned status: %d", resp.StatusCode)
	}

	var result openMeteoWeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return service.WeatherResponse{}, fmt.Errorf("decode external weather api response: %w", err)
	}

	return service.WeatherResponse{
		Temperature: result.CurrentWeather.Temperature,
		WeatherCode: result.CurrentWeather.Weathercode,
	}, nil
}
