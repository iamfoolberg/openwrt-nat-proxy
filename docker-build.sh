#!/bin/bash
set -e

echo "=== 进入 SDK 环境 ==="
cd /openwrt-sdk

# 复制源码到 SDK 的 package 目录
echo "=== 复制源码到 package 目录 ==="
rm -rf package/nat-path-proxy
cp -r /external-package/nat-path-proxy package/

# 使用缓存的 feeds
echo "=== 初始化 feeds 缓存 ==="
if [ -d /feeds-cache ] && [ "$(ls -A /feeds-cache 2>/dev/null)" ]; then
    echo "使用 /feeds-cache 中的 feeds..."
    rm -rf feeds
    cp -a /feeds-cache feeds
else
    echo "首次：从 SDK 自带的 feeds 初始化缓存..."
    mkdir -p /feeds-cache
    if [ -d feeds ] && [ "$(ls -A feeds 2>/dev/null)" ]; then
        cp -a feeds/* /feeds-cache/
    fi
    rm -rf feeds
    cp -a /feeds-cache feeds
fi

# Feeds：使用官方 openwrt-24.10 分支
echo "=== 配置 Feeds ==="
cat > feeds.conf << 'EOF'
src-git packages https://git.openwrt.org/feed/packages.git;openwrt-24.10
src-git luci     https://git.openwrt.org/project/luci.git;openwrt-24.10
EOF

# 更新 Feeds
echo "=== 更新 Feeds ==="
./scripts/feeds update -a

# 安装 Feeds
echo "=== 安装 Feeds ==="
./scripts/feeds install -a

# 把更新后的 feeds 回写到缓存
echo "=== 更新 feeds 缓存 ==="
rm -rf /feeds-cache/*
cp -a feeds/* /feeds-cache/

# 【新增】生成默认配置，确保非交互式编译
echo "=== 生成默认配置 ==="
if [ ! -f .config ]; then
    make defconfig
else
    # 如果已有配置，使用 oldconfig 刷新一下（非交互模式）
    yes "" | make oldconfig || true
fi

# 编译 nat-path-proxy
echo "=== 开始编译 nat-path-proxy ==="
make package/nat-path-proxy/compile V=s

# 查找结果
echo "=== 编译完成，查找 IPK ==="
find bin/packages -name 'nat-path-proxy_*.ipk' -exec ls -lh {} \;
