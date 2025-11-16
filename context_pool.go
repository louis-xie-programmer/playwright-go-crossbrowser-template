package main

import (
	"errors"
	"fmt"
	"github.com/playwright-community/playwright-go"
	"sync"
	"time"
)

// ContextWrapper 浏览器上下文包装器，包含上下文实例及其状态信息
type ContextWrapper struct {
	Ctx      playwright.BrowserContext // 浏览器上下文实例
	Busy     bool                      // 是否正在使用中
	LastUsed time.Time                 // 最后使用时间，用于清理空闲连接
}

// ContextPool 浏览器上下文池，管理特定浏览器的所有上下文实例
type ContextPool struct {
	mu       sync.Mutex         // 互斥锁，保护共享资源并发访问
	browser  playwright.Browser // 关联的浏览器实例
	contexts []*ContextWrapper  // 上下文包装器数组
	maxCtx   int                // 最大上下文数量限制
}

// NewContextPool 创建一个新的上下文池实例
func NewContextPool(browser playwright.Browser, max int) *ContextPool {
	return &ContextPool{browser: browser, maxCtx: max}
}

// Rent 从上下文池中租借一个可用的浏览器上下文
func (p *ContextPool) Rent() (playwright.BrowserContext, error) {
	// 加锁确保线程安全
	p.mu.Lock()
	defer p.mu.Unlock()
	
	// 遍历现有上下文，查找未被使用的上下文
	for _, cw := range p.contexts {
		if !cw.Busy {
			// 标记为使用中并更新最后使用时间
			cw.Busy = true
			cw.LastUsed = time.Now()
			return cw.Ctx, nil
		}
	}
	
	// 如果没有空闲上下文且未达到最大数量限制，则创建新上下文
	if len(p.contexts) < p.maxCtx {
		// 创建新的浏览器上下文
		c, err := p.browser.NewContext()
		if err != nil {
			return nil, fmt.Errorf("failed to create new browser context: %w", err)
		}
		// 包装新创建的上下文并加入池中
		cw := &ContextWrapper{Ctx: c, Busy: true, LastUsed: time.Now()}
		p.contexts = append(p.contexts, cw)
		return c, nil
	}
	
	// 如果已达到最大上下文数量且都正在使用中，返回错误
	return nil, errors.New("no available contexts")
}

// Return 将浏览器上下文归还到池中
func (p *ContextPool) Return(ctx playwright.BrowserContext) {
	// 加锁确保线程安全
	p.mu.Lock()
	defer p.mu.Unlock()
	
	// 查找对应的上下文包装器并标记为空闲状态
	for _, cw := range p.contexts {
		if cw.Ctx == ctx {
			cw.Busy = false
			cw.LastUsed = time.Now()
			return
		}
	}
	// 如果没有找到对应的上下文，可能是非法的上下文，记录警告
}

// Cleanup 清理超过空闲时间的上下文
func (p *ContextPool) Cleanup(idleTTL time.Duration) {
	// 加锁确保线程安全
	p.mu.Lock()
	defer p.mu.Unlock()
	
	// 获取当前时间用于计算空闲时间
	now := time.Now()
	// 创建新的切片用于保存需要保留的上下文
	kept := p.contexts[:0]
	
	// 遍历所有上下文
	for _, cw := range p.contexts {
		// 如果上下文空闲且超过TTL，则关闭并清理它
		if !cw.Busy && now.Sub(cw.LastUsed) > idleTTL {
			// 关闭上下文
			if err := cw.Ctx.Close(); err != nil {
				// 记录关闭错误但继续处理其他上下文
			}
			continue
		}
		// 保留仍在使用或未超时的上下文
		kept = append(kept, cw)
	}
	
	// 更新上下文列表
	p.contexts = kept
}

// Size 返回池中上下文的数量
func (p *ContextPool) Size() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.contexts)
}

// Available 返回可用（非忙碌）上下文的数量
func (p *ContextPool) Available() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	count := 0
	for _, cw := range p.contexts {
		if !cw.Busy {
			count++
		}
	}
	return count
}