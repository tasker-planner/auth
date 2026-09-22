package app

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tasker-planner/auth/internal/configs"
	ctrl "github.com/tasker-planner/auth/internal/controller/grpc"
	"github.com/tasker-planner/auth/internal/repo/postgres"
	"github.com/tasker-planner/auth/internal/server"
	"github.com/tasker-planner/auth/internal/usecase"
	"google.golang.org/grpc"
)

func Run() error {
	ctx := context.Background()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	repo, err := postgres.NewRepo(ctx, configs.Db())
	if err != nil {
		return err
	}
	defer repo.Close()

	useCase := usecase.NewTokenUC(repo, configs.Token())
	handler := ctrl.NewHandler(useCase)

	cfg := configs.App()
	srv := server.NewServer(cfg, handler)

	errCh := make(chan error, 1)
	go func() {
		logger.Info("grpc server starting", "port", cfg.GRPCPort)
		if err := srv.Run(); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			logger.Error("grpc server error", "err", err)
			errCh <- err
		}
	}()

	stopSig := make(chan os.Signal, 1)
	signal.Notify(stopSig, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-stopSig:
	}

	shutdownDone := make(chan struct{})
	go func() {
		srv.Shutdown()
		close(shutdownDone)
	}()

	select {
	case <-shutdownDone:
		logger.Info("grpc server stopped gracefully")
	case <-time.After(15 * time.Second):
		logger.Warn("timeout waiting for grpc server shutdown")
		srv.Stop()
	}

	logger.Info("application stopped fully")
	return nil
}
