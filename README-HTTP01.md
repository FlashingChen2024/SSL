# ALLinSSL - HTTP-01 验证版本

> 基于官方版本的修改，添加 **HTTP-01 域名验证**支持，无需配置 DNS 提供商即可申请 SSL 证书

## 🚀 一键部署

```bash
# 使用自动部署脚本（推荐）
bash deploy.sh

# 或使用 Docker Compose
docker-compose up -d
```

## 📦 快速开始

### 方式 1：自动部署脚本

```bash
# 1. 下载或克隆项目
git clone https://github.com/your-username/your-repo.git
cd your-repo

# 2. 运行部署脚本
bash deploy.sh

# 3. 访问管理界面
# 地址: http://your-server-ip:8888/allinssl
# 用户: admin
# 密码: admin123456
```

### 方式 2：Docker Compose

```bash
# 启动服务
docker-compose up -d

# 查看状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

### 方式 3：手动 Docker 命令

```bash
docker run -d \
  --name allinssl \
  -p 8888:8888 \
  -v $(pwd)/data:/www/allinssl/data \
  -e ALLINSSL_USER=admin \
  -e ALLINSSL_PWD=admin123456 \
  -e ALLINSSL_URL=allinssl \
  -e TZ=Asia/Shanghai \
  --restart=unless-stopped \
  allinssl:http01
```

## ✨ 主要特性

- ✅ **HTTP-01 验证** - 无需 DNS 提供商配置
- ✅ **简化申请流程** - 只需域名和邮箱
- ✅ **自动化管理** - 证书自动申请、续期、部署
- ✅ **多 CA 支持** - Let's Encrypt、ZeroSSL、Google 等
- ✅ **Web 可视化** - 直观的证书管理界面

## 📋 使用要求

1. **服务器要求**
   - Linux 服务器（Ubuntu/CentOS/Debian）
   - 至少 512MB 内存
   - 至少 100MB 磁盘空间

2. **网络要求**
   - 服务器具有公网 IP
   - 域名已解析到服务器
   - 防火墙已开放 8888 端口

3. **HTTP-01 验证要求**
   - 域名必须解析到服务器 IP
   - 服务器可从公网访问
   - 不支持通配符证书（如 `*.example.com`）

## 📝 申请证书步骤

1. 登录管理界面：`http://your-server:8888/allinssl`
2. 进入「自动部署」→「工作流」
3. 创建工作流，添加「申请证书」节点
4. 配置节点：
   - 域名：`example.com` 或 `example.com,www.example.com`
   - 邮箱：`your@email.com`
   - CA：选择 Let's Encrypt 或其他
5. 保存并执行工作流

## 🛠️ 常用命令

```bash
# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f allinssl

# 重启服务
docker-compose restart

# 停止服务
docker-compose down

# 更新服务
git pull
docker-compose up -d --build
```

## 🔒 安全建议

- ✅ 首次登录后立即修改密码
- ✅ 配置防火墙规则
- ✅ 定期备份 `data/` 目录
- ✅ 使用 HTTPS 访问管理界面

## 📚 详细文档

- [部署指南](./DEPLOY.md)
- [HTTP-01 验证原理](./HTTP01_VALIDATION_README.md)
- [官方文档](https://allinssl.com)

## 🐛 问题排查

### 问题 1：无法访问管理界面
```bash
# 检查服务状态
docker-compose ps

# 查看日志
docker-compose logs allinssl

# 确认端口是否开放
netstat -tuln | grep 8888
```

### 问题 2：证书申请失败
```bash
# 检查域名解析
dig your-domain +short

# 测试 HTTP 访问
curl http://your-domain:8888/.well-known/acme-challenge/test

# 查看申请日志
docker-compose exec allinssl cat data/logs/allinssl.log
```

### 问题 3：服务无法启动
```bash
# 清理并重新启动
docker-compose down -v
docker-compose up -d
```

## 📄 许可证

本项目基于原项目 [AGPL-3.0](https://github.com/allinssl/allinssl) 许可证开源。

---

**注意**：本版本为修改版本，仅供学习和个人使用。
