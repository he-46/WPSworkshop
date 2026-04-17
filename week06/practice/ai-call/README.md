# AI Call 服务

基于 Gin 框架的 Go 服务，用于调用秘塔 AI API。

## 项目结构

```
ai-call/
├── main.go                 # 主程序入口
├── .env.example           # 环境变量示例
├── .env                   # 环境变量（本地，不提交到Git）
├── .gitignore            # Git忽略文件
├── go.mod                # Go模块定义
├── go.sum                # 依赖校验和
├── config/
│   └── config.go         # 配置加载
├── handlers/
│   └── ai_handler.go     # AI调用处理器
├── models/
│   └── request.go        # 请求/响应数据结构
├── services/
│   └── metaso_service.go # 秘塔API服务
└── utils/
    └── error_util.go     # 错误处理工具
```

## 功能特性

1. **参数接收**：
   - `message`：文本字符串，向秘塔API提出的问题（必需）
   - `stream`：可选参数，值为1或不传（不传默认值为0），1代表流式输出

2. **API调用**：
   - 请求头包含 Authorization（从 .env 读取）
   - model使用fast
   - 接口地址：`/api/ai/call`

3. **响应处理**：
   - 将API响应原样返回给客户端
   - 处理参数解析、鉴权、API调用等过程中的错误
   - 返回对应HTTP错误码及错误信息

4. **错误处理**：
   - 参数验证错误：400 Bad Request
   - 鉴权错误：401 Unauthorized
   - API调用错误：502 Bad Gateway
   - 服务器内部错误：500 Internal Server Error

## 快速开始

### 1. 环境准备

```bash
# 安装 Go 1.25+
# 克隆项目
cd week06/practice/ai-call
```

### 2. 配置环境变量

复制 `.env.example` 为 `.env` 并填写你的秘塔API密钥：

```bash
cp .env.example .env
```

编辑 `.env` 文件：
```
METASO_API_KEY=your_actual_api_key_here
```

### 3. 安装依赖

```bash
go mod tidy
```

### 4. 运行服务

```bash
go run main.go
```

服务将在 `http://localhost:8081` 启动。

### 5. 测试接口

#### 健康检查
```bash
curl http://localhost:8081/health
```

#### AI调用
```bash
curl -X POST https://metaso.cn/api/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "message": "谁是这个世界上最美丽的女人",
    "stream": 0
  }'
```

**注意**：我们的服务会将客户端请求转换为秘塔API的标准格式：
```json
{
  "model": "fast",
  "stream": 0,
  "messages": [
    {
      "role": "user",
      "content": "谁是这个世界上最美丽的女人"
    }
  ]
}
```

## API 文档

### POST /api/ai/call

**请求体**：
```json
{
  "message": "string，必需，提问内容",
  "stream": "integer，可选，0或1，默认0"
}
```

**成功响应**：
返回秘塔API的原始响应。

**错误响应**：
```json
{
  "error": "错误描述",
  "code": 400
}
```

### GET /health

**响应**：
```json
{
  "status": "ok",
  "service": "ai-call"
}
```

## 测试截图

请使用 Postman 测试接口并截图，包括：
1. 健康检查接口测试
2. AI调用接口测试（带有效参数）
3. 错误情况测试（如缺少message参数）

## 注意事项

1. `.env` 文件包含敏感信息，已添加到 `.gitignore`，不会提交到版本控制
2. 确保网络可以访问秘塔API端点
3. 流式响应需要客户端支持 Server-Sent Events (SSE)

## 技术栈

- Go 1.25+
- Gin Web 框架
- godotenv 环境变量加载
- 标准库 net/http
