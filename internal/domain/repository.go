package domain

import (
	"context"
)

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id int) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetAll(ctx context.Context) ([]User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int) error
}

type CityRepository interface {
	Add(ctx context.Context, city *City) error
	GetByUserID(ctx context.Context, userID int) ([]City, error)
	Delete(ctx context.Context, userID, cityID int) error
}

type WeatherHistoryRepository interface {
	Save(ctx context.Context, userID int, city string, temp float64, desc string) error
	GetHistory(ctx context.Context, userID int, city string, limit, offset int) ([]WeatherHistory, error)
}
