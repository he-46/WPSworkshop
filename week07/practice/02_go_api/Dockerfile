# ============ 第一阶段：编译 ============
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 先复制依赖文件，利用 Docker 缓存
COPY go.mod go.sum* ./
RUN go mod download

# 复制源码并编译
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server .

# ============ 第二阶段：运行 ============
FROM scratch

WORKDIR /app

# 从编译阶段复制二进制文件
COPY --from=builder /app/server .

# 暴露端口
EXPOSE 8081

# 运行
CMD ["./server"]
