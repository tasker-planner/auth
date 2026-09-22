package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Repo interface {
	Save(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error
	Rotate(ctx context.Context, oldHash, newHash string, newExpiresAt time.Time) (uuid.UUID, error)
	Revoke(ctx context.Context, tokenHash string) error
	Close()
}
