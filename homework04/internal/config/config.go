// Package config 集中管理应用配置：viper 读取 configs/config.yaml，
// 配置文件缺失的项使用代码内默认值，未提供文件时可全默认运行。
package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Config 应用配置根结构
type Config struct {
	Server   Server   `mapstructure:"server"`
	JWT      JWT      `mapstructure:"jwt"`
	Database Database `mapstructure:"database"`
	Log      Log      `mapstructure:"log"`
}

// Server HTTP 服务配置
type Server struct {
	Port int `mapstructure:"port"`
}

// JWT 认证配置
type JWT struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

// Database SQLite 配置
type Database struct {
	Path string `mapstructure:"path"`
}

// Log 日志配置
type Log struct {
	Dir  string `mapstructure:"dir"`
	File string `mapstructure:"file"`
}

// Load 读取配置文件；文件不存在时仅使用默认值，文件存在但解析失败则报错
func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}
		// 配置文件不存在：全部走默认值
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	return &cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.port", 8080)
	v.SetDefault("jwt.secret", "your-secret-key-change-in-production")
	v.SetDefault("jwt.expire_hours", 24)
	v.SetDefault("database.path", "db/blog_sqlite.db")
	v.SetDefault("log.dir", "logs")
	v.SetDefault("log.file", "app.log")
}
