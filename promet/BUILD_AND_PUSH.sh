#!/bin/bash

# 构建并推送 Docker 镜像
# 请在有 Docker 的机器上执行此脚本

set -e

echo "========================================="
echo "  构建并推送 Docker 镜像"
echo "========================================="
echo ""

# 镜像名称
IMAGE="flashingchen2024/allinssl"
TAG="http01"

echo "步骤 1/4: 克隆代码"
if [ ! -d "allinssl" ]; then
    git clone -b 1.1.2 https://github.com/FlashingChen2024/SSL.git allinssl
fi
cd allinssl

echo ""
echo "步骤 2/4: 构建 Docker 镜像"
docker build -f Dockerfile.http01 -t ${IMAGE}:${TAG} .

echo ""
echo "步骤 3/4: 打标签"
docker tag ${IMAGE}:${TAG} ${IMAGE}:latest

echo ""
echo "步骤 4/4: 登录并推送到 Docker Hub"
echo "请输入您的 Docker Hub 凭证"
docker login
docker push ${IMAGE}:${TAG}
docker push ${IMAGE}:latest

echo ""
echo "✅ 完成！"
echo ""
echo "现在用户可以使用以下命令部署："
echo ""
echo "docker run -d \\"
echo "  --name allinssl \\"
echo "  -p 8888:8888 \\"
echo "  -v allinssl-data:/www/allinssl/data \\"
echo "  -e TZ=Asia/Shanghai \\"
echo "  -e ALLINSSL_USER=admin \\"
echo "  -e ALLINSSL_PWD=admin123456 \\"
echo "  ${IMAGE}:${TAG}"
