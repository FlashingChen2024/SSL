# 🎯 完整部署指南

## ✅ 已完成的准备工作

我已经为您创建了以下 Docker 部署文件：

### 1. Docker 配置文件
- ✅ `Dockerfile.http01` - Docker 镜像构建文件
- ✅ `docker-compose.yml` - Docker Compose 配置
- ✅ `nginx.conf` - Nginx 反向代理配置（可选）
- ✅ `.dockerignore` - Docker 构建优化

### 2. 部署脚本和文档
- ✅ `deploy.sh` - 一键自动部署脚本
- ✅ `DEPLOY.md` - 详细部署文档
- ✅ `README-HTTP01.md` - 项目说明
- ✅ `CLAUDE.md` - 开发者指南（已更新）

---

## 🚀 方案一：本地部署（当前环境）

如果您想直接在当前服务器上运行：

### 步骤 1：使用自动部署脚本

```bash
cd /home/flashingchen/Cli_Code/SSL/allinssl

# 运行自动部署脚本
bash deploy.sh
```

### 步骤 2：访问管理界面

```
访问地址: http://192.168.0.103:8888/allinssl
用户名: admin
密码: admin123456
```

### 步骤 3：修改密码

```bash
# 修改管理员密码
docker exec -it allinssl ./allinssl 6 "your_secure_password"
```

---

## 🐳 方案二：生产环境 Docker Compose 部署

### 部署步骤

#### 1. 将项目上传到服务器

```bash
# 在本地打包项目
tar -czf allinssl-http01.tar.gz \
  Dockerfile.http01 \
  docker-compose.yml \
  nginx.conf \
  deploy.sh \
  DEPLOY.md \
  backend/ \
  cmd/ \
  go.mod \
  go.sum \
  plugins/ \
  script/ \
  static/

# 上传到服务器
scp allinssl-http01.tar.gz root@your-server:/tmp/
```

#### 2. 在服务器上解压并部署

```bash
# SSH 登录服务器
ssh root@your-server

# 解压文件
cd /opt
mkdir -p allinssl
cd allinssl
tar -xzf /tmp/allinssl-http01.tar.gz

# 运行部署脚本
bash deploy.sh
```

#### 3. 配置防火墙

```bash
# 开放 8888 端口
firewall-cmd --permanent --add-port=8888/tcp
firewall-cmd --reload

# 或使用 iptables
iptables -I INPUT -p tcp --dport 8888 -j ACCEPT
iptables-save
```

#### 4. 配置域名解析

在您的域名管理后台添加 A 记录：
```
allinssl.yourdomain.com  A  ->  您的服务器IP
```

#### 5. 访问服务

```
http://allinssl.yourdomain.com:8888/allinssl
```

---

## 🎯 方案三：推送到 GitHub 后部署

### 步骤 1：创建 GitHub 仓库

访问 https://github.com/new 创建新仓库，例如：`allinssl-http01`

### 步骤 2：准备代码

```bash
cd /home/flashingchen/Cli_Code/SSL/allinssl

# 添加新的远程仓库
git remote add myrepo https://github.com/your-username/allinssl-http01.git

# 或者使用 SSH
git remote add myrepo git@github.com:your-username/allinssl-http01.git

# 提交当前修改
git add -A
git commit -m "feat: 添加 HTTP-01 验证支持和 Docker 部署配置"
```

### 步骤 3：推送到 GitHub

```bash
# 推送到您的新仓库
git push myrepo main
```

### 步骤 4：在服务器上克隆并部署

```bash
# 克隆仓库
git clone https://github.com/your-username/allinssl-http01.git
cd allinssl-http01

# 运行部署脚本
bash deploy.sh
```

---

## 📋 最终的 Docker Compose 命令

### 基础部署（推荐）

```bash
docker-compose up -d
```

这将启动：
- ALLinSSL 服务（端口 8888）
- 数据持久化到 `./data` 目录
- 日志输出到 `./logs` 目录

### 带反向代理的部署

```bash
docker-compose --profile with-nginx up -d
```

这将额外启动：
- Nginx 反向代理（端口 80）
- 自动转发 ACME 验证请求

### 完整配置示例

```yaml
version: '3.8'

services:
  allinssl:
    build:
      context: .
      dockerfile: Dockerfile.http01
    image: allinssl:http01
    container_name: allinssl
    ports:
      - "8888:8888"
    environment:
      - TZ=Asia/Shanghai
      - ALLINSSL_USER=admin
      - ALLINSSL_PWD=admin123456
      - ALLINSSL_URL=allinssl
      - ALLINSSL_PORT=8888
    volumes:
      - ./data:/www/allinssl/data
      - ./logs:/www/allinssl/logs
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8888/"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s

networks:
  default:
    name: allinssl-network
```

保存为 `docker-compose.yml` 后运行：
```bash
docker-compose up -d
```

---

## 🔧 环境变量说明

| 变量 | 必填 | 默认值 | 说明 |
|------|------|--------|------|
| `ALLINSSL_USER` | 否 | `admin` | 管理员用户名 |
| `ALLINSSL_PWD` | 否 | `admin123456` | 管理员密码 |
| `ALLINSSL_URL` | 否 | `allinssl` | 安全入口路径 |
| `ALLINSSL_PORT` | 否 | `8888` | 服务监听端口 |
| `TZ` | 否 | `Asia/Shanghai` | 时区设置 |

---

## 📊 部署后验证

### 1. 检查服务状态

```bash
# 查看容器状态
docker-compose ps

# 预期输出：
# NAME                COMMAND             SERVICE     STATUS
# allinssl            "/www/allinssl/..."  allinssl    Up 30 seconds (healthy)
```

### 2. 检查服务日志

```bash
docker-compose logs -f allinssl

# 预期看到：
# 调度器启动成功
# web服务正在运行...
# HTTP-01 验证提供者已设置
```

### 3. 测试访问

```bash
# 测试管理界面
curl -I http://localhost:8888/allinssl

# 预期输出：
# HTTP/1.1 200 OK
# 或
# HTTP/1.1 302 Found (重定向到登录页)
```

### 4. 测试 HTTP-01 验证端点

```bash
# 测试 ACME 验证端点（应该返回 404，因为 token 不存在）
curl http://localhost:8888/.well-known/acme-challenge/test_token

# 预期输出：
# <html><head><title>404 Not Found</title></head>
```

---

## 🎉 成功标志

当您看到以下内容时，说明部署成功：

1. ✅ 容器状态为 `Up` 且 `healthy`
2. ✅ 日志中显示 "HTTP-01 验证提供者已设置"
3. ✅ 可以访问 `http://your-server:8888/allinssl`
4. ✅ 可以使用 admin/admin123456 登录
5. ✅ ACME 验证端点响应正常（返回 404）

---

## 📞 下一步操作

1. **访问管理界面**：`http://your-server:8888/allinssl`

2. **修改默认密码**：
   ```bash
   docker exec -it allinssl ./allinssl 6 "your_secure_password"
   ```

3. **配置域名解析**：确保域名指向服务器 IP

4. **创建工作流**：
   - 进入"自动部署" → "工作流"
   - 添加"申请证书"节点
   - 配置域名、邮箱、CA
   - 执行工作流

5. **监控日志**：
   ```bash
   docker-compose logs -f
   ```

---

## 🆘 常见问题

### Q: 如何修改端口？

A: 编辑 `docker-compose.yml`，修改 `- "8888:8888"` 为 `- "新端口:8888"`

### Q: 如何备份数据？

A: 备份 `data/` 目录：
```bash
tar -czf backup-$(date +%Y%m%d).tar.gz data/
```

### Q: 如何更新到最新版本？

A:
```bash
git pull
docker-compose down
docker-compose up -d --build
```

### Q: 忘记密码怎么办？

A:
```bash
# 重置密码为新密码
docker exec -it allinssl ./allinssl 6 "new_password"
```

---

**祝您使用愉快！** 🎊

如有问题，请查看 `DEPLOY.md` 或 `README-HTTP01.md` 获取更多帮助。
