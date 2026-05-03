package main

import (
	"database/sql"
	"log"
	stdhttp "net/http"
	"os"
	"time"

	routerpkg "http_server/internal/adapter/http"
	"http_server/internal/adapter/http/handler"
	"http_server/internal/adapter/repository/postgres"
	ext "http_server/internal/external/http"
	"http_server/internal/service"

	_ "github.com/lib/pq"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/weather_db?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Printf("warning: could not ping database: %v", err)
	}

	httpClient := &stdhttp.Client{Timeout: 10 * time.Second}

	weatherAPI := ext.NewWeatherClient(httpClient)
	geoAPI := ext.NewGeolocationClient(httpClient)

	userRepo := postgres.NewUserRepository(db)
	cityRepo := postgres.NewCityRepository(db)
	historyRepo := postgres.NewWeatherHistoryRepository(db)

	userService := service.NewUserService(userRepo)
	cityService := service.NewCityService(cityRepo)
	weatherService := service.NewWeatherService(userRepo, cityRepo, historyRepo, weatherAPI, geoAPI)

	userHandler := handler.NewUserHandler(userService)
	cityHandler := handler.NewCityHandler(cityService)
	weatherHandler := handler.NewWeatherHandler(weatherService)
	authHandler := handler.NewAuthHandler(userService)

	r := routerpkg.NewRouter(userHandler, cityHandler, weatherHandler, authHandler)

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := stdhttp.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
