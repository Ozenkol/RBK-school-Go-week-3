package handler

import (
	"encoding/json"
	"gateway-service/internal/external/http"
	"net/http"
	"strconv"

	"go.uber.org/zap"
)

type GatewayHandler struct {
	weatherAPI *external.WeatherClient
	geoAPI     *external.GeolocationClient
	logger     *zap.Logger
}

func NewGatewayHandler(weatherAPI *external.WeatherClient, geoAPI *external.GeolocationClient, logger *zap.Logger) *GatewayHandler {
	return &GatewayHandler{
		weatherAPI: weatherAPI,
		geoAPI:     geoAPI,
		logger:     logger,
	}
}

func (h *GatewayHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lonStr := r.URL.Query().Get("lon")

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		http.Error(w, "invalid latitude", http.StatusBadRequest)
		return
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		http.Error(w, "invalid longitude", http.StatusBadRequest)
		return
	}

	weather, err := h.weatherAPI.GetCurrentWeather(r.Context(), lat, lon)
	if err != nil {
		h.logger.Error("failed to get weather", zap.Error(err))
		http.Error(w, "failed to get weather", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(weather)
}

func (h *GatewayHandler) GetGeocoding(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	if city == "" {
		http.Error(w, "city is required", http.StatusBadRequest)
		return
	}

	lat, lon, err := h.geoAPI.GetLatitudeLongitudeByCity(r.Context(), city)
	if err != nil {
		h.logger.Error("failed to geocode city", zap.Error(err), zap.String("city", city))
		http.Error(w, "failed to geocode city", http.StatusInternalServerError)
		return
	}

	resp := struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}{
		Latitude:  lat,
		Longitude: lon,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *GatewayHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
