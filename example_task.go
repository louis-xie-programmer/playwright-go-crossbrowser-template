package main

import (
	"context"
	"github.com/playwright-community/playwright-go"
	"log"
	"time"
)

// ExampleTask 演示如何实现一个任务
func ExampleTask(ctx context.Context, page playwright.Page) error {
	// 设置视口大小
	if err := page.SetViewportSize(1920, 1080); err != nil {
		return err
	}

	// 导航到网站
	if _, err := page.Goto("https://www.baidu.com", playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
	}); err != nil {
		return err
	}

	// 等待一段时间观察页面
	time.Sleep(2 * time.Second)

	// 截图
	if _, err := page.Screenshot(playwright.PageScreenshotOptions{
		Path: playwright.String("example.png"),
	}); err != nil {
		return err
	}

	// 获取页面标题
	title, err := page.Title()
	if err != nil {
		return err
	}

	// 这里可以添加更多任务逻辑，例如表单填写、点击按钮等...

	log.Printf("Page title: %s", title)
	return nil
}
