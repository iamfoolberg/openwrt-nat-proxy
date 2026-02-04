# NAT Path Proxy——AI辅助实现。
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![OpenWrt](https://img.shields.io/badge/OpenWrt-24.10.5-green.svg)](https://openwrt.org)

一个轻量级、基于路径路由的 HTTP/HTTPS 反向代理工具，专为 OpenWrt 设计。
## 📖 项目简介
**NAT Path Proxy** 支持通过 URL 路径来定义OpenWRT的NAT转发目标。
**示例：**
- 访问 `http://OpenWRT-IP:8080/nas-80/` -> 转发到 NAS 的 80 端口
- 访问 `http://OpenWRT-IP:8080/cam-81/` -> 转发到 摄像头的 81 端口
## ✨ 功能特性
- **基于路径路由**：无需配置复杂域名，通过 `/hostname-port/` 即可访问。
- **Go 语言编写**：单文件静态编译，轻量高效，跨平台支持（x86_64, ARM64）。
- **HTTPS 支持**：内置 SSL/TLS 支持，方便配置安全访问。
- **WebSocket 支持**：完美支持 WebSocket 协议升级，适用于现代 Web 应用。
- **OpenWrt 原生集成**：支持 UCI 配置文件，集成 procd 进程守护，符合 OpenWrt 开发规范。
## 🏗️ 设计与实现
本项目采用 **Go 语言** 开发，利用其强大的 `net/http/httputil` 标准库实现反向代理核心功能。编译系统完全遵循 OpenWrt SDK 标准，使用 **Docker** 容器化编译环境，确保跨平台编译的一致性和纯净性。
- **路由逻辑**：通过正则解析 URL Path (`/host-port/...`)，动态修改请求的 `Host` 和 `URL`，并利用 Go 的反向代理进行转发。
- **配置管理**：解析 OpenWrt 标准的 UCI 配置文件 (`/etc/config/nat-path-proxy`)，实现主机名到 IP 的映射。
- **构建系统**：利用 OpenWrt SDK 的 `golang/host` 工具链进行交叉编译，配合 Docker 镜像预装依赖，实现一键构建。
---
## 🚀 快速开始 (在路由器上)
如果你已经有编译好的 `.ipk` 文件（或从 Releases 下载），安装非常简单：
### 1. 安装
上传 `nat-path-proxy_*.ipk` 到路由器 `/tmp/` 目录，然后执行：
```bash
opkg install /tmp/nat-path-proxy_*.ipk
```
### 2. 配置
假设你想访问内网的一台 NAS (IP: `192.168.1.100`, 端口: `80`)，并使用 URL 路径 `mynas-80`。
```bash
# 添加映射规则
uci add nat-path-proxy map
uci set nat-path-proxy.@map[-1].hostname='mynas'
uci set nat-path-proxy.@map[-1].ip='192.168.1.100'
# 保存并提交
uci commit nat-path-proxy
# 重启服务
/etc/init.d/nat-path-proxy restart
```
### 3. 访问
现在，在浏览器中输入：
`http://<你的路由器IP>:8080/mynas-80/`
你将看到 NAS 的管理界面！
---
## 🔨 从源码编译 (开发者指南)
本项目针对 **OpenWrt 24.10.5** 进行了优化，支持 **x86_64** 和 **ARM64 (armsr/armv8)** 架构。我们使用 Docker 封装编译环境，解决了依赖冲突和环境配置麻烦的问题。
### 准备工作
1.  **安装 Docker**: 确保你的开发机已安装 Docker。
2.  **克隆代码**:
    ```bash
    git clone https://github.com/iamfoolberg/openwrt-nat-proxy.git
    cd openwrt-nat-proxy
    ```
### 第一步：准备 OpenWrt SDK
你需要下载对应架构的 OpenWrt SDK (版本 24.10.5)。
**下载地址 (请根据版本替换链接):**
- **x86_64**: [openwrt-sdk-24.10.5-x86-64...tar.zst](https://downloads.openwrt.org/releases/24.10.5/targets/x86/64/)
- **ARM64**: [openwrt-sdk-24.10.5-armsr-armv8...tar.zst](https://downloads.openwrt.org/releases/24.10.5/targets/armsr/armv8/)
**解压 SDK:**
在项目根目录下创建 `sdks` 文件夹并解压：
```bash
mkdir -p sdks
# 解压 x86_64 SDK (重命名为短名称方便操作)
tar --zstd -xf openwrt-sdk-24.10.5-x86-64_*.tar.zst -C sdks/
mv sdks/openwrt-sdk-24.10.5-x86-64_* sdks/openwrt-sdk-x86-64
# 解压 ARM64 SDK
tar --zstd -xf openwrt-sdk-24.10.5-armsr-armv8_*.tar.zst -C sdks/
mv sdks/openwrt-sdk-24.10.5-armsr-armv8_* sdks/openwrt-sdk-armsr-armv8
```
### 第二步：构建 Docker 镜像
我们已经准备好了 `Dockerfile`，它会安装 `gcc`, `gawk`, `git` 等所有必要工具。
```bash
cd docker
docker build -t openwrt-builder:nat-proxy .
cd ..
```
### 第三步：一键编译
项目根目录下提供了 `build.sh` 脚本。它自动化处理了 Feeds 更新、配置生成和 IPK 打包。
**编译 x86_64 版本:**
```bash
# (可选) 设置代理，如果在国内网络环境
export HTTP_PROXY=http://your-proxy:port
export HTTPS_PROXY=http://your-proxy:port
chmod +x build.sh docker-build.sh
./build.sh sdks/openwrt-sdk-x86-64 x86_64
```
**编译 ARM64 版本:**
```bash
./build.sh sdks/openwrt-sdk-armsr-armv8 aarch64
```
**注意：**
- 脚本会自动挂载 `feeds-cache` 目录。**第一次编译**会从 Git 拉取 Feeds 比较慢，**后续编译**会直接使用本地缓存，速度非常快。
### 第四步：获取结果
编译成功后，脚本会输出 IPK 文件路径，通常位于：
`sdks/openwrt-sdk-xxx/bin/packages/xxx/base/nat-path-proxy_*.ipk`
---
## ⚙️ 配置详解
配置文件位于 `/etc/config/nat-path-proxy`。
### 结构说明
```bash
config settings
    option listen_port '8080'           # 代理监听端口
    option listen_scheme 'http'         # 监听协议: http 或 https
    option cert_file '/etc/nat-path-proxy/cert.pem'  # HTTPS 证书路径
    option key_file '/etc/nat-path-proxy/key.pem'    # HTTPS 私钥路径
    option timeout '30'                 # 后端超时时间 (秒)
    option max_conns '1000'             # 最大连接数
config map
    option hostname 'nas'               # 映射名 (将用于 URL)
    option ip '192.168.2.10'            # 实际内网 IP
config map
    option hostname 'cam1'
    option ip '192.168.2.11'
```
修改配置文件后使用
```
/etc/init.d/nat-path-proxy restart
```
重启服务并应用。
### URL 访问规则
访问格式：
`http(s)://<路由器IP>:<listen_port>/<hostname>-<target_port>/<path>`
例如：
- **规则**: `hostname=nas`, `IP=192.168.2.10`, 监听端口 `8080`
- **目标**: 访问 NAS 的 Web (端口 80)
- **URL**: `http://192.168.1.1:8080/nas-80/`
---
## 🧪 测试与验证
### 1. 检查服务状态
```bash
/etc/init.d/nat-path-proxy status
```
应显示 `running`。
### 2. 检查端口监听
```bash
netstat -tuln | grep 8080
```
应显示 `0.0.0.0:8080` (监听所有网卡)。
### 3. 外部测试
在路由器WAN口的其它终端，使用下面的命令测试：
```bash
wget -O- http://<路由器IP>:8080/nas-80/
或
wget -O- http://<路由器IP>:8080/192-168-2-10-80/
```
如果返回 HTML 内容或 `400 Bad Gateway` (说明程序运行正常，只是路径不对)，则代理启动成功。
### 4. 防火墙设置 (重要)
如果外部无法访问，通常是因为OpenWRT的防火墙拦截了 8080 端口。
**临时开放 (测试用):**
```bash
iptables -I INPUT -p tcp --dport 8080 -j ACCEPT
```
**永久开放 (推荐):**
在 OpenWrt Web 界面 (`网络` -> `防火墙` -> `通信规则`) 中，添加一条允许 TCP 端口 8080 的规则。
### 5. 查看日志
```bash
logread -f | grep nat-path-proxy
# 或者
tail -f /var/log/nat-path-proxy.log
```
---
## 📝 开发说明
### 项目结构
```text
.
├── docker/
│  └── Dockerfile              # Docker 编译环境定义
├── build.sh                # 编译入口脚本
├── docker-build.sh         # 容器内执行的具体构建逻辑
└── package/
    └── nat-path-proxy/
        ├── Makefile        # OpenWrt 包定义
        ├── files/          # 配置文件、启动脚本
        │   └── etc/
        │       ├── config/nat-path-proxy
        │       ├── init.d/nat-path-proxy
        │       └── nat-path-proxy/
        └── src/            # Go 源码
            └── cmd/
                └── nat-path-proxy/
                    ├── go.mod
                    └── main.go
```
### 调试模式
如需开启详细日志，修改 `/etc/config/nat-path-proxy`，并确保 init 脚本传递了 `-debug` 参数（默认已注释，需手动在 `/etc/init.d/nat-path-proxy` 中取消注释）。
---
## 📄 License
MIT License
```
