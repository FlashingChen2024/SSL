// Package http01provider 提供 HTTP-01 验证的全局管理器
package http01provider

import (
	"sync"
)

var (
	// globalProvider 是全局的 HTTP-01 验证提供者实例
	globalProvider *Provider
	// once 确保 globalProvider 只被初始化一次
	once sync.Once
)

// GetGlobalProvider 获取全局的 HTTP-01 验证提供者实例
// 使用单例模式，确保整个应用程序只有一个 provider 实例
// 这样可以在证书申请过程中共享验证信息
func GetGlobalProvider() *Provider {
	once.Do(func() {
		globalProvider = NewProvider()
	})
	return globalProvider
}

// ResetGlobalProvider 重置全局 provider（主要用于测试）
func ResetGlobalProvider() {
	globalProvider = nil
	once = sync.Once{}
}
