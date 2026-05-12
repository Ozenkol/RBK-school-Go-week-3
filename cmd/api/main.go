package main

import (
	"database/sql"
	"log"
	stdhttp "net/http"
	"time"

	"http_server/internal/config"
	"http_server/internal/external/http"
	"http_server/internal/handler"
	"http_server/internal/repository"
	"http_server/internal/service"

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.LoadConfig()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Printf("warning: could not ping database: %v", err)
	}

	httpClient := &stdhttp.Client{Timeout: 10 * time.Second}

	weatherAPI := external.NewWeatherClient(httpClient)
	geoAPI := external.NewGeolocationClient(httpClient)

	userRepo := repository.NewUserRepository(db)
	cityRepo := repository.NewCityRepository(db)
	historyRepo := repository.NewWeatherHistoryRepository(db)

	userService := service.NewUserService(userRepo)
	cityService := service.NewCityService(cityRepo)
	weatherService := service.NewWeatherService(userRepo, cityRepo, historyRepo, weatherAPI, geoAPI)

	userHandler := handler.NewUserHandler(userService)
	cityHandler := handler.NewCityHandler(cityService)
	weatherHandler := handler.NewWeatherHandler(weatherService)
	authHandler := handler.NewAuthHandler(userService)

	r := handler.NewRouter(userHandler, cityHandler, weatherHandler, authHandler)

	log.Printf("starting server on %s", cfg.Port)
	if err := stdhttp.ListenAndServe(cfg.Port, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
