package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// StartWebUI 启动Web用户界面服务
func StartWebUI(addr string, bp *BrowserPool, pp *ProxyPool, tasks chan task) {
	// 创建Gin路由器实例
	r := gin.Default()

	// 健康检查端点，返回服务健康状态
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 代理计数端点，返回当前可用代理数量
	r.GET("/proxy_count", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"available_proxies": pp.Count()})
	})

	// 浏览器池状态端点
	r.GET("/browser_pool_status", func(c *gin.Context) {
		bp.mu.RLock()
		browserCount := len(bp.browsers)
		contextPools := make([]map[string]interface{}, len(bp.contexts))
		for i, cp := range bp.contexts {
			contextPools[i] = map[string]interface{}{
				"index":     i,
				"size":      cp.Size(),
				"available": cp.Available(),
			}
		}
		bp.mu.RUnlock()

		c.JSON(http.StatusOK, gin.H{
			"browser_count": browserCount,
			"context_pools": contextPools,
		})
	})

	// 任务入队端点，将新任务添加到任务队列中
	r.POST("/enqueue", func(c *gin.Context) {
		// 尝试将任务发送到任务通道
		select {
		case tasks <- ExampleTask:
			c.JSON(http.StatusOK, gin.H{"status": "enqueued"})
		default:
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "queue full"})
		}
	})

	// 启动HTTP服务器
	go func() {
		if err := r.Run(addr); err != nil {
			// 记录服务器启动错误
		}
	}()
}