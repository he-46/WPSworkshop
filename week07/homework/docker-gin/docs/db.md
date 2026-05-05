# 数据库设计文档

## 概述

本应用使用 MySQL 8.0 作为数据库。数据库表结构在 Docker 容器首次启动时自动初始化，通过挂载到 `/docker-entrypoint-initdb.d/` 目录下的 `docs/init.sql` 脚本执行。

## 数据库

- **数据库名称**: `english_learning_db`
- **字符集**: `utf8mb4`
- **排序规则**: `utf8mb4_unicode_ci`

## 表：`users`（用户表）

存储注册的用户账号信息。

| 列名 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY`, `AUTO_INCREMENT` | 用户唯一标识 |
| `username` | `VARCHAR(255)` | `NOT NULL`, `UNIQUE` | 用户登录名 |
| `password_hash` | `VARCHAR(255)` | `NOT NULL` | Bcrypt 加密后的密码 |
| `created_at` | `DATETIME(3)` | `NOT NULL`, `DEFAULT CURRENT_TIMESTAMP(3)` | 记录创建时间 |
| `updated_at` | `DATETIME(3)` | `NOT NULL`, `DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE` | 记录最后更新时间 |
| `deleted_at` | `DATETIME(3)` | `DEFAULT NULL`, `INDEX` | 软删除时间戳 |

**索引：**
- `idx_deleted_at` 在 `deleted_at` 列上

---

## 表：`words`（单词表）

存储用户保存的生词。

| 列名 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | `BIGINT UNSIGNED` | `PRIMARY KEY`, `AUTO_INCREMENT` | 单词唯一标识 |
| `user_id` | `BIGINT UNSIGNED` | `NOT NULL`, `INDEX` | 外键，关联 `users.id` |
| `word` | `VARCHAR(255)` | `NOT NULL` | 英文单词 |
| `definition` | `TEXT` | `NOT NULL` | 单词释义（中文） |
| `examples` | `JSON` | `DEFAULT NULL` | 例句（JSON 字符串数组） |
| `ai_provider` | `VARCHAR(50)` | `DEFAULT NULL` | 查询时使用的 AI 提供商（如 `deepseek`、`tongyi`） |
| `created_at` | `DATETIME(3)` | `NOT NULL`, `DEFAULT CURRENT_TIMESTAMP(3)` | 记录创建时间 |
| `updated_at` | `DATETIME(3)` | `NOT NULL`, `DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE` | 记录最后更新时间 |
| `deleted_at` | `DATETIME(3)` | `DEFAULT NULL`, `INDEX` | 软删除时间戳 |

**索引：**
- `idx_user_id` 在 `user_id` 列上
- `idx_deleted_at` 在 `deleted_at` 列上

**外键约束：**

| 约束名 | 列 | 引用 | 删除策略 |
|--------|------|------|----------|
| `fk_words_user` | `user_id` | `users(id)` | `CASCADE`（级联删除） |

---

## 实体关系图

```
┌─────────────────┐       ┌─────────────────┐
│     users       │       │     words       │
│    （用户表）    │       │    （单词表）    │
├─────────────────┤       ├─────────────────┤
│ id (主键)       │◄──────│ user_id (外键)  │
│ username        │       │ id (主键)       │
│ password_hash   │       │ word            │
│ created_at      │       │ definition      │
│ updated_at      │       │ examples (JSON) │
│ deleted_at      │       │ ai_provider     │
└─────────────────┘       │ created_at      │
                          │ updated_at      │
                          │ deleted_at      │
                          └─────────────────┘
```

**关系说明：**
- 一个 `user`（用户）拥有多个 `words`（单词）（1:N 一对多关系）
- 每个 `word`（单词）属于且仅属于一个 `user`（用户）
- 删除一个 `user`（用户）会级联删除其所有 `words`（单词）

---

## 软删除

两张表都使用 `deleted_at` 列实现软删除：
- `NULL` = 记录有效（未删除）
- 非 NULL 时间戳 = 记录已删除
- GORM 会自动在查询中添加 `WHERE deleted_at IS NULL` 条件

## 初始化

数据库和表结构由 `docs/init.sql` 脚本创建，该脚本在 MySQL 容器首次启动时自动执行。不使用 ORM 自动迁移功能。
