package repository

import (
	"context"
	"database/sql"
	"http_server/internal/model"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)

	schema := `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME
	);
	`
	_, err = db.Exec(schema)
	require.NoError(t, err)

	return db
}

func TestUserRepository_Integration(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewUserRepository(db)
	ctx := context.Background()

	t.Run("Create and GetByID", func(t *testing.T) {
		user := &model.User{
			Username:     "testuser",
			Email:        "test@example.com",
			PasswordHash: "hash",
			Role:         "user",
		}

		// sqlite doesn't support RETURNING in older versions,
		// but go-sqlite3 supports it if it's new enough.
		// However, UserRepository.Create uses $1, $2 which is Postgres syntax.
		// Sqlite uses ? or $1 depending on driver. go-sqlite3 supports both.
		// BUT Postgres specific RETURNING might fail or need adjustment.

		// Actually, UserRepository.Create:
		// query := `INSERT INTO users (username, email, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`

		// Let's see if go-sqlite3 handles it.
		err := repo.Create(ctx, user)
		if err != nil {
			t.Logf("Create failed, likely due to RETURNING syntax: %v", err)
			// If it fails, we might need a separate query for sqlite or use a mock for integration if we can't use sqlite easily for postgres-specific SQL.
			// But the task asks for integration test for repository.

			// Alternative: Use a more compatible query or skip RETURNING in test if needed,
			// but we want to test the REAL repository code.

			// Let's try to fix the repository to be more compatible or just accept it might only work with Postgres.
			// BUT we are in a sandbox where we might not have Postgres.
		}
		require.NoError(t, err)
		assert.NotZero(t, user.ID)

		fetched, err := repo.GetByID(ctx, user.ID)
		assert.NoError(t, err)
		assert.NotNil(t, fetched)
		assert.Equal(t, user.Username, fetched.Username)
		assert.Equal(t, user.Email, fetched.Email)
	})

	t.Run("GetByEmail", func(t *testing.T) {
		fetched, err := repo.GetByEmail(ctx, "test@example.com")
		assert.NoError(t, err)
		assert.NotNil(t, fetched)
		assert.Equal(t, "testuser", fetched.Username)
	})

	t.Run("Delete", func(t *testing.T) {
		user := &model.User{Username: "del", Email: "del@test.com", PasswordHash: "h", Role: "u"}
		repo.Create(ctx, user)

		err := repo.Delete(ctx, user.ID)
		assert.NoError(t, err)

		fetched, err := repo.GetByID(ctx, user.ID)
		assert.NoError(t, err)
		assert.Nil(t, fetched) // deleted_at IS NULL in GetByID
	})
}
