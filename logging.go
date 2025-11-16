package main

import (
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"os"
)

// InitLogger 初始化日志记录器
func InitLogger(level string) {
	// 设置日志级别
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if level == "debug" {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}
	
	// 设置日志输出格式为控制台格式（便于阅读）
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	
	// 记录日志初始化信息
	log.Info().Msg("Logger initialized")
}