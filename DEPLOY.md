# ALLinSSL - HTTP-01 验证版本

这是基于 [allinssl/allinssl](https://github.com/allinssl/allinssl) 的修改版本，添加了 **HTTP-01 域名验证**支持，无需配置 DNS 提供商即可申请 SSL 证书。

## ✨ 主要特性

- ✅ **HTTP-01 验证支持** - 无需 DNS 提供商配置
- ✅ **简化配置** - 只需域名、邮箱即可申请证书
- ✅ **自动化管理** - 证书自动申请、续期、部署
- ✅ **多 CA 支持** - Let's Encrypt, ZeroSSL, Google 等
- ✅ **Web 管理界面** - 可视化证书管理

## 🚀 快速部署（Docker Compose）

### 1. 克隆或下载项目

```bash
# 如果从 GitHub 获取
git clone https://github.com/您的用户名/您的仓库名.git
cd 您的仓库名

# 或直接使用编译好的二进制文件
# 将 allinssl 文件放到服务器目录
```

### 2. 使用 Docker Compose 启动

```bash
# 一键启动
docker-compose up -d

# 查看日志
docker-compose logs -f

# 查看服务状态
docker-compose ps
```

### 3. 访问 Web 界面

服务启动后，使用以下命令获取登录信息：

```bash
# 查看登录地址和账号
docker exec -it allinssl ./allinssl 15

# 查看密码
docker exec -it allinssl ./allinssl 6

# 如果需要修改密码
docker exec -it allinssl ./allinssl 6 "your_new_password"
```

然后在浏览器中访问：
```
http://your-server-ip:8888/安全入口
```

## 🔧 环境变量配置

在 `docker-compose.yml` 中可以配置以下环境变量：

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `ALLINSSL_USER` | 管理员用户名 | `admin` |
| `ALLINSSL_PWD` | 管理员密码 | `admin123456` |
| `ALLINSSL_URL` | 安全入口路径 | `allinssl` |
| `ALLINSSL_PORT` | 服务端口 | `8888` |
| `TZ` | 时区 | `Asia/Shanghai` |

## 📋 HTTP-01 验证要求

使用 HTTP-01 验证申请证书前，请确保：

1. ✅ **域名已解析** - 域名已正确解析到服务器 IP
2. ✅ **端口可访问** - 服务器可从公网访问（端口 8888）
3. ✅ **不支持通配符** - HTTP-01 不支持通配符证书（如 `*.example.com`）
4. ✅ **防火墙配置** - 确保防火墙允许 8888 端口访问

## 📝 申请证书步骤

1. 登录 Web 管理界面
2. 进入"自动部署" -> "工作流"
3. 创建新工作流，添加"申请证书"节点
4. 配置节点：
   - **域名**：填写您的域名（如 `example.com` 或 `example.com,www.example.com`）
   - **邮箱**：填写您的邮箱地址
   - **CA**：选择证书颁发商（推荐 Let's Encrypt）
   - **验证方式**：自动显示为 HTTP-01 验证
5. 保存并执行工作流

## 🔌 使用 Nginx 反向代理（可选）

如果需要使用标准 80 端口，可以启用 Nginx 反向代理：

```bash
# 启动带 Nginx 的服务
docker-compose --profile with-nginx up -d
```

访问地址将变为：`http://your-server-ip/安全入口`

## 📂 数据持久化

数据默认保存在 `./data` 目录：

```bash
# 备份数据
tar -czf allinssl-backup-$(date +%Y%m%d).tar.gz data/

# 恢复数据
tar -xzf allinssl-backup-20250117.tar.gz
```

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

# 停止并删除数据（谨慎使用）
docker-compose down -v

# 进入容器调试
docker exec -it allinssl sh

# 重新构建镜像
docker-compose build --no-cache

# 更新到最新版本
git pull
docker-compose up -d --build
```

## 🔒 安全建议

1. **修改默认密码** - 首次登录后立即修改密码
2. **配置防火墙** - 只开放必要的端口
3. **使用 HTTPS** - 配置 SSL 证书访问管理界面
4. **定期备份** - 定期备份数据目录
5. **更新镜像** - 及时更新到最新版本

## 🆚 与官方版本的区别

### 官方版本
- 使用 DNS-01 验证
- 需要配置 DNS 提供商凭证
- 支持通配符证书

### 本版本（HTTP-01）
- 使用 HTTP-01 验证
- **无需 DNS 提供商配置**
- **不支持通配符证书**
- 更简单易用

## 📚 相关文档

- [官方文档](https://allinssl.com)
- [Docker 部署指南](https://allinssl.com/guide/install.html)
- [HTTP-01 验证原理](./HTTP01_VALIDATION_README.md)

## 🐛 问题反馈

如果遇到问题，请：
1. 检查域名是否正确解析
2. 检查防火墙是否开放端口
3. 查看容器日志：`docker-compose logs -f`
4. 检查服务是否正常运行：`docker-compose ps`

## 📄 许可证

本项目基于原项目 [AGPL-3.0](https://github.com/allinssl/allinssl?tab=AGPL-3.0-1-ov-file) 许可证开源。

---

**注意**：本版本为修改版本，仅供学习和个人使用。生产环境建议使用官方版本。
