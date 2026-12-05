package main

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"homework04/internal/config"
	"homework04/internal/database"
	"homework04/internal/middleware"
	"homework04/internal/router"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "配置文件路径")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "err", err, "path", *configPath)
		os.Exit(1)
	}

	initLogger(cfg.Log)
	slog.Info("starting blog server", "port", cfg.Server.Port, "db", cfg.Database.Path)

	db := database.Init(cfg.Database)
	slog.Info("database initialized")

	token := middleware.NewJWT(cfg.JWT)
	r := router.New(db, token)
	if err := r.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		slog.Error("server exited with error", "err", err)
		os.Exit(1)
	}
}

// initLogger 配置 slog：JSON 格式同时输出到控制台与配置指定的日志文件
func initLogger(cfg config.Log) {
	if err := os.MkdirAll(cfg.Dir, 0o755); err != nil {
		slog.Error("failed to create logs directory", "dir", cfg.Dir, "err", err)
		os.Exit(1)
	}
	f, err := os.OpenFile(filepath.Join(cfg.Dir, cfg.File), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		slog.Error("failed to open log file", "err", err)
		os.Exit(1)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.MultiWriter(os.Stdout, f), nil)))
}
