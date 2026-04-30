package main

import (
	"fmt"
	"os"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
	"github.com/wb-go/wbf/zlog"

	"SalesTracker/internal/application"
	"SalesTracker/internal/infrastructure/config"
	httphandler "SalesTracker/internal/infrastructure/http"
	"SalesTracker/internal/infrastructure/http/generated"
	"SalesTracker/internal/infrastructure/repository/postgres"
)

func main() {
	zlog.InitConsole()
	if err := run(); err != nil {
		zlog.Logger.Fatal().Err(err).Msg("run failed")
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	appLogger := logger.NewZerologAdapter("salestracker-webserver", os.Getenv("APP_ENV"))

	db, err := pgxdriver.New(cfg.Database.URL, appLogger)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer db.Close()

	itemRepo := postgres.NewItemRepo(db)
	itemSvc := application.NewItemService(itemRepo)
	analyticsSvc := application.NewAnalyticsService(itemRepo)

	handler := httphandler.NewHandler(itemSvc, analyticsSvc, cfg.App.ListLimit)

	engine := ginext.New("release")
	engine.Use(ginext.Logger(), ginext.Recovery())
	generated.RegisterHandlers(engine.Engine, handler)
	engine.Static("/static", "./frontend/static")
	engine.StaticFile("/", "./frontend/index.html")

	zlog.Logger.Info().Str("addr", cfg.HTTP.Addr).Msg("webserver starting")

	if err = engine.Run(cfg.HTTP.Addr); err != nil {
		return fmt.Errorf("run server: %w", err)
	}
	return nil
}
