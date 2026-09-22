package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/tasker-planner/auth/internal/configs"
	"github.com/tasker-planner/auth/internal/domain"
	"github.com/tasker-planner/auth/internal/repo"
)

type TokenUC struct {
	repo       repo.Repo
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewTokenUC(repo repo.Repo, cfg configs.TokenConfig) *TokenUC {
	return &TokenUC{
		repo:       repo,
		secret:     []byte(cfg.JWTSecret),
		accessTTL:  cfg.AccessTTL,
		refreshTTL: cfg.RefreshTTL,
	}
}

func (uc *TokenUC) IssuePair(ctx context.Context, userID uuid.UUID) (domain.TokenPair, error) {
	now := time.Now()

	access, err := uc.newAccessToken(userID, now)
	if err != nil {
		return domain.TokenPair{}, err
	}

	refresh, err := newRefreshToken()
	if err != nil {
		return domain.TokenPair{}, err
	}

	refreshExpiresAt := now.Add(uc.refreshTTL)
	if err := uc.repo.Save(ctx, userID, hashToken(refresh), refreshExpiresAt); err != nil {
		return domain.TokenPair{}, err
	}

	return domain.TokenPair{
		AccessToken:      access,
		RefreshToken:     refresh,
		AccessExpiresAt:  now.Add(uc.accessTTL),
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

func (uc *TokenUC) ValidateAccess(_ context.Context, token string) (uuid.UUID, error) {
	claims := &jwt.RegisteredClaims{}

	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return uc.secret, nil
	})
	if err != nil || !parsed.Valid {
		return uuid.Nil, domain.ErrInvalidAccess
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, domain.ErrInvalidAccess
	}

	return userID, nil
}

func (uc *TokenUC) Refresh(ctx context.Context, refreshToken string) (domain.TokenPair, error) {
	now := time.Now()

	newRefresh, err := newRefreshToken()
	if err != nil {
		return domain.TokenPair{}, err
	}

	refreshExpiresAt := now.Add(uc.refreshTTL)
	userID, err := uc.repo.Rotate(ctx, hashToken(refreshToken), hashToken(newRefresh), refreshExpiresAt)
	if err != nil {
		return domain.TokenPair{}, err
	}

	access, err := uc.newAccessToken(userID, now)
	if err != nil {
		return domain.TokenPair{}, err
	}

	return domain.TokenPair{
		AccessToken:      access,
		RefreshToken:     newRefresh,
		AccessExpiresAt:  now.Add(uc.accessTTL),
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

func (uc *TokenUC) Revoke(ctx context.Context, refreshToken string) error {
	return uc.repo.Revoke(ctx, hashToken(refreshToken))
}

func (uc *TokenUC) newAccessToken(userID uuid.UUID, now time.Time) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(uc.accessTTL)),
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(uc.secret)
}

func newRefreshToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
