package dto

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
}

type UserResponse struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

type CityRequest struct {
	Name string `json:"name"`
}

type CityResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type WeatherResponse struct {
	City        string  `json:"city"`
	Temperature float64 `json:"temperature"`
	Description string  `json:"description"`
}

type WeatherHistoryResponse struct {
	UserID  int                      `json:"user_id"`
	City    string                   `json:"city"`
	History []WeatherHistoryItemDTO `json:"history"`
}

type WeatherHistoryItemDTO struct {
	Temperature float64 `json:"temperature"`
	Description string  `json:"description"`
	RequestedAt string  `json:"requested_at"`
}
