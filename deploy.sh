#!/bin/bash

# ALLinSSL HTTP-01 版本 - 一键部署脚本

set -e

echo "========================================="
echo "  ALLinSSL HTTP-01 验证版本 - 部署脚本"
echo "========================================="
echo ""

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# 检查 Docker
echo -e "${YELLOW}[1/6]${NC} 检查 Docker 环境..."
if ! command -v docker &> /dev/null; then
    echo -e "${RED}错误: 未安装 Docker${NC}"
    echo "请先安装 Docker: https://docs.docker.com/get-docker/"
    exit 1
fi

if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
    echo -e "${RED}错误: 未安装 Docker Compose${NC}"
    echo "请先安装 Docker Compose: https://docs.docker.com/compose/install/"
    exit 1
fi

echo -e "${GREEN}✓ Docker 环境检查通过${NC}"
echo ""

# 检查端口占用
echo -e "${YELLOW}[2/6]${NC} 检查端口 8888..."
if netstat -tuln 2>/dev/null | grep -q ':8888 ' || ss -tuln 2>/dev/null | grep -q ':8888 '; then
    echo -e "${YELLOW}警告: 端口 8888 已被占用${NC}"
    read -p "是否继续部署？(y/N): " -n 1 -r
    echo
    if ! [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "部署已取消"
        exit 1
    fi
fi
echo -e "${GREEN}✓ 端口检查通过${NC}"
echo ""

# 创建数据目录
echo -e "${YELLOW}[3/6]${NC} 创建数据目录..."
mkdir -p data logs
echo -e "${GREEN}✓ 数据目录创建完成${NC}"
echo ""

# 构建镜像
echo -e "${YELLOW}[4/6]${NC} 构建 Docker 镜像（首次运行可能需要几分钟）..."
if command -v docker-compose &> /dev/null; then
    docker-compose build
else
    docker compose build
fi
echo -e "${GREEN}✓ 镜像构建完成${NC}"
echo ""

# 启动服务
echo -e "${YELLOW}[5/6]${NC} 启动服务..."
if command -v docker-compose &> /dev/null; then
    docker-compose up -d
else
    docker compose up -d
fi
echo -e "${GREEN}✓ 服务启动完成${NC}"
echo ""

# 等待服务就绪
echo -e "${YELLOW}[6/6]${NC} 等待服务就绪..."
sleep 5

# 显示登录信息
echo ""
echo "========================================="
echo -e "${GREEN}  🎉 部署完成！${NC}"
echo "========================================="
echo ""
echo "服务信息："
echo "  访问地址: http://$(hostname -I | awk '{print $1}'):8888"
echo "  用户名: admin"
echo "  密码: admin123456"
echo ""
echo "常用命令："
echo "  查看日志: docker-compose logs -f"
echo "  重启服务: docker-compose restart"
echo "  停止服务: docker-compose down"
echo ""
echo "首次使用请："
echo "  1. 访问上述地址"
echo "  2. 使用 admin/admin123456 登录"
echo "  3. 建议立即修改密码"
echo ""
echo "申请证书前请确保："
echo "  ✓ 域名已解析到服务器"
echo "  ✓ 服务器可从公网访问"
echo "  ✓ 防火墙已开放 8888 端口"
echo ""
echo "详细文档请查看: DEPLOY.md"
echo "========================================="
