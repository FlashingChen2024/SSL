#!/bin/bash

# HTTP-01 验证测试脚本
# 用于快速编译和测试 ALLinSSL 的 HTTP-01 验证功能

set -e

echo "========================================"
echo "ALLinSSL HTTP-01 验证测试脚本"
echo "========================================"
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查 Go 环境
echo -e "${YELLOW}[1/6] 检查 Go 环境...${NC}"
if ! command -v go &> /dev/null; then
    echo -e "${RED}错误: 未找到 Go 命令${NC}"
    echo "请安装 Go 1.24.0 或更高版本"
    echo "下载地址: https://go.dev/dl/"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}')
echo -e "${GREEN}✓ Go 版本: $GO_VERSION${NC}"
echo ""

# 检查 Go 版本是否满足要求
echo -e "${YELLOW}[2/6] 检查 Go 版本要求...${NC}"
REQUIRED_MAJOR=1
REQUIRED_MINOR=24

CURRENT_MAJOR=$(echo $GO_VERSION | sed 's/go//' | cut -d'.' -f1)
CURRENT_MINOR=$(echo $GO_VERSION | sed 's/go//' | cut -d'.' -f2)

if [ "$CURRENT_MAJOR" -lt "$REQUIRED_MAJOR" ] || ([ "$CURRENT_MAJOR" -eq "$REQUIRED_MAJOR" ] && [ "$CURRENT_MINOR" -lt "$REQUIRED_MINOR" ]); then
    echo -e "${RED}错误: Go 版本过低${NC}"
    echo "当前版本: $GO_VERSION"
    echo "要求版本: go$REQUIRED_MAJOR.$REQUIRED_MINOR 或更高"
    exit 1
fi

echo -e "${GREEN}✓ Go 版本满足要求${NC}"
echo ""

# 更新依赖
echo -e "${YELLOW}[3/6] 更新 Go 模块依赖...${NC}"
go mod tidy
if [ $? -ne 0 ]; then
    echo -e "${RED}错误: go mod tidy 失败${NC}"
    exit 1
fi
echo -e "${GREEN}✓ 依赖更新完成${NC}"
echo ""

# 编译项目
echo -e "${YELLOW}[4/6] 编译项目...${NC}"
BUILD_OUTPUT=$(go build -o allinssl ./cmd/main.go 2>&1)
if [ $? -ne 0 ]; then
    echo -e "${RED}错误: 编译失败${NC}"
    echo "$BUILD_OUTPUT"
    exit 1
fi
echo -e "${GREEN}✓ 编译成功: allinssl${NC}"
echo ""

# 检查是否有正在运行的实例
echo -e "${YELLOW}[5/6] 检查现有服务...${NC}"
if [ -f "data/pid" ]; then
    PID=$(cat data/pid)
    if ps -p $PID > /dev/null 2>&1; then
        echo -e "${YELLOW}检测到正在运行的服务 (PID: $PID)${NC}"
        read -p "是否停止现有服务并重新启动? (y/n) " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            echo "停止现有服务..."
            kill $PID
            rm -f data/pid
            sleep 2
        else
            echo -e "${RED}取消操作${NC}"
            exit 0
        fi
    fi
fi
echo ""

# 启动服务
echo -e "${YELLOW}[6/6] 启动 ALLinSSL 服务...${NC}"
./allinssl start &
sleep 3

# 检查服务是否启动成功
if [ -f "data/pid" ]; then
    NEW_PID=$(cat data/pid)
    if ps -p $NEW_PID > /dev/null 2>&1; then
        echo -e "${GREEN}✓ 服务启动成功 (PID: $NEW_PID)${NC}"
        echo ""
        echo "========================================"
        echo -e "${GREEN}服务已就绪！${NC}"
        echo "========================================"
        echo ""
        echo "获取登录信息和面板地址："
        echo "  ./allinssl 15"
        echo ""
        echo "测试 HTTP-01 验证端点："
        echo "  curl http://localhost:8888/.well-known/acme-challenge/test"
        echo ""
        echo "查看服务日志："
        echo "  tail -f data/logs/allinssl.log"
        echo ""
        echo "停止服务："
        echo "  ./allinssl 2"
        echo ""
        echo "========================================"
        echo -e "${YELLOW}下一步操作：${NC}"
        echo "1. 访问 Web 面板"
        echo "2. 创建工作流并配置证书申请"
        echo "3. 确保测试域名解析到当前服务器"
        echo "4. 执行工作流测试 HTTP-01 验证"
        echo "========================================"
    else
        echo -e "${RED}错误: 服务启动失败${NC}"
        exit 1
    fi
else
    echo -e "${RED}错误: 未找到 PID 文件，服务可能启动失败${NC}"
    echo "请检查日志: tail -f data/logs/allinssl.log"
    exit 1
fi
