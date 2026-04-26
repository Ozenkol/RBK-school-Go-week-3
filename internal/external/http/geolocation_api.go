package external

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type GeolocationClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewGeolocationClient(httpClient *http.Client) *GeolocationClient {
	return &GeolocationClient{
		httpClient: httpClient,
		baseURL:    "https://geocoding-api.open-meteo.com/v1/search",
	}
}

type openMeteoGeoResponse struct {
	Results []struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"results"`
}

func (c *GeolocationClient) GetLatitudeLongitudeByCity(ctx context.Context, city string) (float64, float64, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return 0, 0, fmt.Errorf("parse base url: %w", err)
	}

	q := u.Query()
	q.Set("name", city)
	q.Set("count", "1")
	q.Set("language", "en")
	q.Set("format", "json")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, 0, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("call geocoding api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("geocoding api returned status: %d", resp.StatusCode)
	}

	var result openMeteoGeoResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, 0, fmt.Errorf("decode geocoding api response: %w", err)
	}

	if len(result.Results) == 0 {
		return 0, 0, fmt.Errorf("city not found: %s", city)
	}

	return result.Results[0].Latitude, result.Results[0].Longitude, nil
}
