# 课堂作业
### 姓名：何宇航
### 学校：武汉理工大学
### 学号：1023004609
## 作业题目：gin-grpc-file-service

将文件上传系统拆分为两个独立服务：
1. **Web 服务（Gin）** - 负责接收 HTTP 请求、保存文件、调用 gRPC 服务
2. **文件服务（gRPC）** - 负责提供 gRPC 接口、使用 SQLite 保存文件记录

完整打通 **HTTP → Gin → gRPC → SQLite** 工程链路。

---

## 项目结构

```
gin-grpc-file-service/
├── proto/
│   └── file.proto              # gRPC 协议定义
├── file-web/                   # Web 服务 (Gin)
│   ├── cmd/
│   │   └── main.go             # 入口，路由配置
│   ├── internal/
│   │   ├── handler/            # HTTP 处理器
│   │   │   └── file_handler.go # Uploads / List / Download
│   │   ├── service/            # 业务逻辑层
│   │   │   └── file_service.go # 文件上传、查询、下载
│   │   ├── grpcclient/         # gRPC 客户端
│   │   │   └── client.go       # 调用 file-service 的 gRPC 接口
│   │   └── storage/            # 本地文件存储
│   │       └── local.go        # 文件保存到 uploads 目录
│   ├── uploads/                # 上传文件目录（已加入 .gitignore）
│   ├── gen/                    # 生成的 protobuf 代码
│   ├── go.mod
│   └── .gitignore
├── file-service/               # 文件服务 (gRPC + SQLite)
│   ├── cmd/
│   │   └── main.go             # 入口，启动 gRPC 服务
│   ├── internal/
│   │   ├── handler/            # gRPC 处理器
│   │   │   └── grpc_handler.go # SaveFile / GetFile / ListFiles
│   │   ├── service/            # 业务逻辑层
│   │   │   └── file_service.go
│   │   ├── repository/         # 数据访问层
│   │   │   └── file_repo.go    # SQLite CRUD 操作
│   │   ├── model/              # 数据模型
│   │   │   └── file.go         # File 结构体
│   │   └── database/           # 数据库初始化
│   │       └── sqlite.go       # SQLite 连接和建表
│   ├── data/                   # SQLite 数据库文件
│   ├── gen/                    # 生成的 protobuf 代码
│   └── go.mod
└── README.md
```

---

## 架构设计

### 整体架构

```
┌─────────────┐     HTTP      ┌──────────┐     gRPC      ┌──────────────┐     SQL      ┌────────┐
│  客户端     │ ──────────▶   │ file-web │ ──────────▶   │ file-service  │ ──────────▶  │ SQLite │
│  (curl)     │ ◀──────────   │ (Gin)    │ ◀──────────   │ (gRPC Server) │ ◀──────────  │  (DB)  │
└─────────────┘               └──────────┘               └──────────────┘              └────────┘
```

### 数据流

1. 客户端发送 HTTP 请求到 file-web
2. file-web 接收文件，计算 SHA256 hash，基于 hash 生成存储文件名
3. file-web 将文件保存到本地 uploads 目录
4. file-web 通过 gRPC 客户端调用 file-service 的 SaveFile 接口
5. file-service 接收请求，通过 Repository 层写入 SQLite
6. 返回文件记录信息给客户端

---

## HTTP 接口

### 1. 批量上传文件

```
POST /api/files/uploads
Content-Type: multipart/form-data

参数: file (支持多个文件)
```

**请求示例：**
```bash
curl -X POST http://localhost:8080/api/files/uploads \
  -F "file=@test1.png" \
  -F "file=@test2.jpg"
```

**响应示例：**
```json
[
  {
    "id": 1,
    "original_name": "test1.png",
    "stored_name": "216a1697036d1ff5.png",
    "size": 15,
    "mime_type": "image/png",
    "path": "uploads\\216a1697036d1ff5.png"
  },
  {
    "id": 2,
    "original_name": "test2.jpg",
    "stored_name": "00f05ea32bea81c1.jpg",
    "size": 13,
    "mime_type": "image/jpeg",
    "path": "uploads\\00f05ea32bea81c1.jpg"
  }
]
```

### 2. 获取文件列表

```
GET /api/files
```

**请求示例：**
```bash
curl http://localhost:8080/api/files
```

**响应示例：**
```json
[
  {
    "id": 2,
    "original_name": "test2.jpg",
    "stored_name": "00f05ea32bea81c1.jpg",
    "size": 13,
    "mime_type": "image/jpeg",
    "path": "uploads\\00f05ea32bea81c1.jpg"
  },
  {
    "id": 1,
    "original_name": "test1.png",
    "stored_name": "216a1697036d1ff5.png",
    "size": 15,
    "mime_type": "image/png",
    "path": "uploads\\216a1697036d1ff5.png"
  }
]
```

### 3. 下载文件

```
GET /api/files/download/:id
```

**请求示例：**
```bash
curl -o downloaded_file.png http://localhost:8080/api/files/download/1
```

**说明：** 通过文件 ID 下载，不直接暴露 uploads 目录。

### 4. 健康检查

```
GET /health
```

**响应示例：**
```json
{"status": "ok"}
```

---

## gRPC 接口定义

```protobuf
service FileService {
  rpc SaveFile (SaveFileRequest) returns (SaveFileResponse);
  rpc GetFile (GetFileRequest) returns (GetFileResponse);
  rpc ListFiles (ListFilesRequest) returns (ListFilesResponse);
}
```

详细定义见 `proto/file.proto`。

---

## 快速启动

### 前置条件

- Go 1.21+
- 安装 protoc 和 protoc-gen-go（如需重新生成代码）

### 启动服务

**终端 1 - 启动 file-service（gRPC 服务）：**
```bash
cd gin-grpc-file-service\file-service
go run .\cmd\main.go
```

**终端 2 - 启动 file-web（Web 服务）：**
```bash
cd gin-grpc-file-service\file-web
go run .\cmd\main.go
```

### 测试接口

**终端 3 - 执行测试命令：**
```bash
# 注意：PowerShell 中请使用 curl.exe 代替 curl
curl.exe -X POST http://localhost:8080/api/files/uploads -F "file=@test1.png" -F "file=@test2.jpg"
curl.exe http://localhost:8080/api/files
curl.exe -o downloaded_file.png http://localhost:8080/api/files/download/1
```

---

## 作业思路

### 1. 分层设计

将系统拆分为两个独立服务，职责清晰：
- **file-web**：关注 HTTP 请求处理、文件存储、gRPC 调用
- **file-service**：关注数据持久化、提供 gRPC 接口

每个服务内部采用分层架构：
- **Handler 层**：处理请求/响应
- **Service 层**：业务逻辑
- **Repository 层**：数据访问（仅 file-service）

### 2. 文件命名策略

上传文件时，使用 SHA256 hash 的前 16 位作为存储文件名，保留原始扩展名：
- 原始文件名：`test.png`
- 存储文件名：`216a1697036d1ff5.png`
- 数据库中同时保存 `original_name` 和 `stored_name`

### 3. 安全考虑

- 下载文件必须通过文件 ID，不直接暴露 uploads 目录
- uploads 目录已加入 .gitignore，避免上传到 git

### 4. 技术栈

- **Web 框架**：Gin
- **RPC 框架**：gRPC
- **数据库**：SQLite（modernc.org/sqlite，纯 Go 实现，无需 CGO）
- **序列化**：Protocol Buffers
