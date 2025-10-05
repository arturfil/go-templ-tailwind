package urls

import (
	"context"
	"fmt"
	"fullstack-url-manager/types"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) GetAll(ctx context.Context, userID *int) ([]types.URL, error) {
	query := `
		SELECT id, url, notes, tags, user_id, created_at, updated_at
		FROM urls
		WHERE user_id = $1 OR user_id IS NULL
		ORDER BY created_at DESC
	`

	rows, err := s.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var urls []types.URL
	for rows.Next() {
		var u types.URL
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

func (s *Store) Create(ctx context.Context, url, notes string, tags []string, userID *int) (*types.URL, error) {
	query := `
		INSERT INTO urls (url, notes, tags, user_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, url, notes, tags, user_id, created_at, updated_at
	`

	var u types.URL
	err := s.pool.QueryRow(ctx, query, url, notes, tags, userID).Scan(
		&u.ID, &u.URL, &u.Notes, &u.Tags, &u.UserID, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert failed: %w", err)
	}

	return &u, nil
}

func (s *Store) GetByID(ctx context.Context, id int) (*types.URL, error) {
	query := `
		SELECT id, url, notes, tags, user_id, created_at, updated_at
		FROM urls
		WHERE id = $1
	`

	var u types.URL
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.URL, &u.Notes, &u.Tags, &u.UserID, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return &u, nil
}

func (s *Store) Update(ctx context.Context, id int, url, notes string, tags []string) (*types.URL, error) {
	query := `
		UPDATE urls
		SET url = $1, notes = $2, tags = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING id, url, notes, tags, user_id, created_at, updated_at
	`

	var u types.URL
	err := s.pool.QueryRow(ctx, query, url, notes, tags, id).Scan(
		&u.ID, &u.URL, &u.Notes, &u.Tags, &u.UserID, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("update failed: %w", err)
	}

	return &u, nil
}

func (s *Store) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM urls WHERE id = $1`

	result, err := s.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete failed: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("url not found")
	}

	return nil
}
