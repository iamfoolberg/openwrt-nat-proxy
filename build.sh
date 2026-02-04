#!/bin/bash
set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

LOG_INFO() { echo -e "${GREEN}[INFO]${NC} $1"; }
LOG_WARN() { echo -e "${YELLOW}[WARN]${NC} $1"; }
LOG_ERROR() { echo -e "${RED}[ERROR]${NC} $1"; }

if [ $# -lt 1 ]; then
    LOG_ERROR "用法: $0 <SDK相对路径> [架构名]"
    echo "示例: $0 sdks/openwrt-sdk-x86-64 x86_64"
    echo "      $0 sdks/openwrt-sdk-armsr-armv8 aarch64"
    exit 1
fi

SDK_DIR="$1"
ARCH_NAME="$2"

PROXY_ARGS=""
if [ -n "$HTTP_PROXY" ]; then
    PROXY_ARGS="-e HTTP_PROXY=$HTTP_PROXY -e HTTPS_PROXY=$HTTPS_PROXY"
    LOG_INFO "使用代理: $HTTP_PROXY"
fi

if ! docker images | grep -q "openwrt-builder"; then
    LOG_INFO "Docker 镜像不存在，开始构建..."
    cd docker
    docker build -t openwrt-builder:nat-proxy .
    cd ..
fi

if [ ! -d "$SDK_DIR" ]; then
    LOG_ERROR "SDK 目录不存在: $SDK_DIR"
    exit 1
fi

SDK_ABS_PATH=$(cd "$SDK_DIR" && pwd)
PROJECT_ABS_PATH=$(cd "$(dirname "$0")" && pwd)

# 为每个 SDK 准备一个 feeds 缓存目录
SDK_NAME=$(basename "$SDK_ABS_PATH")
FEEDS_CACHE_DIR="$PROJECT_ABS_PATH/sdks/feeds-cache/$SDK_NAME"
mkdir -p "$FEEDS_CACHE_DIR"

# 如果缓存里还没有内容，就先从 SDK 复制一次（如果是第一次）
if [ -z "$(ls -A "$FEEDS_CACHE_DIR")" ]; then
    LOG_INFO "feeds 缓存目录为空，从 SDK 初始化 feeds..."
    cp -r "$SDK_ABS_PATH/feeds" "$FEEDS_CACHE_DIR/" 2>/dev/null || true
fi

LOG_INFO "SDK 路径: $SDK_ABS_PATH"
LOG_INFO "源码路径: $PROJECT_ABS_PATH/package"
LOG_INFO "Feeds 缓存路径: $FEEDS_CACHE_DIR"

docker run --rm -it $PROXY_ARGS \
    -e TERM=xterm-256color \
    -v "$SDK_ABS_PATH":/openwrt-sdk \
    -v "$PROJECT_ABS_PATH/package":/external-package \
    -v "$PROJECT_ABS_PATH/docker-build.sh":/docker-build.sh \
    -v "$FEEDS_CACHE_DIR":/feeds-cache \
    openwrt-builder:nat-proxy \
    /bin/bash /docker-build.sh
