package grpc

import (
	"context"

	"github.com/google/uuid"
	"github.com/tasker-planner/auth/internal/controller/grpc/mapper"
	"github.com/tasker-planner/auth/internal/domain"
	"github.com/tasker-planner/auth/internal/usecase"
	authv1 "github.com/tasker-planner/contracts/gen/go/auth/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	authv1.UnimplementedAuthServiceServer
	uc *usecase.TokenUC
}

func NewHandler(uc *usecase.TokenUC) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) IssueTokenPair(ctx context.Context, req *authv1.IssueTokenPairRequest) (*authv1.TokenPair, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "user_id must be a uuid")
	}

	pair, err := h.uc.IssuePair(ctx, userID)
	if err != nil {
		return nil, mapper.Error(err)
	}

	return toProtoPair(pair), nil
}

func (h *Handler) ValidateAccessToken(ctx context.Context, req *authv1.ValidateAccessTokenRequest) (*authv1.ValidateAccessTokenResponse, error) {
	userID, err := h.uc.ValidateAccess(ctx, req.GetAccessToken())
	if err != nil {
		return nil, mapper.Error(err)
	}

	return &authv1.ValidateAccessTokenResponse{UserId: userID.String()}, nil
}

func (h *Handler) RefreshTokenPair(ctx context.Context, req *authv1.RefreshTokenPairRequest) (*authv1.TokenPair, error) {
	pair, err := h.uc.Refresh(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, mapper.Error(err)
	}

	return toProtoPair(pair), nil
}

func (h *Handler) RevokeRefreshToken(ctx context.Context, req *authv1.RevokeRefreshTokenRequest) (*emptypb.Empty, error) {
	if err := h.uc.Revoke(ctx, req.GetRefreshToken()); err != nil {
		return nil, mapper.Error(err)
	}

	return &emptypb.Empty{}, nil
}

func toProtoPair(pair domain.TokenPair) *authv1.TokenPair {
	return &authv1.TokenPair{
		AccessToken:      pair.AccessToken,
		RefreshToken:     pair.RefreshToken,
		AccessExpiresAt:  timestamppb.New(pair.AccessExpiresAt),
		RefreshExpiresAt: timestamppb.New(pair.RefreshExpiresAt),
	}
}
