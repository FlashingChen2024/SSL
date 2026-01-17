# HTTP-01 验证实现文档

## 概述

本文档描述了 ALLinSSL 项目中从 DNS-01 验证方式迁移到 HTTP-01 验证方式的实现细节。

## 修改内容

### 1. 新增文件

#### `backend/internal/cert/apply/http01provider/provider.go`
HTTP-01 验证提供者的核心实现：
- `Provider` 结构体：维护 ACME 挑战的 token 和 key authorization 映射
- `Present()` 方法：存储验证信息
- `CleanUp()` 方法：清理验证信息
- `Handler()` 方法：返回 HTTP 处理器，响应 ACME 验证请求

#### `backend/internal/cert/apply/http01provider/manager.go`
全局单例管理器：
- `GetGlobalProvider()`：获取全局唯一的 HTTP-01 provider 实例

### 2. 修改的文件

#### `backend/route/route.go`
- 添加了 `http01provider` 包的导入
- 在 `Register()` 函数中注册 ACME HTTP-01 验证路由：
  ```go
  r.GET("/.well-known/acme-challenge/*token", ...)
  ```
  此路由用于响应 ACME 服务器的 HTTP-01 验证请求

#### `backend/internal/cert/apply/apply.go`
- 删除了所有 DNS provider 相关的导入和 `GetDNSProvider()` 函数
- 修改 `Apply()` 函数：
  - 移除了 DNS-01 验证逻辑
  - 添加 HTTP-01 验证逻辑：
    ```go
    http01Provider := http01provider.GetGlobalProvider()
    err = client.Challenge.SetHTTP01Provider(http01Provider)
    ```

## HTTP-01 验证工作原理

### ACME 协议流程

1. **证书申请请求**：客户端向 ACME 服务器申请证书
2. **挑战创建**：ACME 服务器创建 HTTP-01 挑战，返回 token 和 key authorization
3. **Present 阶段**：
   - 客户端调用 `Provider.Present(domain, token, keyAuth)` 存储验证信息
   - 我们的 provider 将信息存储在内存 map 中
4. **验证阶段**：
   - ACME 服务器访问 `http://<domain>/.well-known/acme-challenge/<token>`
   - 我们的 HTTP 路由处理器查询内存 map，返回 key authorization
5. **CleanUp 阶段**：
   - 验证完成后，客户端调用 `Provider.CleanUp()` 清理临时数据

### 代码执行流程

```
用户触发证书申请
    ↓
Apply() 函数执行
    ↓
创建 ACME 客户端 (GetAcmeClient)
    ↓
设置 HTTP-01 验证提供者 (SetHTTP01Provider)
    ↓
请求证书 (Certificate.Obtain)
    ↓
[内部] 调用 Present() 存储 token
    ↓
[内部] ACME 服务器访问 http://<domain>/.well-known/acme-challenge/<token>
    ↓
[路由] 路由处理器响应验证请求
    ↓
[内部] 调用 CleanUp() 清理数据
    ↓
证书申请成功
    ↓
保存证书到数据库 (cert.SaveCert)
```

## 证书格式兼容性

### 数据结构一致性

HTTP-01 验证获取的证书与原 DNS-01 方式获取的证书**完全一致**：

```go
data := map[string]any{
    "cert":       certStr,        // 证书 PEM 格式
    "key":        keyStr,         // 私钥 PEM 格式
    "issuerCert": issuerCertStr,  // 颁发者证书 PEM 格式
}
```

### 数据库存储格式

证书在数据库中的存储方式保持不变：
- `cert` 字段：证书 PEM 格式
- `key` 字段：私钥 PEM 格式
- `issuer_cert` 字段：颁发者证书
- `domains` 字段：域名列表
- 其他字段：创建时间、过期时间等

### 部署兼容性

由于证书格式完全相同，所有现有的部署逻辑无需修改：
- 部署到 CDN（阿里云、腾讯云等）
- 部署到面板（宝塔、1Panel 等）
- 部署到云存储（OSS、COS 等）
- 所有部署函数接收的参数格式不变

## 编译和测试步骤

### 1. 安装 Go 环境

```bash
# 检查 Go 版本（需要 1.24.0+）
go version

# 如果未安装，从官网下载安装
# https://go.dev/dl/
```

### 2. 编译项目

```bash
cd /home/flashingchen/Cli_Code/SSL/allinssl

# 整理依赖
go mod tidy

# 编译
go build -o allinssl ./cmd/main.go

# 如果编译成功，会生成 allinssl 可执行文件
```

### 3. 运行服务

```bash
# 启动服务
./allinssl start

# 或者使用后台运行（Linux）
./allinssl 1

# 查看面板地址和登录信息
./allinssl 15
```

### 4. 测试 HTTP-01 验证

#### 方法 1：通过 Web 界面测试

1. 访问面板地址（默认：`http://localhost:8888/` 或通过 `./allinssl 15` 查看）
2. 登录系统
3. 创建工作流：
   - **申请证书节点**：
     - 填写邮箱
     - 填写域名（确保域名解析到当前服务器）
     - 选择 CA（Let's Encrypt）
     - 选择密钥算法（RSA2048/EC256 等）
   - **部署节点**（可选）：选择部署目标
4. 执行工作流
5. 查看执行日志，应该看到 "使用 HTTP-01 验证方式申请证书" 的日志

#### 方法 2：通过 API 测试

```bash
# 1. 登录获取 token
curl -X POST http://localhost:8888/v1/login/sign \
  -H "Content-Type: application/json" \
  -d '{"username":"your_username","password":"your_password"}'

# 2. 创建并执行工作流
curl -X POST http://localhost:8888/v1/workflow/execute_workflow \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your_token>" \
  -d '{
    "workflow_id": "your_workflow_id",
    "domains": "example.com,www.example.com",
    "email": "your_email@example.com",
    "ca": "Let'\''s Encrypt",
    "algorithm": "RSA2048"
  }'
```

#### 方法 3：手动测试 ACME 验证端点

```bash
# 测试 HTTP-01 验证路由是否正常工作
curl http://localhost:8888/.well-known/acme-challenge/test_token

# 应该返回 404（因为 token 不存在），说明路由已注册
```

### 5. 验证证书部署

如果工作流包含部署节点，检查：
1. 证书是否成功部署到目标平台
2. 部署平台显示的证书信息是否正确
3. 证书的域名和有效期是否正确

## 重要注意事项

### 1. 域名解析要求

使用 HTTP-01 验证时：
- 域名必须解析到运行 ALLinSSL 服务器的 IP 地址
- 确保服务器的 80 端口或 8888 端口可从公网访问
- 如果使用了反向代理（如 Nginx），需要配置代理规则：

```nginx
# Nginx 配置示例
location /.well-known/acme-challenge/ {
    proxy_pass http://localhost:8888;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
}
```

### 2. 防火墙设置

确保以下端口可访问：
- **8888**：ALLinSSL 默认端口（可通过配置修改）
- 如果使用反向代理，确保 80/443 端口开放

### 3. 与 DNS-01 的差异

| 特性 | DNS-01 | HTTP-01 |
|------|--------|---------|
| 验证方式 | DNS TXT 记录 | HTTP 文件访问 |
| 需要的权限 | DNS API 权限 | 服务器 HTTP 访问 |
| 通配符证书 | ✅ 支持 | ❌ 不支持 |
| 适用场景 | 任意域名 | 域名解析到当前服务器 |

**重要**：HTTP-01 **不支持通配符证书**（如 `*.example.com`）。如果需要通配符证书，请使用 DNS-01 验证。

### 4. 回退到 DNS-01

如果需要回退到 DNS-01 验证：
1. 恢复 `apply.go` 中的 DNS 相关代码
2. 移除 HTTP-01 provider 相关代码
3. 恢复 `GetDNSProvider()` 函数

## 代码审查要点

### 安全性
- ✅ HTTP-01 provider 使用线程安全的 sync.RWMutex
- ✅ 验证数据仅存储在内存中，程序重启后自动清空
- ✅ 路由处理器不暴露敏感信息

### 性能
- ✅ 使用内存 map 存储，查询效率高（O(1)）
- ✅ 验证完成后立即清理，无内存泄漏风险

### 可维护性
- ✅ 代码注释清晰，关键逻辑有说明
- ✅ 使用单例模式，避免重复创建 provider
- ✅ 遵循 Go 语言最佳实践

## 常见问题

### Q1: 编译错误 "undefined: http01provider"

**原因**：Go 模块缓存未更新

**解决**：
```bash
go mod tidy
go clean -modcache
go mod download
```

### Q2: 证书申请失败 "400 urn:ietf:params:acme:error:connection"

**原因**：ACME 服务器无法访问验证端点

**解决**：
1. 检查域名是否正确解析到服务器 IP
2. 检查防火墙是否开放端口
3. 测试：`curl http://your-domain/.well-known/acme-challenge/test`

### Q3: 可以同时使用 DNS-01 和 HTTP-01 吗？

**当前实现**：已完全替换为 HTTP-01，不支持 DNS-01

**如需支持**：需要修改代码，根据配置动态选择验证方式

## 技术支持

如遇问题，请检查：
1. 服务日志：`tail -f data/logs/allinssl.log`
2. 工作流执行日志：在 Web 界面的"执行日志"中查看
3. 系统要求：
   - Go 1.24.0+
   - 域名已解析到服务器
   - 服务器可从公网访问

---

**实施日期**：2025-01-17
**版本**：1.1.2
**实施人**：Claude Code Assistant
