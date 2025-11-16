package main

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"log"
	"net/http"
)

// TaskDuration 任务执行时间直方图指标
var (
	TaskDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name: "automation_task_duration_seconds",  // 指标名称
		Help: "Task duration histogram",           // 指标描述
	})
	
	// TaskRetries 任务重试总次数计数器指标
	TaskRetries = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "automation_task_retries_total",  // 指标名称
		Help: "Total task retries",             // 指标描述
	})
	
	// ContextPoolSize 浏览器上下文池大小
	ContextPoolSize = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "browser_context_pool_size",
		Help: "Current size of browser context pools",
	}, []string{"browser_index"})
	
	// AvailableContexts 可用浏览器上下文数量
	AvailableContexts = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "browser_contexts_available",
		Help: "Number of available browser contexts",
	}, []string{"browser_index"})
	
	// BrowserPoolSize 浏览器池大小
	BrowserPoolSize = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "browser_pool_size",
		Help: "Current size of browser pool",
	})
)

// InitMetrics 初始化并注册Prometheus指标
func InitMetrics() {
	// 注册任务执行时间和重试次数指标
	prometheus.MustRegister(TaskDuration, TaskRetries, ContextPoolSize, AvailableContexts, BrowserPoolSize)
}

// StartMetricsServer 启动Prometheus指标服务器
func StartMetricsServer(addr string) {
	// 在单独的goroutine中启动指标服务器
	go func() {
		// 注册/metrics端点，提供Prometheus指标数据
		http.Handle("/metrics", promhttp.Handler())
		// 记录指标服务器启动信息
		log.Printf("Prometheus metrics server running at %s/metrics", addr)
		// 启动HTTP服务器，如果失败则记录致命错误
		if err := http.ListenAndServe(addr, nil); err != nil {
			log.Fatalf("Metrics server failed: %v", err)
		}
	}()
}

// UpdatePoolMetrics 更新池指标
func UpdatePoolMetrics(pool *BrowserPool) {
	// 更新浏览器池大小指标
	pool.mu.RLock()
	browserCount := len(pool.browsers)
	pool.mu.RUnlock()
	BrowserPoolSize.Set(float64(browserCount))
	
	// 更新每个浏览器上下文池的指标
	for i, cp := range pool.contexts {
		index := string(rune(i))
		ContextPoolSize.WithLabelValues(index).Set(float64(cp.Size()))
		AvailableContexts.WithLabelValues(index).Set(float64(cp.Available()))
	}
}