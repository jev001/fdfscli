# 基于官方Go镜像构建开发环境
FROM golang:1.21-bookworm

# 安装必要工具
RUN apt-get update && apt-get install -y \
    make \
    git \
    curl \
    && rm -rf /var/lib/apt/lists/*

# 配置Go模块代理（加速国内访问）
ENV GOPROXY=https://goproxy.cn,direct

# 配置工作目录
WORKDIR /workspace

# 安装golangci-lint（代码检查工具）
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.54.2

# 配置非root用户（可选，增强安全性）
RUN useradd -m devuser && \
    chown -R devuser:devuser /workspace /go
USER devuser
    