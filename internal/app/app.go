package internal

import (
	"log/slog"
	grpcapp "github.com/psychof/SSO/internal/app/grpc"
	"github.com/psychof/SSO/internal/services"
	"github.com/psychof/SSO/internal/storage/sqlite"
	"time"

)

type App struct {
	GRPCrv *grpcapp.App
}

func New(log *slog.Logger, grpcPort int, tokenTTL time.Duration, storegePatch string) *App {

	storage, err := sqlite.New(storegePatch)
	if err != nil {
		panic(err)
	}
	autchService := services.New(log, storage, storage, storage, tokenTTL)


	grpcApp := grpcapp.New(log, grpcPort,autchService)

	return &App{
		GRPCrv: grpcApp,
	}
}
