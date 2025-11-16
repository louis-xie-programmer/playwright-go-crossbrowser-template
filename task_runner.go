package main

import (
	"context"
	"log"
	"math/rand"
	"sync"
	"time"
)

// TaskRunner 任务执行器，负责管理和执行任务
type TaskRunner struct {
	BrowserPool *BrowserPool   // 浏览器池引用，用于获取浏览器上下文
	TaskTimeout time.Duration  // 任务超时时间
	HardTimeout time.Duration  // 强制超时时间
	MaxRetries  int            // 最大重试次数
	wg          sync.WaitGroup // 等待组，用于等待所有任务完成
}

// NewTaskRunner 创建一个新的任务执行器实例
func NewTaskRunner(ctx context.Context, pool *BrowserPool) *TaskRunner {
	return &TaskRunner{
		BrowserPool: pool,
		TaskTimeout: 30 * time.Second, // 默认任务超时时间为30秒
		HardTimeout: 60 * time.Second, // 默认强制超时时间为60秒
		MaxRetries:  3,                // 默认最大重试次数为3次
	}
}

// RunWorkers 启动指定数量的工作协程来处理任务
func (tr *TaskRunner) RunWorkers(n int, tasks <-chan task) {
	// 启动n个工作协程
	for i := 0; i < n; i++ {
		// 为每个工作协程启动一个独立的goroutine
		go func(workerID int) {
			// 持续从任务通道中获取任务并执行
			for t := range tasks {
				tr.executeTask(t, workerID)
			}
		}(i)
	}
}

// executeTask 执行单个任务，包含重试机制
func (tr *TaskRunner) executeTask(t task, workerID int) {
	// 初始化尝试次数
	attempts := 0
	startTime := time.Now()

	// 在达到最大重试次数前持续尝试执行任务
	for attempts < tr.MaxRetries {
		attempts++
		// 从浏览器池中租借一个浏览器上下文
		ctxObj, idx, err := tr.BrowserPool.RentContext()
		if err != nil {
			// 如果租借失败，记录错误并继续重试
			log.Printf("worker[%d] rent context error: %v", workerID, err)
			// 增加重试计数器
			TaskRetries.Inc()
			continue
		}

		// 创建带超时的上下文
		ctx, cancel := context.WithTimeout(context.Background(), tr.TaskTimeout)
		// 在浏览器上下文中创建新页面
		page, err := ctxObj.NewPage()
		if err != nil {
			// 如果创建页面失败，取消上下文，归还浏览器上下文并继续重试
			cancel()
			tr.BrowserPool.ReturnContext(CtxRef{BrowserIndex: idx, Ctx: ctxObj})
			log.Printf("worker[%d] create page error: %v", workerID, err)
			// 增加重试计数器
			TaskRetries.Inc()
			continue
		}

		// 创建完成信号通道
		done := make(chan struct{})
		// 启动强制超时监控协程
		go func() {
			select {
			case <-done:
				// 任务正常完成
				return
			case <-time.After(tr.HardTimeout):
				// 达到强制超时时间，强制关闭页面并取消上下文
				log.Printf("worker[%d] hard timeout, force close page", workerID)
				page.Close()
				cancel()
			}
		}()

		// 执行任务
		err = t(ctx, page)
		// 发送完成信号
		close(done)
		// 关闭页面
		page.Close()
		// 取消上下文
		cancel()
		// 将浏览器上下文归还到池中
		tr.BrowserPool.ReturnContext(CtxRef{BrowserIndex: idx, Ctx: ctxObj})

		// 记录任务执行时间
		duration := time.Since(startTime)
		TaskDuration.Observe(duration.Seconds())

		// 如果任务执行成功，直接返回
		if err == nil {
			log.Printf("worker[%d] task completed successfully after %d attempts, took %v", workerID, attempts, duration)
			return
		}

		// 如果任务执行失败，在重试前随机等待一段时间
		log.Printf("worker[%d] task attempt %d failed: %v", workerID, attempts, err)
		if attempts < tr.MaxRetries {
			// 增加重试计数器
			TaskRetries.Inc()
			// 计算退避时间（指数退避）
			backoff := time.Duration(rand.Intn(500)) * time.Millisecond
			time.Sleep(backoff)
		}
	}

	// 所有重试都失败了
	duration := time.Since(startTime)
	log.Printf("worker[%d] task failed after %d attempts, took %v", workerID, attempts, duration)
}

// Wait 等待所有任务完成
func (tr *TaskRunner) Wait() {
	tr.wg.Wait()
}