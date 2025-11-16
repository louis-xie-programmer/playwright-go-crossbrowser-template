package main

// ProfilePool 配置文件池，用于管理浏览器配置文件
type ProfilePool struct {
	profiles []string // 配置文件路径列表
}

// NewProfilePool 创建一个新的配置文件池实例
func NewProfilePool(profiles []string) *ProfilePool {
	return &ProfilePool{profiles: profiles}
}