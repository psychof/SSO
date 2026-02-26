package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	internal "github.com/psychof/SSO/internal/app"
	"github.com/psychof/SSO/internal/config"

	"gitlab.com/greyxor/slogor"
)

const (
	envLocal = "Local"
	envDev   = "Dev"
	envProd  = "Prod"
)

func main() {
	cfg := config.MustLoad()

	log := setupLoger(envLocal)

	log.Info("Starting app", slog.Any("Config", cfg))

	appication := internal.New(log, cfg.GRPC.Port, cfg.AccesToken_Ttl, cfg.RefreshToken_ttl, cfg.StoragePatch)

	go appication.GRPCrv.MustRun()

	//Graceful shutdown

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	<-stop

	appication.GRPCrv.Stop()
}

func setupLoger(env string) *slog.Logger {

	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(slogor.NewHandler(os.Stderr, slogor.SetLevel(slog.LevelDebug), slogor.SetTimeFormat(time.Stamp)))
	case envProd:
		log = slog.New(slogor.NewHandler(os.Stderr, slogor.SetLevel(slog.LevelDebug), slogor.SetTimeFormat(time.Stamp)))
	case envDev:
		log = slog.New(slogor.NewHandler(os.Stderr, slogor.SetLevel(slog.LevelInfo), slogor.SetTimeFormat(time.Stamp)))
	}
	return log
}
