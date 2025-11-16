package main

import (
	"context"
	"github.com/playwright-community/playwright-go"
)

// CtxRef 浏览器上下文引用，用于标记 BrowserContext 所属的 BrowserPool 索引
type CtxRef struct {
	BrowserIndex int                    // 浏览器在浏览器池中的索引位置
	Ctx          playwright.BrowserContext // 浏览器上下文实例
}

// task 任务函数类型定义，表示一个可执行的任务
type task func(ctx context.Context, page playwright.Page) error

// ProxyPool 代理池，用于管理HTTP代理地址列表
type ProxyPool struct {
	proxies []string // 代理地址列表
	idx     int      // 轮询索引，用于实现轮询算法
}

// NewProxyPool 创建一个新的代理池实例
func NewProxyPool(proxies []string) *ProxyPool {
	return &ProxyPool{proxies: proxies}
}

// Pick 通过轮询算法返回一个代理地址
func (p *ProxyPool) Pick() string {
	// 如果代理列表为空，返回空字符串
	if len(p.proxies) == 0 {
		return ""
	}
	// 使用轮询算法选择代理地址
	proxy := p.proxies[p.idx%len(p.proxies)]
	// 更新索引以供下次选择
	p.idx++
	return proxy
}

// Count 返回当前可用代理数量
func (p *ProxyPool) Count() int {
	return len(p.proxies)
}