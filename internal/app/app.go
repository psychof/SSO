package internal

import (
	"log/slog"
	"time"

	grpcapp "github.com/psychof/SSO/internal/app/grpc"
	"github.com/psychof/SSO/internal/services"
	"github.com/psychof/SSO/internal/storage/sqlite"
)

type App struct {
	GRPCrv *grpcapp.App
}

func New(log *slog.Logger, grpcPort int, AccesToken_Ttl time.Duration, RefreshToken_ttl time.Duration, storegePatch string) *App {

	storage, err := sqlite.New(storegePatch)
	if err != nil {
		panic(err)
	}
	autchService := services.New(log, storage, storage, storage, storage, storage, AccesToken_Ttl, RefreshToken_ttl)

	grpcApp := grpcapp.New(log, grpcPort, autchService)

	return &App{
		GRPCrv: grpcApp,
	}
}
