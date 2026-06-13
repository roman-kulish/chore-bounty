package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/roman-kulish/chore-bounty/internal/api"
	"github.com/roman-kulish/chore-bounty/internal/config"
	"github.com/roman-kulish/chore-bounty/internal/db"
	"github.com/roman-kulish/chore-bounty/internal/scheduler"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfgPath := os.Getenv("APP_CONFIG")
	if cfgPath == "" {
		cfgPath = "config.yaml"
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	dataDir := os.Getenv("APP_DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}

	database, err := db.Open(dataDir)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	sched := scheduler.New(cfg, database, dataDir)
	sched.Start()
	defer sched.Stop()

	router := api.NewRouter(cfg, database, dataDir)

	addr := ":8080"
	slog.Info("server starting", "addr", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
