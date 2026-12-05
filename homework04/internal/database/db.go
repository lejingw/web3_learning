package database

import (
	"log/slog"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"homework04/internal/config"
	"homework04/internal/models"
)

// Init 按配置打开 SQLite 连接并自动迁移模型。
// 连接在进程内只创建一次，由 main 调用后经构造函数注入各 handler。
func Init(cfg config.Database) *gorm.DB {
	if dir := filepath.Dir(cfg.Path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			slog.Error("failed to create db directory", "dir", dir, "err", err)
			os.Exit(1)
		}
	}

	db, err := gorm.Open(sqlite.Open(cfg.Path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		slog.Error("failed to connect database", "err", err, "path", cfg.Path)
		os.Exit(1)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}); err != nil {
		slog.Error("failed to auto migrate", "err", err)
		os.Exit(1)
	}
	return db
}
