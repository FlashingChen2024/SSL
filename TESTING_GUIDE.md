# HTTP-01 验证测试指南

## 🎉 服务已成功启动！

### 服务信息

- **内网地址**: http://192.168.0.103:35105/6hFBI2yt
- **用户名**: admin
- **密码**: ********
- **端口**: 35105
- **安全入口**: /6hFBI2yt

### ✅ 验证状态

- [x] Go 1.24.0 安装成功
- [x] 项目编译成功（49MB）
- [x] HTTP-01 验证路由已注册
- [x] Web 服务正在运行
- [x] 调度器已启动
- [x] ACME 验证端点可访问

---

## 🚀 快速测试步骤

### 方式 1：Web 界面测试（推荐）

1. **访问 Web 面板**
   ```
   http://192.168.0.103:35105/6hFBI2yt
   ```

2. **登录系统**
   - 用户名：`admin`
   - 密码：（查看密码命令：`./allinssl 6`）

3. **创建工作流**
   - 点击"工作流" -> "创建工作流"
   - 添加"申请证书"节点：
     ```
     - 邮箱：your_email@example.com
     - 域名：example.com（确保解析到当前服务器）
     - CA：Let's Encrypt
     - 密钥算法：RSA2048
     ```
   - （可选）添加部署节点

4. **执行工作流**
   - 点击"执行"按钮
   - 查看执行日志，应该看到"使用 HTTP-01 验证方式申请证书"

5. **验证证书**
   - 检查证书列表，查看新申请的证书
   - 验证证书的域名和有效期

### 方式 2：命令行测试

#### 测试 HTTP-01 验证端点

```bash
# 测试验证路由（返回 404 表示路由正常，但 token 不存在）
curl http://192.168.0.103:35105/.well-known/acme-challenge/test_token

# 预期返回：
# <html>
# <head><title>404 Not Found</title></head>
# <body>
# <center><h1>404 Not Found</h1></center>
# </body>
# </html>
```

#### 查看服务日志

```bash
# 实时查看日志
tail -f data/logs/allinssl.log

# 查看最近的日志
tail -100 data/logs/allinssl.log
```

#### 服务管理命令

```bash
# 查看服务状态和登录信息
./allinssl 15

# 停止服务
./allinssl 2

# 启动服务
./allinssl start

# 重启服务
./allinssl 3

# 查看所有命令
./allinssl help
```

---

## 📋 HTTP-01 验证要求

### ⚠️ 重要前提条件

1. **域名解析**
   - 测试域名必须解析到服务器 IP：`192.168.0.103`
   - 可以使用 A 记录或 CNAME

2. **网络访问**
   - 服务器必须能从公网访问（端口 35105）
   - 或者域名仅在内网使用

3. **不支持通配符**
   - HTTP-01 **不支持**通配符证书（如 `*.example.com`）
   - 每个子域名需要单独申请证书

### 示例配置

#### 场景 1：使用真实域名

```bash
# 1. 确保 DNS 解析已配置
dig example.com +short
# 应该返回：192.168.0.103 或服务器的公网 IP

# 2. 测试 HTTP 访问
curl http://example.com:35105/.well-known/acme-challenge/test
```

#### 场景 2：使用内网测试域名

```bash
# 1. 修改 /etc/hosts（Linux/Mac）或 C:\Windows\System32\drivers\etc\hosts（Windows）
echo "192.168.0.103 test.local" >> /etc/hosts

# 2. 测试访问
curl http://test.local:35105/.well-known/acme-challenge/test
```

#### 场景 3：使用反向代理（Nginx）

如果您的域名使用 80 端口，可以配置 Nginx 反向代理：

```nginx
server {
    listen 80;
    server_name example.com;

    # ACME HTTP-01 验证
    location /.well-known/acme-challenge/ {
        proxy_pass http://localhost:35105;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    # 其他配置...
}
```

---

## 🔍 调试和故障排除

### 1. 证书申请失败

**问题**: ACME 服务器无法访问验证端点

**解决方案**:
```bash
# 检查端口是否开放
netstat -tuln | grep 35105

# 测试从外部访问
curl http://your-domain:35105/.well-known/acme-challenge/test

# 检查防火墙
sudo ufw status
sudo ufw allow 35105/tcp
```

### 2. 域名解析问题

**问题**: 域名未正确解析

**解决方案**:
```bash
# 检查 DNS 解析
dig your-domain +short
nslookup your-domain

# 查看本地 DNS 缓存
systemd-resolve --statistics
```

### 3. 权限问题

**问题**: 无法绑定端口

**解决方案**:
```bash
# 使用非特权端口（>= 1024）
./allinssl 7  # 修改端口号

# 或使用 sudo 启动（不推荐）
sudo ./allinssl start
```

---

## 📊 测试检查清单

### 证书申请测试

- [ ] 域名已解析到服务器 IP
- [ ] 服务器端口可从公网访问
- [ ] HTTP-01 验证端点响应正常（返回 404）
- [ ] 工作流配置正确（邮箱、域名、CA）
- [ ] 执行日志显示"使用 HTTP-01 验证方式"
- [ ] 证书申请成功
- [ ] 证书保存在数据库中
- [ ] 证书可下载查看

### 证书部署测试（如配置）

- [ ] 部署节点配置正确
- [ ] 部署凭证有效
- [ ] 证书成功部署到目标平台
- [ ] 目标平台显示新证书

---

## 📖 相关文档

- **实现原理**: `HTTP01_VALIDATION_README.md`
- **修改总结**: `CHANGES_SUMMARY.md`
- **官方文档**: https://allinssl.com/

---

## 🆘 获取帮助

### 查看详细日志

```bash
# 应用日志
tail -f data/logs/allinssl.log

# 工作流执行日志
# 在 Web 界面 -> 工作流 -> 执行日志
```

### 重新编译

```bash
# 修改代码后重新编译
/usr/local/go/bin/go build -o allinssl ./cmd/main.go

# 重启服务
./allinssl 3
```

### 重置配置

```bash
# 重新生成密码
./allinssl 6

# 修改安全入口
./allinssl 4 /new-path

# 修改端口
./allinssl 7 8888
```

---

## ✨ 成功标志

当您看到以下内容时，说明 HTTP-01 验证已成功实现：

1. ✅ 编译成功，无错误
2. ✅ 服务启动，HTTP-01 路由已注册
3. ✅ 日志中显示："HTTP-01 验证提供者已设置"
4. ✅ ACME 服务器可以访问 `/.well-known/acme-challenge/` 路径
5. ✅ 证书申请成功并保存到数据库
6. ✅ 证书可以正常部署和使用

**恭喜！HTTP-01 验证已成功集成到 ALLinSSL 项目中！** 🎊

---

**生成时间**: 2025-01-17
**服务状态**: 运行中
**PID**: 查看命令: `cat data/pid`
