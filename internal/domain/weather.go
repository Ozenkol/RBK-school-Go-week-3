package domain

import "time"

type WeatherResult struct {
	City        string  `json:"city"`
	Temperature float64 `json:"temperature"`
	Description string  `json:"description"`
}

type WeatherHistory struct {
	City        string    `json:"city,omitempty"`
	Temperature float64   `json:"temperature"`
	Description string    `json:"description"`
	RequestedAt time.Time `json:"requested_at"`
}

type WeatherHistoryResponse struct {
	UserID  int              `json:"user_id"`
	City    string           `json:"city"`
	History []WeatherHistory `json:"history"`
}
