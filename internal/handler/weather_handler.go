package handler

import (
	"encoding/json"
	"http_server/internal/auth"
	"http_server/internal/dto"
	"http_server/internal/middleware"
	"http_server/internal/service"
	"net/http"
	"strconv"
	"time"
)

type WeatherHandler struct {
	svc *service.WeatherService
}

func NewWeatherHandler(svc *service.WeatherService) *WeatherHandler {
	return &WeatherHandler{svc: svc}
}

func (h *WeatherHandler) GetUserWeather(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.UserKey).(*auth.Claims)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	userID := claims.UserID

	results, err := h.svc.GetUserWeather(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := make([]dto.WeatherResponse, 0, len(results))
	for _, res := range results {
		resp = append(resp, dto.WeatherResponse{
			City:        res.City,
			Temperature: res.Temperature,
			Description: res.Description,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *WeatherHandler) GetWeatherHistory(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.UserKey).(*auth.Claims)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	userID := claims.UserID

	query := r.URL.Query()
	city := query.Get("city")
	limitStr := query.Get("limit")
	offsetStr := query.Get("offset")

	limit := 0
	if limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	}

	offset := 0
	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	}

	history, err := h.svc.GetWeatherHistory(r.Context(), userID, city, limit, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	historyDTOs := make([]dto.WeatherHistoryItemDTO, 0, len(history))
	for _, h := range history {
		historyDTOs = append(historyDTOs, dto.WeatherHistoryItemDTO{
			Temperature: h.Temperature,
			Description: h.Description,
			RequestedAt: h.RequestedAt.Format(time.RFC3339),
		})
	}

	resp := dto.WeatherHistoryResponse{
		UserID:  userID,
		City:    city,
		History: historyDTOs,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
