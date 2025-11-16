package main

import (
	"context"
	"github.com/playwright-community/playwright-go"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// main 应用程序主入口函数
func main() {
	// 创建可取消的上下文，用于优雅关闭应用
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 创建信号通道，监听系统中断信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	// 启动信号监听goroutine
	go func() {
		<-sigCh
		// 接收到中断信号时，记录日志并取消上下文
		log.Println("signal received, shutting down...")
		cancel()
	}()

	// 初始化日志系统
	InitLogger("info")

	// 初始化 Prometheus 指标系统
	InitMetrics()
	
	// 获取默认配置
	config := DefaultConfig()
	
	// 启动指标服务器
	StartMetricsServer(config.MetricsAddr)

	// 初始化代理池，配置HTTP代理地址
	proxyPool := NewProxyPool(config.Proxies)

	// 启动共享 Playwright 运行时
	pwRuntime, err := playwright.Run()
	if err != nil {
		log.Fatalf("playwright.Run: %v", err)
	}
	defer func() {
		if err := pwRuntime.Stop(); err != nil {
			log.Printf("failed to stop Playwright runtime: %v", err)
		}
	}()

	// 定义浏览器工厂函数，用于创建带代理配置的浏览器实例
	factory := func() (playwright.Browser, error) {
		// 轮询获取代理地址
		proxyAddr := proxyPool.Pick()
		var proxy *playwright.Proxy
		// 如果有代理地址，则设置代理配置
		if proxyAddr != "" {
			proxy = &playwright.Proxy{Server: proxyAddr}
		}
		// 启动Chromium浏览器实例
		return pwRuntime.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
			Headless: playwright.Bool(true),  // 无头模式运行
			Proxy:    proxy,                  // 代理配置
		})
	}

	// 如果没有配置代理，则使用不带代理的工厂函数
	if len(config.Proxies) == 0 {
		factory = func() (playwright.Browser, error) {
			// 启动Chromium浏览器实例（无代理）
			return pwRuntime.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
				Headless: playwright.Bool(true),  // 无头模式运行
			})
		}
	}

	// 初始化浏览器池
	browserPool, err := NewBrowserPool(factory, config.BrowserPoolSize)
	if err != nil {
		log.Fatalf("failed to init browser pool: %v", err)
	}
	// 应用退出时关闭所有浏览器实例
	defer browserPool.Close()

	// 启动浏览器池监控
	go func() {
		ticker := time.NewTicker(config.MonitoringInterval)
		defer ticker.Stop()
		
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// 更新指标
				UpdatePoolMetrics(browserPool)
				
				// 清理空闲上下文
				browserPool.mu.RLock()
				for _, cp := range browserPool.contexts {
					cp.Cleanup(config.ContextIdleTTL)
				}
				browserPool.mu.RUnlock()
			}
		}
	}()

	// 初始化任务队列和任务执行器
	tasks := make(chan task, config.TaskQueueSize)
	runner := NewTaskRunner(ctx, browserPool)
	
	// 配置任务执行器参数
	runner.TaskTimeout = config.TaskTimeout
	runner.HardTimeout = config.HardTimeout
	runner.MaxRetries = config.MaxRetries

	// 启动WebUI服务
	StartWebUI(config.WebUIAddr, browserPool, proxyPool, tasks)

	// 启动任务工作者
	runner.RunWorkers(config.WorkerCount, tasks)

	// 等待上下文取消信号
	<-ctx.Done()
	// 应用关闭时等待正在进行的任务完成
	log.Println("shutting down: waiting for in-flight tasks")
	close(tasks)
	runner.Wait()
	log.Println("shutdown complete")
}