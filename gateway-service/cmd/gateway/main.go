package main

import (
	"gateway-service/internal/config"
	"gateway-service/internal/external/http"
	"gateway-service/internal/handler"
	"gateway-service/internal/logger"
	"net/http"
	"time"

	"go.uber.org/zap"
)

func main() {
	cfg := config.LoadConfig()
	logger.Init()
	l := logger.GetLogger()
	defer l.Sync()

	httpClient := &http.Client{Timeout: 10 * time.Second}

	weatherAPI := external.NewWeatherClient(httpClient)
	geoAPI := external.NewGeolocationClient(httpClient)

	h := handler.NewGatewayHandler(weatherAPI, geoAPI, l)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /external/weather", h.GetWeather)
	mux.HandleFunc("GET /external/geocoding", h.GetGeocoding)
	mux.HandleFunc("GET /health", h.Health)

	l.Info("starting gateway service", zap.String("port", cfg.Port))
	if err := http.ListenAndServe(cfg.Port, mux); err != nil {
		l.Fatal("gateway service failed", zap.Error(err))
	}
}
