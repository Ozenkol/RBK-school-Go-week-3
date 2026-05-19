package main

import (
	"database/sql"
	stdhttp "net/http"
	"time"

	"http_server/internal/config"
	"http_server/internal/external/http"
	"http_server/internal/handler"
	"http_server/internal/logger"
	"http_server/internal/repository"
	"http_server/internal/service"

	"go.uber.org/zap"
	_ "github.com/lib/pq"
)

func main() {
	cfg := config.LoadConfig()
	logger.Init()
	l := logger.GetLogger()
	defer l.Sync()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		l.Fatal("failed to open database", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		l.Warn("could not ping database", zap.Error(err))
	}

	httpClient := &stdhttp.Client{Timeout: 10 * time.Second}

	weatherAPI := external.NewWeatherClient(httpClient)
	geoAPI := external.NewGeolocationClient(httpClient)

	userRepo := repository.NewUserRepository(db)
	cityRepo := repository.NewCityRepository(db)
	historyRepo := repository.NewWeatherHistoryRepository(db)

	userService := service.NewUserService(userRepo, l)
	cityService := service.NewCityService(cityRepo, l)
	weatherService := service.NewWeatherService(userRepo, cityRepo, historyRepo, weatherAPI, geoAPI, l)

	userHandler := handler.NewUserHandler(userService)
	cityHandler := handler.NewCityHandler(cityService)
	weatherHandler := handler.NewWeatherHandler(weatherService)
	authHandler := handler.NewAuthHandler(userService)

	r := handler.NewRouter(userHandler, cityHandler, weatherHandler, authHandler)

	l.Info("starting server", zap.String("port", cfg.Port))
	if err := stdhttp.ListenAndServe(cfg.Port, r); err != nil {
		l.Fatal("server failed", zap.Error(err))
	}
}
