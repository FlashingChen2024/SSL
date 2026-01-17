// Package http01provider 提供 HTTP-01 验证方式的实现
// 用于 ACME 证书申请时的域名验证
package http01provider

import (
	"fmt"
	"net/http"
	"sync"
)

// Provider 实现 HTTP-01 验证提供者
// 它维护一个内存存储，用于临时存储 ACME 挑战验证信息
type Provider struct {
	mu     sync.RWMutex
	tokens map[string]string // token -> key authorization
}

// NewProvider 创建一个新的 HTTP-01 验证提供者
func NewProvider() *Provider {
	return &Provider{
		tokens: make(map[string]string),
	}
}

// Present 实现 challenge.Provider 的 Present 方法
// 在验证阶段，ACME 客户端会调用此方法将 token 和 key authorization 存储起来
// 这样 HTTP 服务器就可以通过 /.well-known/acme-challenge/<token> 返回验证信息
func (p *Provider) Present(domain, token, keyAuth string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.tokens[token] = keyAuth
	return nil
}

// CleanUp 实现 challenge.Provider 的 CleanUp 方法
// 验证完成后，清理存储的 token 信息
func (p *Provider) CleanUp(domain, token, keyAuth string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	delete(p.tokens, token)
	return nil
}

// GetKeyAuthorization 获取指定 token 的 key authorization
// 供 HTTP 处理器使用，响应 ACME 验证请求
func (p *Provider) GetKeyAuthorization(token string) (string, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	keyAuth, ok := p.tokens[token]
	return keyAuth, ok
}

// Handler 返回一个 HTTP 处理器，用于处理 ACME HTTP-01 验证请求
// 该处理器会响应 /.well-known/acme-challenge/<token> 路径的请求
func (p *Provider) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 从 URL 路径中提取 token
		// 路径格式: /.well-known/acme-challenge/<token>
		token := r.URL.Path[len("/.well-known/acme-challenge/"):]
		if token == "" {
			http.Error(w, "Token not found", http.StatusNotFound)
			return
		}

		// 获取对应的 key authorization
		keyAuth, ok := p.GetKeyAuthorization(token)
		if !ok {
			http.Error(w, "Token not found", http.StatusNotFound)
			return
		}

		// 返回纯文本的 key authorization
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, keyAuth)
	}
}
