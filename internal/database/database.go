package database

import (
	"context"
	"fmt"
	"fullstack-url-manager/internal/models"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func NewDB(databaseURL string) (*DB, error) {
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	log.Println("Successfully connected to database")
	return &DB{Pool: pool}, nil
}

func (db *DB) Close() {
	db.Pool.Close()
}

func (db *DB) GetAllURLs(ctx context.Context, userID *int) ([]models.URL, error) {
	query := `
		SELECT id, url, notes, tags, user_id, created_at, updated_at
		FROM urls
		WHERE user_id = $1 OR user_id IS NULL
		ORDER BY created_at DESC
	`

	rows, err := db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var urls []models.URL
	for rows.Next() {
		var u models.URL
		err := rows.Scan(&u.ID, &u.URL, &u.Notes, &u.Tags, &u.UserID, &u.CreatedAt, &u.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		urls = append(urls, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return urls, nil
}

func (db *DB) CreateURL(ctx context.Context, url, notes string, tags []string, userID *int) (*models.URL, error) {
	query := `
		INSERT INTO urls (url, notes, tags, user_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, url, notes, tags, user_id, created_at, updated_at
	`

	var u models.URL
	err := db.Pool.QueryRow(ctx, query, url, notes, tags, userID).Scan(
		&u.ID, &u.URL, &u.Notes, &u.Tags, &u.UserID, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert failed: %w", err)
	}

	return &u, nil
}

func (db *DB) GetURLByID(ctx context.Context, id int) (*models.URL, error) {
	query := `
		SELECT id, url, notes, tags, user_id, created_at, updated_at
		FROM urls
		WHERE id = $1
	`

	var u models.URL
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.URL, &u.Notes, &u.Tags, &u.UserID, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return &u, nil
}

func (db *DB) UpdateURL(ctx context.Context, id int, url, notes string, tags []string) (*models.URL, error) {
	query := `
		UPDATE urls
		SET url = $1, notes = $2, tags = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING id, url, notes, tags, user_id, created_at, updated_at
	`

	var u models.URL
	err := db.Pool.QueryRow(ctx, query, url, notes, tags, id).Scan(
		&u.ID, &u.URL, &u.Notes, &u.Tags, &u.UserID, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update failed: %w", err)
	}

	return &u, nil
}

func (db *DB) DeleteURL(ctx context.Context, id int) error {
	query := `DELETE FROM urls WHERE id = $1`

	result, err := db.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete failed: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("url not found")
	}

	return nil
}

// User authentication methods

func (db *DB) CreateUser(ctx context.Context, email, passwordHash string) (*models.User, error) {
	query := `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email, created_at, updated_at
	`

	var user models.User
	err := db.Pool.QueryRow(ctx, query, email, passwordHash).Scan(
		&user.ID, &user.Email, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create user failed: %w", err)
	}

	return &user, nil
}

func (db *DB) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, email, password_hash, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var user models.User
	err := db.Pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get user failed: %w", err)
	}

	return &user, nil
}

func (db *DB) CreateSession(ctx context.Context, sessionID string, userID int, expiresAt time.Time) error {
	query := `
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES ($1, $2, $3)
	`

	_, err := db.Pool.Exec(ctx, query, sessionID, userID, expiresAt)
	if err != nil {
		return fmt.Errorf("create session failed: %w", err)
	}

	return nil
}

func (db *DB) GetSession(ctx context.Context, sessionID string) (*models.Session, error) {
	query := `
		SELECT id, user_id, created_at, expires_at
		FROM sessions
		WHERE id = $1 AND expires_at > NOW()
	`

	var session models.Session
	err := db.Pool.QueryRow(ctx, query, sessionID).Scan(
		&session.ID, &session.UserID, &session.CreatedAt, &session.ExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get session failed: %w", err)
	}

	return &session, nil
}

func (db *DB) DeleteSession(ctx context.Context, sessionID string) error {
	query := `DELETE FROM sessions WHERE id = $1`

	_, err := db.Pool.Exec(ctx, query, sessionID)
	if err != nil {
		return fmt.Errorf("delete session failed: %w", err)
	}

	return nil
}
