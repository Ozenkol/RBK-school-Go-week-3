package router

import (
	"http_server/internal/adapter/http/handler"
	"http_server/internal/adapter/http/middleware"
	"net/http"
)

func NewRouter(
	userHandler *handler.UserHandler,
	cityHandler *handler.CityHandler,
	weatherHandler *handler.WeatherHandler,
	authHandler *handler.AuthHandler,
) http.Handler {
	mux := http.NewServeMux()

	docsHandler := handler.NewDocsHandler("../../api/openapi.yaml")

	// Docs routes
	mux.HandleFunc("GET /docs", docsHandler.ServeSwaggerUI)
	mux.HandleFunc("GET /openapi.yaml", docsHandler.ServeOpenAPISpec)

	// Auth routes
	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)

	// Protected routes
	authM := middleware.AuthMiddleware
	adminM := middleware.RequireRole("admin")

	// User routes (Admin only)
	mux.Handle("GET /users", authM(adminM(http.HandlerFunc(userHandler.GetAll))))
	mux.Handle("GET /users/{id}", authM(adminM(http.HandlerFunc(userHandler.GetByID))))
	mux.Handle("DELETE /users/{id}", authM(adminM(http.HandlerFunc(userHandler.Delete))))

	// User routes (Me)
	mux.Handle("GET /users/me", authM(http.HandlerFunc(userHandler.GetMe)))

	// City routes
	mux.Handle("POST /cities", authM(http.HandlerFunc(cityHandler.Add)))
	mux.Handle("GET /cities", authM(http.HandlerFunc(cityHandler.GetByUserID)))
	mux.Handle("DELETE /cities/{city_id}", authM(http.HandlerFunc(cityHandler.Delete)))

	// Weather routes
	mux.Handle("GET /weather", authM(http.HandlerFunc(weatherHandler.GetUserWeather)))
	mux.Handle("GET /weather/history", authM(http.HandlerFunc(weatherHandler.GetWeatherHistory)))

	return mux
}
