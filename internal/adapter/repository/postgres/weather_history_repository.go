package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"http_server/internal/domain"
)

type WeatherHistoryRepository struct {
	db *sql.DB
}

func NewWeatherHistoryRepository(db *sql.DB) *WeatherHistoryRepository {
	return &WeatherHistoryRepository{db: db}
}

func (r *WeatherHistoryRepository) Save(ctx context.Context, userID int, city string, temp float64, desc string) error {
	query := `INSERT INTO weather_history (user_id, city, temperature, description) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, userID, city, temp, desc)
	return err
}

func (r *WeatherHistoryRepository) GetHistory(ctx context.Context, userID int, city string, limit, offset int) ([]domain.WeatherHistory, error) {
	query := `SELECT city, temperature, description, requested_at FROM weather_history WHERE user_id = $1`
	args := []interface{}{userID}
	argCount := 1

	if city != "" {
		argCount++
		query += fmt.Sprintf(" AND city = $%d", argCount)
		args = append(args, city)
	}

	query += " ORDER BY requested_at DESC"

	if limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, limit)
	}

	if offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, offset)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []domain.WeatherHistory
	for rows.Next() {
		var h domain.WeatherHistory
		if err := rows.Scan(&h.City, &h.Temperature, &h.Description, &h.RequestedAt); err != nil {
			return nil, err
		}
		history = append(history, h)
	}
	return history, nil
}
