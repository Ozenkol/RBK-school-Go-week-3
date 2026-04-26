package service

import (
	"testing"
)

func TestMapWeatherCode(t *testing.T) {
	tests := []struct {
		code     int
		expected string
	}{
		{0, "Clear"},
		{1, "Partly cloudy"},
		{45, "Fog"},
		{61, "Rain"},
		{95, "Thunderstorm"},
		{999, "Unknown"},
	}

	for _, tt := range tests {
		result := mapWeatherCode(tt.code)
		if result != tt.expected {
			t.Errorf("mapWeatherCode(%d) = %s; want %s", tt.code, result, tt.expected)
		}
	}
}
