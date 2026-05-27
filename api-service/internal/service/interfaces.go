package service

import (
	"context"
	"http_server/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id int) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetAll(ctx context.Context) ([]model.User, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id int) error
}

type CityRepository interface {
	Add(ctx context.Context, city *model.City) error
	GetByUserID(ctx context.Context, userID int) ([]model.City, error)
	Delete(ctx context.Context, userID, cityID int) error
}

type WeatherHistoryRepository interface {
	Save(ctx context.Context, userID int, city string, temp float64, desc string) error
	GetHistory(ctx context.Context, userID int, city string, limit, offset int) ([]model.WeatherHistory, error)
}

type UserService interface {
	Register(ctx context.Context, username, email, password string) (*model.User, error)
	Login(ctx context.Context, email, password string) (string, error)
	GetByID(ctx context.Context, id int) (*model.User, error)
	GetAll(ctx context.Context) ([]model.User, error)
	Delete(ctx context.Context, id int) error
}

type CityService interface {
	Add(ctx context.Context, userID int, name string) (*model.City, error)
	GetByUserID(ctx context.Context, userID int) ([]model.City, error)
	Delete(ctx context.Context, userID, cityID int) error
}

type WeatherService interface {
	GetUserWeather(ctx context.Context, userID int) ([]model.WeatherResult, error)
	GetWeatherHistory(ctx context.Context, userID int, city string, limit, offset int) ([]model.WeatherHistory, error)
}
