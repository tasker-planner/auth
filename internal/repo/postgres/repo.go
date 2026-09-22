package postgres

import (
	"context"
	"errors"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tasker-planner/auth/internal/configs"
	"github.com/tasker-planner/auth/internal/domain"
	"github.com/tasker-planner/auth/internal/repo/postgres/db"
)

const (
	tokenTableName = "refresh_tokens"

	tokenIDCln        = "id"
	tokenUserIDCln    = "user_id"
	tokenHashCln      = "token_hash"
	tokenExpiresAtCln = "expires_at"
	tokenRevokedAtCln = "revoked_at"
)

type Repo struct {
	db *pgxpool.Pool
	qb sq.StatementBuilderType
}

func NewRepo(ctx context.Context, cfg configs.DBConfig) (*Repo, error) {
	connection, err := db.GetConnection(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return &Repo{
		db: connection,
		qb: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}, nil
}

func (repo *Repo) Close() {
	repo.db.Close()
}

func (repo *Repo) Save(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	q, args, err := repo.qb.
		Insert(tokenTableName).
		Columns(tokenUserIDCln, tokenHashCln, tokenExpiresAtCln).
		Values(userID, tokenHash, expiresAt).
		ToSql()
	if err != nil {
		return err
	}

	_, err = repo.db.Exec(ctx, q, args...)
	return err
}

func (repo *Repo) Rotate(ctx context.Context, oldHash, newHash string, newExpiresAt time.Time) (uuid.UUID, error) {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	revokeQ, revokeArgs, err := repo.qb.
		Update(tokenTableName).
		Set(tokenRevokedAtCln, sq.Expr("now()")).
		Where(sq.Eq{tokenHashCln: oldHash, tokenRevokedAtCln: nil}).
		Where(sq.Expr(tokenExpiresAtCln + " > now()")).
		Suffix("RETURNING " + tokenUserIDCln).
		ToSql()
	if err != nil {
		return uuid.Nil, err
	}

	var userID uuid.UUID
	if err := tx.QueryRow(ctx, revokeQ, revokeArgs...).Scan(&userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, domain.ErrInvalidRefresh
		}
		return uuid.Nil, err
	}

	saveQ, saveArgs, err := repo.qb.
		Insert(tokenTableName).
		Columns(tokenUserIDCln, tokenHashCln, tokenExpiresAtCln).
		Values(userID, newHash, newExpiresAt).
		ToSql()
	if err != nil {
		return uuid.Nil, err
	}

	if _, err := tx.Exec(ctx, saveQ, saveArgs...); err != nil {
		return uuid.Nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}

	return userID, nil
}

func (repo *Repo) Revoke(ctx context.Context, tokenHash string) error {
	q, args, err := repo.qb.
		Update(tokenTableName).
		Set(tokenRevokedAtCln, sq.Expr("now()")).
		Where(sq.Eq{tokenHashCln: tokenHash, tokenRevokedAtCln: nil}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = repo.db.Exec(ctx, q, args...)
	return err
}
