package mapper

import (
	"errors"
	"log/slog"

	"github.com/tasker-planner/auth/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var codeByKind = map[domain.ErrKind]codes.Code{
	domain.KindInvalid:         codes.InvalidArgument,
	domain.KindNotFound:        codes.NotFound,
	domain.KindConflict:        codes.AlreadyExists,
	domain.KindUnauthenticated: codes.Unauthenticated,
}

func Error(err error) error {
	var de *domain.Error
	if !errors.As(err, &de) {
		slog.Error("unclassified error", "err", err)
		return status.Error(codes.Internal, "internal error")
	}

	code, ok := codeByKind[de.Kind]
	if !ok {
		slog.Error("unmapped error kind", "kind", int(de.Kind), "err", err)
		return status.Error(codes.Internal, "internal error")
	}

	return status.Error(code, de.Msg)
}
