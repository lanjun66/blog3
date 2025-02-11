# 第一阶段: 构建阶段
FROM golang:alpine AS builder

# 禁用 CGO，设置 Go 模块代理
ENV CGO_ENABLED=0
ENV GOPROXY=https://goproxy.cn,direct

# 替换 Alpine 镜像源为阿里云，加速包管理
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

# 设置工作目录
WORKDIR /build

# 添加当前目录的所有文件到容器中
ADD . .

# 下载依赖并构建可执行文件
RUN go build -o main

# 第二阶段: 运行阶段
FROM alpine

# 设置工作目录
WORKDIR /app

# 从构建阶段复制生成的二进制文件
COPY --from=builder /build/main /app


# 设置启动命令
CMD ["./main"]
