# homework04 个人博客系统后端设计

日期：2026-12-05
技术栈：Go 1.27 + Gin v1.12 + GORM v1.31 + SQLite（gorm.io/driver/sqlite，CGO）+ golang-jwt/jwt/v5 + bcrypt

## 1. 背景

作业要求实现个人博客后端：文章 CRUD、JWT 用户认证、评论功能、统一错误处理与日志、README 与接口测试。

已有代码（用户手写）覆盖：模型定义（User/Post/Comment）、SQLite 初始化工具（utils/testutil.go）、注册（register.go，bcrypt 加密）、登录（login.go，golang-jwt/v5 签发 24h token）、JWT 认证中间件、演示路由（/api/public、/api/protected）。

本次在其基础上补全文章/评论功能，并重构为分层包结构。

## 2. 项目结构

```
homework04/
├── bin/main.go              # 入口：初始化日志/DB → 注册路由 → 启动 :8080
├── internal/
│   ├── database/db.go              # gorm 初始化 + AutoMigrate，进程内单例连接
│   ├── models/models.go            # User / Post / Comment（沿用现有定义 + json tag）
│   ├── middleware/auth.go          # JWT 中间件 + Claims + parseToken + jwtSecret
│   ├── handler/
│   │   ├── auth.go                 # 注册 /api/regist、登录 /api/login
│   │   ├── post.go                 # 文章 CRUD（handler 结构体持有 *gorm.DB）
│   │   └── comment.go              # 评论创建 / 列表
│   └── router/router.go            # 路由注册，NewRouter(db) 组装
├── test_api.sh                     # curl 端到端测试脚本
├── postman/blog.postman_collection.json
├── logs/                           # 运行日志（app.log）
├── README.md
└── go.mod
```

## 3. API 设计（9 个接口）

| Method | Path | 认证 | 说明 |
|---|---|---|---|
| POST | `/api/regist` | ✗ | 注册：username/password/email 必填，密码 bcrypt 加密存储；用户名或邮箱重复 → 409 |
| POST | `/api/login` | ✗ | 登录成功返回 JWT（HS256，24h 有效）与用户 id/username |
| POST | `/api/posts` | ✓ | 创建文章：title/content 必填，作者 = token 中的 userID |
| GET | `/api/posts` | ✗ | 文章列表：分页 `?page=1&page_size=10`（默认 1/10），按 created_at 倒序，Preload 作者 |
| GET | `/api/posts/:id` | ✗ | 文章详情（Preload 作者）；不存在 → 404 |
| PUT | `/api/posts/:id` | ✓ | 更新文章：仅作者本人，非作者 → 403，不存在 → 404 |
| DELETE | `/api/posts/:id` | ✓ | 删除文章：仅作者本人，非作者 → 403，不存在 → 404（gorm.Model 软删除） |
| POST | `/api/posts/:id/comments` | ✓ | 发表评论：content 必填；文章不存在 → 404 |
| GET | `/api/posts/:id/comments` | ✗ | 某文章全部评论，按 created_at 正序，Preload 评论作者 |

### 请求/响应约定

- 请求 DTO 独立定义并加 `binding:"required"`（register/login/post/comment 各自的请求结构体），不直接 bind 到 model，防止客户端写入多余字段；校验失败 → 400 + gin 校验错误信息。
- PUT `/api/posts/:id` 为全量更新，请求体需同时提供 title 与 content（均必填）。
- `User.Password` 加 `json:"-"`，任何响应不外泄密码哈希。
- 文章/评论响应携带作者 `id` + `username`（Preload User）；统一错误格式 `{"error": "..."}`。

## 4. 错误处理与日志

状态码约定：400 参数校验失败 / 401 未带或无效 token、登录失败（用户不存在与密码错误返回同一文案，避免枚举）/ 403 已认证但非作者 / 404 资源不存在 / 409 用户名或邮箱已存在 / 500 DB 等内部错误。

日志：标准库 `log/slog`（JSON handler），io.MultiWriter 同时输出控制台与 `logs/app.log`；记录服务启动、DB 打开/迁移失败、注册重复、认证失败、500 级错误。HTTP 访问日志与 panic 恢复沿用 `gin.Default()`；GORM logger.Info 打 SQL 到控制台。

## 5. 测试交付

### test_api.sh（curl 端到端）

场景序列：注册 user1/user2 → 各自登录取 token → user1 创建文章 → user1 更新自己的文章 → user2 更新 user1 的文章（期望 403）→ user2 删除 user1 的文章（期望 403）→ user2 对文章评论 → 查询评论列表 → 未带 token 创建文章（期望 401）→ 重复注册（期望 409）→ 错误密码登录（期望 401）→ user1 删除自己的文章 → 再查详情（期望 404）。每步打印请求与状态码断言，输出保存 `test_results.txt`，结论整理进 README。

### Postman Collection

Auth / Posts / Comments 三个文件夹；login 请求的 Tests 脚本解析响应把 token 写入集合变量，后续请求 Authorization 头引用 `Bearer {{token}}`；关键用例附断言脚本（状态码 + 字段存在性）。

## 6. README

运行环境（Go ≥1.27、CGO 依赖说明：mattn/go-sqlite3 需 clang/Xcode CLT）、依赖安装（`go mod tidy`）、启动方式（`go run ./bin`）、接口文档表、curl 与 Postman 两种测试方法及结果摘要。

## 7. 已确认的决策记录

- 项目结构：分层包结构（用户选定）。
- 测试形式：curl 脚本 + Postman Collection 双交付（用户选定）。
- JWT 库用 golang-jwt/jwt/v5。
- 数据库用 SQLite（用户代码已采用），文件固定存放于 `db/` 目录。
