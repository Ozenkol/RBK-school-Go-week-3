package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"http_server/internal/service"
	"net/http"
	"net/url"
)

type GatewayClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewGatewayClient(httpClient *http.Client, baseURL string) *GatewayClient {
	return &GatewayClient{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

func (c *GatewayClient) GetCurrentWeather(ctx context.Context, lat, lon float64) (service.WeatherResponse, error) {
	u, err := url.Parse(c.baseURL + "/external/weather")
	if err != nil {
		return service.WeatherResponse{}, fmt.Errorf("parse gateway url: %w", err)
	}

	q := u.Query()
	q.Set("lat", fmt.Sprintf("%.4f", lat))
	q.Set("lon", fmt.Sprintf("%.4f", lon))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return service.WeatherResponse{}, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return service.WeatherResponse{}, fmt.Errorf("call gateway-service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return service.WeatherResponse{}, fmt.Errorf("gateway-service returned status: %d", resp.StatusCode)
	}

	var result service.WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return service.WeatherResponse{}, fmt.Errorf("decode gateway-service response: %w", err)
	}

	return result, nil
}

func (c *GatewayClient) GetLatitudeLongitudeByCity(ctx context.Context, city string) (float64, float64, error) {
	u, err := url.Parse(c.baseURL + "/external/geocoding")
	if err != nil {
		return 0, 0, fmt.Errorf("parse gateway url: %w", err)
	}

	q := u.Query()
	q.Set("city", city)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, 0, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("call gateway-service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("gateway-service returned status: %d", resp.StatusCode)
	}

	var result struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, 0, fmt.Errorf("decode gateway-service response: %w", err)
	}

	return result.Latitude, result.Longitude, nil
}
