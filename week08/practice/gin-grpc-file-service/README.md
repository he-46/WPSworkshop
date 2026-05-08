# gin-grpc-file-service

基于 Gin + gRPC + SQLite 的文件上传服务。

## 项目结构

```
gin-grpc-file-service/
├── proto/              # protobuf 定义
│   └── file.proto
├── file-web/           # Web 服务 (Gin)
│   ├── cmd/
│   │   └── main.go
│   ├── internal/
│   │   ├── handler/    # HTTP 处理器
│   │   ├── service/    # 业务逻辑
│   │   ├── grpcclient/ # gRPC 客户端
│   │   └── storage/    # 本地文件存储
│   ├── uploads/        # 上传文件目录
│   ├── gen/            # 生成的 proto 代码
│   └── go.mod
├── file-service/       # 文件服务 (gRPC)
│   ├── cmd/
│   │   └── main.go
│   ├── internal/
│   │   ├── handler/    # gRPC 处理器
│   │   ├── service/    # 业务逻辑
│   │   ├── repository/ # 数据访问
│   │   ├── model/      # 数据模型
│   │   └── database/   # SQLite 数据库
│   ├── data/           # 数据库文件目录
│   ├── gen/            # 生成的 proto 代码
│   └── go.mod
└── README.md
```

## 架构

```
HTTP Request → Gin → gRPC Client → gRPC Server → SQLite
```

## 快速开始

### 1. 启动文件服务 (gRPC)

```bash
cd file-service
go run cmd/main.go
```

默认监听端口: 50051

### 2. 启动 Web 服务 (Gin)

```bash
cd file-web
go run cmd/main.go
```

默认监听端口: 8080

### 3. 测试上传文件

```bash
curl -X POST http://localhost:8080/api/upload \
  -F "file=@/path/to/your/file.txt"
```

### 4. 查询文件列表

```bash
curl http://localhost:8080/api/files?page=1&page_size=10
```

## 环境变量

### file-service
- `FILE_SERVICE_PORT`: gRPC 服务端口 (默认: 50051)
- `FILE_SERVICE_DB_PATH`: SQLite 数据库路径 (默认: data/files.db)

### file-web
- `WEB_PORT`: HTTP 服务端口 (默认: 8080)
- `GRPC_SERVER_ADDR`: gRPC 服务地址 (默认: localhost:50051)
- `UPLOAD_DIR`: 上传文件存储目录 (默认: uploads)
