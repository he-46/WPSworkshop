# 📚 英语学习辅助 Web 应用

一个全栈英语词汇学习应用，支持 AI 智能查词。基于 Go (Gin) + MySQL + Vanilla JS (Vite) + Nginx 构建，完全容器化部署。

## 项目信息

- **姓名**：何宇航
- **学校**：武汉理工大学
- **学号**：1023004609

## 开发任务索引

- [✓] 项目目录结构搭建
- [✓] 后端 Go 项目初始化（Gin + GORM + JWT）
- [✓] 数据库设计与初始化脚本（docs/init.sql）
- [✓] 用户认证模块（注册/登录，bcrypt 加密，JWT Token）
- [✓] AI 查词服务（DeepSeek / 通义千问 API 对接）
- [✓] 单词 CRUD 业务逻辑（查词、保存、分页列表、软删除）
- [✓] 前端 Vanilla JS 页面开发（Vite 构建）
- [✓] 跨域处理（Vite proxy 开发环境 + Nginx 生产环境）
- [✓] Docker 多阶段构建（backend + frontend）
- [✓] Docker Compose 三服务编排（db + backend + frontend）
- [✓] 文档编写（README.md / api.md / db.md）
- [✓] Docker 镜像构建加速（goproxy.cn + npmmirror.com）
- [✓] 本地 MySQL 端口冲突处理（3306 → 3307）
- [✓] Go 版本升级（1.21 → 1.25）
- [✓] 全流程验证（构建 → 启动 → API 响应 → 前端页面）

## 架构图

```
┌─────────────────────────────────────────────────────────┐
│                      用户浏览器                           │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│                    Nginx (端口 80)                        │
│  ┌──────────────────────────────────────────────────┐   │
│  │  / → 静态文件 (dist/)                            │   │
│  │  /api/ → 反向代理到 Backend :8080                │   │
│  └──────────────────────────────────────────────────┘   │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│              Frontend 容器 (nginx:alpine)                 │
│  - 提供 Vite 构建后的静态资源                             │
│  - 将 /api/ 请求反向代理到 backend 容器                   │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│              Backend 容器 (Go/Gin)                        │
│  - REST API 服务 (:8080)                                 │
│  - JWT 身份认证                                          │
│  - AI 接口集成 (DeepSeek / 通义千问)                      │
│  - GORM 数据库访问                                       │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│              Database 容器 (MySQL 8.0)                    │
│  - english_learning_db 数据库                            │
│  - users 用户表 & words 单词表                           │
│  - 通过 init.sql 自动初始化                              │
└─────────────────────────────────────────────────────────┘
```

## 技术栈

| 层级 | 技术 |
|------|------|
| **前端** | Vanilla JavaScript, Vite, CSS |
| **后端** | Go, Gin 框架, GORM |
| **数据库** | MySQL 8.0 |
| **AI 集成** | DeepSeek API, 通义千问 API |
| **身份认证** | JWT (golang-jwt), Bcrypt |
| **反向代理** | Nginx |
| **容器化** | Docker, Docker Compose |

## 项目结构

```
docker-gin/
├── docker-compose.yml          # Docker 服务编排
├── README.md                   # 本文件
├── backend/
│   ├── Dockerfile              # 多阶段 Go 构建
│   ├── main.go                 # 应用入口
│   ├── .env                    # 环境变量配置
│   ├── go.mod / go.sum         # Go 模块依赖
│   └── src/
│       ├── api/router.go       # 路由定义
│       ├── controller/         # HTTP 处理器
│       ├── middleware/         # JWT 鉴权中间件
│       ├── model/              # GORM 数据模型
│       ├── service/            # 业务逻辑层
│       └── utils/              # 工具类（数据库、JWT）
├── frontend/
│   ├── Dockerfile              # 多阶段 Node + Nginx 构建
│   ├── index.html              # HTML 入口
│   ├── package.json            # Node 依赖
│   ├── vite.config.js          # Vite 配置（含代理）
│   ├── nginx.conf              # Nginx 反向代理配置
│   └── src/
│       ├── main.js             # 应用逻辑
│       └── style.css           # 样式
└── docs/
    ├── init.sql                # 数据库初始化脚本
    ├── api.md                  # API 接口文档
    └── db.md                   # 数据库设计文档
```

## 前置依赖

- [Docker](https://docs.docker.com/get-docker/) (版本 20.10+)
- [Docker Compose](https://docs.docker.com/compose/install/) (版本 2.0+)

## 快速启动

### 1. 克隆仓库

```bash
git clone <仓库地址>
cd docker-gin
```

### 2. 配置环境变量

编辑 `backend/.env` 文件，按需修改配置：

```env
APP_PORT=8080
DB_HOST=db
DB_PORT=3306
DB_USER=user
DB_PASSWORD=userpassword
DB_NAME=english_learning
JWT_SECRET=your-secret-key-change-in-production
```

### 3. 配置 AI API Key（可选）

如需使用真实的 AI 服务（而非模拟数据），在 `backend/.env` 中添加以下配置：

**DeepSeek：**
```env
DEEPSEEK_API_KEY=你的DeepSeek_API_Key
```

**通义千问：**
```env
TONGYI_API_KEY=你的通义千问_API_Key
```

> **注意**：如果未配置 API Key，系统会自动使用内置词典返回单词释义和例句，不影响功能演示。

### 4. 一键启动

```bash
docker-compose up -d
```

启动过程将自动完成以下操作：
1. 构建后端 Go 应用镜像（Go 1.25，使用 `goproxy.cn` 镜像加速）
2. 构建前端静态资源镜像（Node 18 + Nginx，使用 `npmmirror.com` 镜像加速）
3. 启动 MySQL 8.0 并执行初始化脚本建表
4. 启动后端 API 服务
5. 启动 Nginx 反向代理

> **注意**：如果本地已运行 MySQL 服务（如 MySQL57），Docker 容器的 3306 端口映射会冲突。  
> 解决方案：修改 `docker-compose.yml` 中 db 服务的端口映射为 `"3307:3306"`，或先停止本地 MySQL 服务。

### 5. 访问应用

打开浏览器访问：

```
http://localhost
```

## 服务端口映射

| 服务 | 容器内端口 | 宿主机端口 | 说明 |
|------|-----------|-----------|------|
| **db** (MySQL) | 3306 | 3307 | 若本地无 MySQL 冲突可改回 3306 |
| **backend** (Go/Gin) | 8080 | 8080 | REST API |
| **frontend** (Nginx) | 80 | 80 | 静态资源 + API 反向代理 |

## 开发模式（不使用 Docker）

### 后端

```bash
cd backend
go mod tidy
go run main.go
```

后端 API 地址：`http://localhost:8080`

### 前端

```bash
cd frontend
npm install
npm run dev
```

前端开发服务器地址：`http://localhost:3000`，API 请求通过 Vite proxy 自动转发到 `http://localhost:8080`。

## API 接口一览

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| `POST` | `/api/register` | 否 | 用户注册 |
| `POST` | `/api/login` | 否 | 用户登录，获取 JWT Token |
| `GET` | `/api/word/query` | 是 | 查词（先查数据库，未命中则调 AI） |
| `POST` | `/api/word/save` | 是 | 保存单词到单词本 |
| `GET` | `/api/words` | 是 | 获取单词列表（分页） |
| `DELETE` | `/api/word/:id` | 是 | 删除单词（软删除） |

详细 API 文档请参阅 [docs/api.md](docs/api.md)。

## 数据库

- **数据库**：MySQL 8.0
- **表**：`users`（用户表）、`words`（单词表）
- **初始化**：通过 `docs/init.sql` 自动建表，禁止使用 GORM AutoMigrate
- **软删除**：两张表均支持软删除（`deleted_at` 字段）

详细数据库设计文档请参阅 [docs/db.md](docs/db.md)。

## 功能特性

- ✅ 用户注册与登录（JWT 认证）
- ✅ 密码 bcrypt 加密存储
- ✅ AI 智能查词（DeepSeek / 通义千问）
- ✅ 智能查询策略：先查数据库，未命中则调 AI
- ✅ 手动保存单词到个人单词本
- ✅ 分页查看已保存单词列表
- ✅ 单词软删除
- ✅ 开发环境 Vite proxy 解决跨域
- ✅ 生产环境 Nginx 反向代理解决跨域
- ✅ 后端严禁 CORS 中间件
- ✅ 完全容器化，一键部署
- ✅ 响应式 UI 设计
