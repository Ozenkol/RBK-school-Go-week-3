package router

import (
	"http_server/internal/adapter/http/handler"
	"net/http"
)

func NewRouter(
	userHandler *handler.UserHandler,
	cityHandler *handler.CityHandler,
	weatherHandler *handler.WeatherHandler,
) http.Handler {
	mux := http.NewServeMux()

	docsHandler := handler.NewDocsHandler("../../api/openapi.yaml")

	// Docs routes
	mux.HandleFunc("GET /docs", docsHandler.ServeSwaggerUI)
	mux.HandleFunc("GET /openapi.yaml", docsHandler.ServeOpenAPISpec)

	// User routes
	mux.HandleFunc("POST /users", userHandler.Create)
	mux.HandleFunc("GET /users", userHandler.GetAll)
	mux.HandleFunc("GET /users/{id}", userHandler.GetByID)
	mux.HandleFunc("PUT /users/{id}", userHandler.Update)
	mux.HandleFunc("DELETE /users/{id}", userHandler.Delete)

	// City routes
	mux.HandleFunc("POST /users/{id}/cities", cityHandler.Add)
	mux.HandleFunc("GET /users/{id}/cities", cityHandler.GetByUserID)
	mux.HandleFunc("DELETE /users/{id}/cities/{city_id}", cityHandler.Delete)

	// Weather routes
	mux.HandleFunc("GET /users/{id}/weather", weatherHandler.GetUserWeather)
	mux.HandleFunc("GET /users/{id}/weather/history", weatherHandler.GetWeatherHistory)

	return mux
}
