package session

import (
	"context"
	"fullstack-url-manager/types"
	"time"
)

type Store interface {
	CreateSession(ctx context.Context, sessionID string, userID int, expiresAt time.Time) error
	GetSession(ctx context.Context, sessionID string) (*types.Session, error)
	DeleteSession(ctx context.Context, sessionID string) error
}
