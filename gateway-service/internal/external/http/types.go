package external

type WeatherResponse struct {
	Temperature float64 `json:"temperature"`
	WeatherCode int     `json:"weather_code"`
}
