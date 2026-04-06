# 在线学习管理平台 - 前端
### 姓名：何宇航
### 学校：武汉理工大学
### 学号：1023004609
## 项目概述

这是一个在线学习管理平台的前端项目，基于 React + TypeScript + Ant Design + Tailwind CSS 技术栈开发。项目实现了用户登录认证、工作台数据可视化、课程管理、学生管理和学习总结展示等功能。

## 技术栈

- **前端框架**: React 19 + TypeScript
- **构建工具**: Vite
- **UI 组件库**: Ant Design 5
- **CSS 框架**: Tailwind CSS
- **路由管理**: React Router DOM 6
- **HTTP 客户端**: Axios
- **图表库**: ECharts + echarts-for-react
- **Markdown 渲染**: react-markdown

## 项目结构

```
src/
├── api/              # API 请求封装
│   ├── auth.ts      # 认证相关 API
│   └── request.ts   # Axios 实例配置
├── components/      # 可复用组件
├── context/         # React Context
│   └── AuthContext.tsx  # 认证状态管理
├── layouts/         # 布局组件
│   └── MainLayout.tsx   # 主布局
├── pages/           # 页面组件
│   ├── LoginPage.tsx    # 登录页
│   ├── DashboardPage.tsx # 工作台
│   ├── CoursesPage.tsx  # 课程管理
│   ├── StudentsPage.tsx # 学生管理
│   └── SummaryPage.tsx  # 学习总结
├── router/          # 路由配置
│   └── index.tsx
├── utils/           # 工具函数
├── App.tsx          # 根组件
├── main.tsx         # 入口文件
└── index.css        # 全局样式
```

## 功能模块

### 1. 登录认证
- 用户登录表单
- JWT Token 管理
- 路由守卫（未登录重定向）
- 固定测试账号：admin / admin123

### 2. 工作台
- 统计卡片展示（课程总数、学生总数、发布率、活跃率）
- 图表展示：
  - 课程选课人数排行（柱状图）
  - 近7天学习活跃度（折线图）
  - 学生状态分布（饼图）
  - 课程分类分布（饼图）

### 3. 课程管理
- 课程列表展示（支持分页、搜索、筛选、排序）
- 课程增删改查
- 课程状态切换（发布/下架）

### 4. 学生管理
- 学生列表展示（支持分页、搜索、筛选）
- 学生增删改查
- 学生选课管理

### 5. 学习总结
- Markdown 格式内容展示
- 技术栈总结卡片

#### 关键逻辑实现思路

**问题背景**：原始学习总结模块使用硬编码的markdown内容，无法动态获取后端数据，且图片和代码块显示异常。

**解决方案**：

1. **API层抽象** (`src/api/summary.ts`)
   - 创建 `SummaryApi` 类封装所有学习总结相关请求
   - 实现 `getProcessedSummary()` 方法，自动处理图片路径转换
   - 图片路径处理逻辑：将相对路径 `![alt](assets/path.png)` 转换为完整API路径 `![alt](/api/static/assets/path.png)`

2. **动态数据获取** (`src/pages/SummaryPage.tsx`)
   - 使用 `useState` 和 `useEffect` 管理加载状态和数据
   - 组件挂载时自动调用API获取markdown内容
   - 实现加载状态、错误处理和降级显示

3. **Markdown渲染增强**
   - 集成 `react-syntax-highlighter` 实现代码语法高亮
   - 配置 `react-markdown` 组件自定义渲染器：
     - 代码块：根据语言类型应用语法高亮
     - 图片：添加响应式样式和圆角效果
     - 标题/段落：应用Tailwind CSS样式
     - 列表/链接/引用：优化视觉样式

4. **类型安全与错误处理**
   - 使用TypeScript接口定义API响应格式
   - 添加try-catch异常处理，提供友好的错误提示
   - 网络异常时显示降级内容

**技术亮点**：
- 前后端分离：前端动态获取内容，后端提供原始markdown数据
- 图片路径自动转换：无需手动修改markdown内容
- 代码高亮：支持多种编程语言语法高亮
- 响应式设计：适配不同屏幕尺寸
- 用户体验：加载状态、错误提示、平滑过渡

**修复效果**：
- ✅ 动态获取学习总结内容
- ✅ 正确显示代码块（带语法高亮）
- ✅ 正常加载和显示图片
- ✅ 完整的错误处理和加载状态
- ✅ 响应式设计和优化排版

## 开发指南

### 环境要求
- Node.js 18+ 
- npm 9+

### 安装依赖
```bash
npm install
```

### 启动开发服务器
```bash
npm run dev
```
前端服务运行在：http://localhost:5173

### 构建生产版本
```bash
npm run build
```
构建产物输出到 `dist/` 目录

### 预览生产版本
```bash
npm run preview
```

## 代理配置

开发环境下，前端通过 Vite 代理将 `/api` 请求转发到后端服务（http://localhost:3000），配置见 `vite.config.ts`。

## 与后端集成

项目需要与后端服务配合使用，后端 API 接口规范详见 `../server/API.md`。

## 注意事项

1. 开发时确保后端服务已启动（http://localhost:3000）
2. 生产环境使用 Koa 服务器托管前端静态文件
3. 所有 API 请求都需要携带有效的 JWT Token（除登录接口外）
4. 项目使用 TypeScript 严格模式，确保类型安全

## 许可证

ISC
