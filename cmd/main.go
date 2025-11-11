package main

import (
	"Shortener/internal/repository"
	"Shortener/internal/router"
	"Shortener/internal/router/handlers"
	"Shortener/internal/service"
	"Shortener/pkg/logger"
	"errors"
	"github.com/wb-go/wbf/config"
	"go.uber.org/zap"
	"net/http"
)

func main() {

	cfg := config.New()
	_ = cfg.LoadConfigFiles("./config/config.yaml")
	log, err := logger.NewLogger(cfg.GetString("log_level"))
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	// TODO: Сделать веб интерфейс

	repo, err := repository.NewRepository(cfg.GetString("master_dsn"), cfg.GetStringSlice("slaveDSNs"), log)
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
	}
	serviceShortener := service.NewService(repo, log)
	handlerShortener := handlers.NewHandlerShortener(serviceShortener)

	rout := router.NewRouter(cfg.GetString("log_level"), handlerShortener, log)
	srv := &http.Server{
		Addr:    cfg.GetString("addr"),
		Handler: rout.GetEngine(),
	}
	log.Info("Starting server", zap.String("addr", srv.Addr))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal("Failed to listen and server", zap.Error(err))
	}
}
