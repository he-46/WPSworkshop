# API 接口文档

## 基础地址

- **开发环境**: `http://localhost:8080/api`（直接访问）或 `http://localhost:3000/api`（通过 Vite 代理）
- **生产环境**: `http://localhost/api`（通过 Nginx 反向代理）

## 认证方式

所有私有接口需要在 `Authorization` 请求头中携带 JWT 令牌：

```
Authorization: Bearer <token>
```

令牌通过登录接口获取，有效期为 24 小时。

---

## 公开接口

### 1. 用户注册

注册新的用户账号。

- **请求方法**: `POST`
- **接口路径**: `/api/register`
- **内容类型**: `application/json`

**请求体：**

```json
{
  "username": "字符串（必填，3-50 个字符）",
  "password": "字符串（必填，6-100 个字符）"
}
```

**响应** `201 Created`：

```json
{
  "message": "用户注册成功",
  "user": {
    "id": 1,
    "username": "john_doe"
  }
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| `400 Bad Request` | 输入无效（缺少字段、验证失败） |
| `409 Conflict` | 用户名已存在 |

---

### 2. 用户登录

验证用户身份并获取 JWT 令牌。

- **请求方法**: `POST`
- **接口路径**: `/api/login`
- **内容类型**: `application/json`

**请求体：**

```json
{
  "username": "字符串（必填）",
  "password": "字符串（必填）"
}
```

**响应** `200 OK`：

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": 1,
    "username": "john_doe"
  }
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| `400 Bad Request` | 输入无效 |
| `401 Unauthorized` | 用户名或密码错误 |

---

## 私有接口（需要 JWT 认证）

### 3. 查询单词

查询单词的释义和例句。优先从数据库查询，如果未找到则调用 AI 接口获取。

- **请求方法**: `GET`
- **接口路径**: `/api/word/query`
- **请求头**: `Authorization: Bearer <token>`

**查询参数：**

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `word` | 字符串 | 是 | - | 要查询的英文单词 |
| `provider` | 字符串 | 否 | `deepseek` | AI 提供商（`deepseek` 或 `tongyi`） |

**响应** `200 OK`（来自数据库）：

```json
{
  "source": "database",
  "data": {
    "id": 1,
    "user_id": 1,
    "word": "hello",
    "definition": "用于问候的常用语",
    "examples": ["Hello, how are you?", "Hello, nice to meet you!"],
    "ai_provider": "deepseek",
    "created_at": "2026-05-05 12:00:00",
    "updated_at": "2026-05-05 12:00:00"
  }
}
```

**响应** `200 OK`（来自 AI）：

```json
{
  "source": "ai",
  "data": {
    "word": "hello",
    "definition": "「hello」是一个英文问候语，用于打招呼或引起注意。",
    "examples": [
      "Hello, how are you today? — 你好，今天怎么样？",
      "She said hello to everyone in the room. — 她向房间里的每个人打了招呼。",
      "Hello, this is John speaking. — 你好，我是约翰。"
    ]
  }
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| `400 Bad Request` | 缺少单词参数 |
| `401 Unauthorized` | 令牌无效或缺失 |
| `500 Internal Server Error` | AI 查询失败 |

---

### 4. 保存单词

将单词保存到用户的个人生词本中。

- **请求方法**: `POST`
- **接口路径**: `/api/word/save`
- **请求头**: `Authorization: Bearer <token>`
- **内容类型**: `application/json`

**请求体：**

```json
{
  "word": "hello（必填）",
  "definition": "用于问候的常用语（必填）",
  "examples": ["Hello, how are you?", "Hello, nice to meet you!"],
  "ai_provider": "deepseek"
}
```

**响应** `201 Created`：

```json
{
  "message": "单词保存成功",
  "data": {
    "id": 1,
    "user_id": 1,
    "word": "hello",
    "definition": "用于问候的常用语",
    "examples": ["Hello, how are you?", "Hello, nice to meet you!"],
    "ai_provider": "deepseek",
    "created_at": "2026-05-05 12:00:00",
    "updated_at": "2026-05-05 12:00:00"
  }
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| `400 Bad Request` | 请求体无效 |
| `401 Unauthorized` | 令牌无效或缺失 |
| `409 Conflict` | 该单词已存在于当前用户的生词本中 |

---

### 5. 单词列表

获取当前用户已保存单词的分页列表。

- **请求方法**: `GET`
- **接口路径**: `/api/words`
- **请求头**: `Authorization: Bearer <token>`

**查询参数：**

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| `page` | 整数 | 否 | `1` | 页码（从 1 开始） |
| `page_size` | 整数 | 否 | `10` | 每页条数（最大 100） |

**响应** `200 OK`：

```json
{
  "words": [
    {
      "id": 1,
      "user_id": 1,
      "word": "hello",
      "definition": "用于问候的常用语",
      "examples": ["Hello, how are you?", "Hello, nice to meet you!"],
      "ai_provider": "deepseek",
      "created_at": "2026-05-05 12:00:00",
      "updated_at": "2026-05-05 12:00:00"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 10
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| `401 Unauthorized` | 令牌无效或缺失 |

---

### 6. 删除单词

根据 ID 软删除已保存的单词。

- **请求方法**: `DELETE`
- **接口路径**: `/api/word/:id`
- **请求头**: `Authorization: Bearer <token>`

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| `id` | 整数 | 要删除的单词 ID |

**响应** `200 OK`：

```json
{
  "message": "单词删除成功"
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| `400 Bad Request` | 单词 ID 无效 |
| `401 Unauthorized` | 令牌无效或缺失 |
| `404 Not Found` | 单词不存在或不属于当前用户 |

---

## 错误响应格式

所有错误响应遵循以下格式：

```json
{
  "error": "错误描述信息"
}
