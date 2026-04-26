package postgres

import (
	"context"
	"database/sql"
	"http_server/internal/domain"
)

type CityRepository struct {
	db *sql.DB
}

func NewCityRepository(db *sql.DB) *CityRepository {
	return &CityRepository{db: db}
}

func (r *CityRepository) Add(ctx context.Context, city *domain.City) error {
	query := `INSERT INTO cities (user_id, name) VALUES ($1, $2) RETURNING id`
	return r.db.QueryRowContext(ctx, query, city.UserID, city.Name).Scan(&city.ID)
}

func (r *CityRepository) GetByUserID(ctx context.Context, userID int) ([]domain.City, error) {
	query := `SELECT id, user_id, name FROM cities WHERE user_id = $1`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cities []domain.City
	for rows.Next() {
		var city domain.City
		if err := rows.Scan(&city.ID, &city.UserID, &city.Name); err != nil {
			return nil, err
		}
		cities = append(cities, city)
	}
	return cities, nil
}

func (r *CityRepository) Delete(ctx context.Context, userID, cityID int) error {
	query := `DELETE FROM cities WHERE id = $1 AND user_id = $2`
	_, err := r.db.ExecContext(ctx, query, cityID, userID)
	return err
}
