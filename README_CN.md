# fdfscli - FastDFS命令行客户端

一个轻量级的FastDFS命令行客户端，采用纯Go语言实现，不依赖第三方FastDFS库。支持文件上传和下载等核心功能，并提供灵活的配置选项。

## 特性
- **纯Go实现**：仅使用标准库和通用的CLI/配置库
- **双配置模式**：同时支持配置文件和命令行参数
- **核心功能**：文件上传和下载操作
- **跨平台**：支持Linux、macOS、Windows和FreeBSD
- **静态编译**：生成独立二进制文件，无依赖
- **完善的错误处理**：详细的错误信息，便于问题排查

## 安装

### 从源码安装# 克隆仓库
git clone https://github.com/jev001/fdfscli.git
cd fdfscli

# 为当前平台构建
make

# 或指定版本构建
make VERSION=1.0.0
### 预编译二进制
使用`make`构建后，`dist`目录中会生成各种平台的预编译二进制文件。

## 使用方法

### 基本命令

#### 显示帮助# 显示通用帮助
fdfscli --help

# 显示特定命令的帮助
fdfscli upload --help
fdfscli download --help
#### 上传文件# 使用配置文件上传
fdfscli upload ./local-file.txt -c ./example.conf

# 使用命令行参数上传
fdfscli upload ./local-file.jpg -t 192.168.1.100:22122
#### 下载文件# 使用配置文件下载
fdfscli download group1/M00/00/00/wKjIgF8xXXXAAAAAABcd123.jpg -c ./example.conf

# 下载到指定路径
fdfscli download group1/M00/00/00/wKjIgF8xXXXAAAAAABcd123.jpg -t 192.168.1.100:22122 -o ./downloads/file.jpg
### 配置

#### 配置文件
创建配置文件（默认：`fdfscli.conf`）：# Tracker服务器地址（必填）
tracker_server = 192.168.1.100:22122

# 连接超时时间（秒，可选，默认：30）
connect_timeout = 30

# 网络超时时间（秒，可选，默认：60）
network_timeout = 60
#### 配置优先级
命令行参数的优先级高于配置文件设置。

## 构建选项

### 为所有平台构建make all
### 为特定平台构建# 格式：make build PLATFORM="操作系统 架构 输出文件名"
make build PLATFORM="linux amd64 fdfscli-linux-amd64"
make build PLATFORM="darwin arm64 fdfscli-macos-m1"
make build PLATFORM="windows amd64 fdfscli.exe"
### 运行测试make test
### 清理构建产物make clean
## 故障排除

### 常见问题

#### 连接错误
- **错误**："failed to connect to tracker server"
  - 检查tracker服务器地址是否正确
  - 验证与tracker服务器的网络连接（端口22122）
  - 确保防火墙规则允许访问tracker服务器

#### 超时错误
- **错误**："context deadline exceeded"
  - 增加配置中的超时值（`connect_timeout`和`network_timeout`）
  - 检查客户端和服务器之间的网络延迟

#### 无效的文件ID
- **错误**："invalid file ID format"
  - 确保文件ID格式为"group/filename"（例如："group1/M00/00/00/xxx"）

#### 权限问题
- **错误**："permission denied"
  - 检查被上传本地文件的权限
  - 确保客户端对下载目录有写入权限

## 许可证

本项目采用MIT许可证 - 详见[LICENSE](LICENSE)文件。

## 更新日志

所有显著变更都记录在[CHANGELOG](CHANGELOG.md)文件中。