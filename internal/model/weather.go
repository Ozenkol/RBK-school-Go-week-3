package model

import "time"

type WeatherResult struct {
	City        string
	Temperature float64
	Description string
}

type WeatherHistory struct {
	City        string
	Temperature float64
	Description string
	RequestedAt time.Time
}
