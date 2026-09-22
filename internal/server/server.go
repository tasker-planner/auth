package server

import (
	"net"

	authv1 "github.com/tasker-planner/contracts/gen/go/auth/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/tasker-planner/auth/internal/configs"
)

type Server struct {
	grpc *grpc.Server
	addr string
}

func NewServer(cfg configs.AppConfig, h authv1.AuthServiceServer) *Server {
	s := grpc.NewServer()
	authv1.RegisterAuthServiceServer(s, h)
	reflection.Register(s)

	return &Server{grpc: s, addr: ":" + cfg.GRPCPort}
}

func (s *Server) Run() error {
	lis, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	return s.grpc.Serve(lis)
}

func (s *Server) Shutdown() { s.grpc.GracefulStop() }

func (s *Server) Stop() { s.grpc.Stop() }
