# 直接测试秘塔API指南

## 测试目标
直接测试秘塔API端点：`https://metaso.cn/api/v1/chat/completions`

## 准备工作

### 1. 获取API密钥
您需要有效的秘塔API密钥。可以在 `.env` 文件中找到或从秘塔平台获取。

### 2. Postman配置

## 测试步骤

### 测试1：基本API调用

**请求配置：**
- **方法**：POST
- **URL**：`https://metaso.cn/api/v1/chat/completions`
- **Headers**：
  - `Content-Type: application/json`
  - `Authorization: Bearer mk-81987D688A75A513A1CBC40E1608FB1B` (使用您的实际API密钥)
- **Body** (raw JSON)：
  ```json
  {
    "model": "fast",
    "stream": false,
    "messages": [
      {
        "role": "user",
        "content": "你好，请介绍一下你自己"
      }
    ]
  }
  ```

**预期响应：**
- 状态码：200 OK
- 响应体：秘塔AI的回复

### 测试2：流式API调用

**请求配置：**
- **方法**：POST
- **URL**：`https://metaso.cn/api/v1/chat/completions`
- **Headers**：
  - `Content-Type: application/json`
  - `Authorization: Bearer mk-81987D688A75A513A1CBC40E1608FB1B`
- **Body**：
  ```json
  {
    "model": "fast",
    "stream": true,
    "messages": [
      {
        "role": "user",
        "content": "什么是人工智能？"
      }
    ]
  }
  ```

**注意**：流式响应在Postman中可能显示为持续的数据流。

### 测试3：错误测试 - 无效API密钥

**请求配置：**
- 使用无效的API密钥
- **预期**：401 Unauthorized 或类似错误

## 通过我们的Go服务测试

您也可以通过我们的Go服务间接测试这个API端点：

### 步骤：
1. **启动我们的服务**：
   ```bash
   cd ai-call
   go run main.go
   ```

2. **配置有效的API密钥**：
   在 `.env` 文件中设置：
   ```
   METASO_API_KEY=您的有效API密钥
   ```

3. **测试我们的服务端点**：
   - POST `http://localhost:8081/api/ai/call`
   - Body: 
     ```json
     {
       "message": "测试问题",
       "stream": 0
     }
     ```

4. **我们的服务会**：
   - 接收请求
   - 调用 `https://metaso.cn/api/v1/chat/completions`
   - 将响应原样返回

## 验证我们的服务配置

我们的服务已经正确配置为调用秘塔API：
- **端点**：`https://metaso.cn/api/v1/chat/completions` (在 `config/config.go` 中配置)
- **请求结构**：`{"model":"fast","stream":true/false,"messages":[{"role":"user","content":"文本"}]}`
- **认证**：`Authorization: Bearer {API密钥}` (从 `.env` 文件读取 `METASO_API_KEY`)

## 常见问题

### 1. 连接失败
- 检查网络连接
- 验证API端点是否正确
- 确保防火墙未阻止请求

### 2. 认证失败
- 检查API密钥是否正确
- 确保密钥有足够的权限
- 验证Authorization头格式

### 3. 参数错误
- 确保请求体格式正确
- 检查必需参数是否提供
- 验证参数值是否有效

## 截图建议
1. Postman请求配置（URL、Headers、Body）
2. 成功响应（200 OK）
3. 错误响应（401、400等）
4. 流式响应的开始部分
