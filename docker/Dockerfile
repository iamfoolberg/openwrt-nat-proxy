FROM ubuntu:22.04

ENV DEBIAN_FRONTEND=noninteractive
ENV TZ=Asia/Shanghai

# 使用阿里云 Ubuntu 源
#RUN sed -i 's|http://archive.ubuntu.com|https://mirrors.aliyun.com|g' /etc/apt/sources.list && \
#    sed -i 's|http://security.ubuntu.com|https://mirrors.aliyun.com|g' /etc/apt/sources.list

# 安装基础编译工具（满足 SDK 需求）
RUN apt-get update && apt-get install -y \
    build-essential \
    ccache \
    zlib1g-dev \
    libncurses5-dev \
    libssl-dev \
    python3 \
    python3-pip \
    git \
    wget \
    curl \
    unzip \
    rsync \
    subversion \
    file \
    gawk \
    bzip2 \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /openwrt

CMD ["/bin/bash"]

