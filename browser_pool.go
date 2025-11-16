package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/playwright-community/playwright-go"
	"sync"
	"time"
)

// BrowserPool 浏览器池，用于管理多个浏览器实例及其上下文
type BrowserPool struct {
	mu       sync.RWMutex                       // 读写互斥锁，保护共享资源的并发访问
	browsers []playwright.Browser               // 浏览器实例数组，存储池中的所有浏览器实例
	contexts []*ContextPool                     // 上下文池数组，每个浏览器对应一个上下文池
	idx      int                                // 索引计数器，用于轮询分配浏览器实例
	factory  func() (playwright.Browser, error) // 工厂函数，用于创建新的浏览器实例
}

// NewBrowserPool 创建一个新的浏览器池实例
func NewBrowserPool(factory func() (playwright.Browser, error), initial int) (*BrowserPool, error) {
	// 创建浏览器池实例
	p := &BrowserPool{factory: factory}

	// 根据initial参数初始化指定数量的浏览器实例
	for i := 0; i < initial; i++ {
		// 使用工厂函数创建浏览器实例
		b, err := factory()
		if err != nil {
			// 如果创建失败，返回错误
			return nil, fmt.Errorf("failed to create browser %d: %w", i, err)
		}
		// 将创建的浏览器实例添加到浏览器数组中
		p.browsers = append(p.browsers, b)
		// 为每个浏览器创建对应的上下文池，初始容量为5
		contextPool := NewContextPool(b, 5)
		p.contexts = append(p.contexts, contextPool)
	}
	// 返回初始化完成的浏览器池
	return p, nil
}

// RentContext 以轮询方式从池中获取一个浏览器上下文
func (p *BrowserPool) RentContext() (playwright.BrowserContext, int, error) {
	// 使用读锁保护共享资源
	p.mu.RLock()

	// 检查是否有可用的浏览器实例
	if len(p.browsers) == 0 {
		p.mu.RUnlock()
		// 如果没有可用浏览器，返回错误
		return nil, -1, errors.New("no browsers available")
	}

	// 使用轮询算法选择浏览器实例索引
	i := p.idx % len(p.browsers)
	// 获取选中浏览器对应的上下文池（不需要更新idx，因为只读）
	cp := p.contexts[i]
	// 解锁，允许其他goroutine访问
	p.mu.RUnlock()

	// 从上下文池中租借一个上下文
	ctx, err := cp.Rent()
	if err != nil {
		return nil, -1, fmt.Errorf("failed to rent context from browser %d: %w", i, err)
	}

	// 再次加锁仅为了更新idx
	p.mu.Lock()
	// 更新索引计数器，确保下次选择下一个浏览器实例
	p.idx = (p.idx + 1) % len(p.browsers)
	p.mu.Unlock()

	// 返回获取到的上下文、浏览器索引和可能的错误
	return ctx, i, nil
}

// ReturnContext 将浏览器上下文归还到池中
func (p *BrowserPool) ReturnContext(ref CtxRef) {
	// 使用读锁保护共享资源
	p.mu.RLock()
	defer p.mu.RUnlock()

	// 检查浏览器索引是否有效
	if ref.BrowserIndex < 0 || ref.BrowserIndex >= len(p.contexts) {
		// 索引无效，记录警告但不中断程序
		return
	}

	// 根据引用中的浏览器索引获取对应的上下文池
	cp := p.contexts[ref.BrowserIndex]
	// 将上下文归还到对应的上下文池中
	cp.Return(ref.Ctx)
}

// Close 关闭池中的所有浏览器实例
func (p *BrowserPool) Close() {
	// 使用读锁遍历所有浏览器实例
	p.mu.RLock()
	browsers := make([]playwright.Browser, len(p.browsers))
	copy(browsers, p.browsers)
	p.mu.RUnlock()

	// 遍历所有浏览器实例并关闭它们
	for _, b := range browsers {
		if err := b.Close(); err != nil {
			// 记录关闭错误但继续关闭其他浏览器
		}
	}
}

// Monitor 对浏览器池执行定期健康检查
func (p *BrowserPool) Monitor(ctx context.Context, interval time.Duration) {
	// 创建定时器，按指定间隔触发
	ticker := time.NewTicker(interval)
	// 函数退出时停止定时器
	defer ticker.Stop()

	// 无限循环，直到上下文被取消
	for {
		select {
		case <-ctx.Done():
			// 当上下文被取消时，退出监控循环
			return
		case <-ticker.C:
			// 定期间隔到达时执行的逻辑
			// TODO: 可加健康检查逻辑
		}
	}
}