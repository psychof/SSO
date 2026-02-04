package grpcapp

import (
	"fmt"
	"log/slog"
	"net"
	authgrpc "github.com/psychof/SSO/internal/grpc/autch"

	"google.golang.org/grpc"
)

type App struct {
	Log  *slog.Logger
	GRpc *grpc.Server
	Port int
}

func New(log *slog.Logger, port int, authService authgrpc.Auth) *App {
	gRpcServer := grpc.NewServer()
	authgrpc.RegisterServerApi(gRpcServer, authService)

	return &App{
		Log:  log,
		GRpc: gRpcServer,
		Port: port,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "GrpcApp.Run"
	log := a.Log.With(slog.String("op", op))

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", a.Port))
	if err != nil {
		return fmt.Errorf("%s :%w", op, err)
	}
	log.Info("grpc server is running", slog.String("addr", l.Addr().String()))

	if err := a.GRpc.Serve(l); err != nil {
		return fmt.Errorf("%s :  %w", op, err)
	}

	return nil
}

func (a *App) Stop() {
	const op = "grpcapp.Stop"

	a.Log.With(slog.String("op", op)).Info("stoping gRpc server", slog.Int("port", a.Port))

	a.GRpc.GracefulStop()

}
