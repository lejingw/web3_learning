package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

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

	srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Server.Port), Handler: r}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server exited", "err", err)
			os.Exit(1)
		}
	}()

	// 等 Ctrl+C / k8s 发终止信号
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	slog.Info("shutting down...")
	// 不再接新请求，等在途请求处理完（上限 5 秒）
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("forced shutdown", "err", err)
	}
	// 顺带补上 Q11 发现的遗漏：关闭数据库连接
	sqlDB, _ := db.DB()
	sqlDB.Close()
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
