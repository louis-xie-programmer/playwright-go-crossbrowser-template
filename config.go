package main

import (
	"time"
)

// Config 应用配置结构体
type Config struct {
	// 池设置
	BrowserPoolSize int `env:"BROWSER_POOL_SIZE" envDefault:"2"`
	ContextPoolSize int `env:"CONTEXT_POOL_SIZE" envDefault:"5"`

	// 任务设置
	WorkerCount   int           `env:"WORKER_COUNT" envDefault:"4"`
	TaskQueueSize int           `env:"TASK_QUEUE_SIZE" envDefault:"100"`
	TaskTimeout   time.Duration `env:"TASK_TIMEOUT" envDefault:"30s"`
	HardTimeout   time.Duration `env:"HARD_TIMEOUT" envDefault:"60s"`
	MaxRetries    int           `env:"MAX_RETRIES" envDefault:"3"`

	// 代理设置
	Proxies []string `env:"PROXIES" envSeparator:","`

	// 服务器设置
	WebUIAddr   string `env:"WEB_UI_ADDR" envDefault:":8080"`
	MetricsAddr string `env:"METRICS_ADDR" envDefault:":9090"`

	// 监控设置
	MonitoringInterval time.Duration `env:"MONITORING_INTERVAL" envDefault:"30s"`
	ContextIdleTTL     time.Duration `env:"CONTEXT_IDLE_TTL" envDefault:"5m"`
}

// DefaultConfig 返回带有默认值的配置
func DefaultConfig() *Config {
	return &Config{
		BrowserPoolSize:    6,
		ContextPoolSize:    5,
		WorkerCount:        4,
		TaskQueueSize:      100,
		TaskTimeout:        30 * time.Second,
		HardTimeout:        60 * time.Second,
		MaxRetries:         3,
		Proxies:            []string{}, // 移除默认代理以避免连接错误
		WebUIAddr:          ":8080",
		MetricsAddr:        ":9090",
		MonitoringInterval: 30 * time.Second,
		ContextIdleTTL:     5 * time.Minute,
	}
}