# homework04 个人博客系统后端

Go + Gin + GORM + SQLite 实现的个人博客后端：JWT 用户认证、文章 CRUD（仅作者可更新/删除）、评论功能、统一错误处理与 slog 日志。

## 运行环境

- Go ≥ 1.27（开发使用 go1.27.1）
- SQLite 驱动 `gorm.io/driver/sqlite` 基于 CGO（底层 mattn/go-sqlite3），需要本机 C 编译器：
  - macOS：Xcode Command Line Tools（`xcode-select --install`）
  - Linux：gcc（`apt install build-essential`）
- Postman CLI（可选，用于集合跑批测试）

## 安装与启动

```bash
cd homework04
go mod tidy          # 安装依赖
go run ./bin  # 启动（读 configs/config.yaml，默认 :8080）
```

启动后：

- 接口地址：`http://localhost:8080/api`
- 数据库文件：`db/blog_sqlite.db`（首次启动自动建表，删除该文件即重置数据）
- 运行日志：`logs/app.log`（slog JSON 格式，同时输出到控制台；HTTP 访问日志由 gin 打印）

## 配置管理（viper）

配置由 [viper](https://github.com/spf13/viper) 统一管理：默认读取 `configs/config.yaml`，可用 `--config` 指定其他路径；文件不存在时使用代码内默认值，文件存在但 YAML 语法错误则启动即报错退出。

| 配置项 | 默认值 | 说明 |
|---|---|---|
| `server.port` | `8080` | HTTP 监听端口 |
| `jwt.secret` | `your-secret-key-change-in-production` | HS256 签名密钥（生产环境务必更换，勿提交真实值） |
| `jwt.expire_hours` | `24` | token 有效期（小时） |
| `database.path` | `db/blog_sqlite.db` | SQLite 文件路径（目录自动创建） |
| `log.dir` / `log.file` | `logs` / `app.log` | 日志目录与文件名 |

```bash
go run ./bin                         # 读取 configs/config.yaml
go run ./bin --config /path/to.yaml  # 指定其他配置文件
```

## 目录结构

```
homework04/
├── configs/config.yaml             # 应用配置（viper）
├── bin/main.go              # 入口：读配置 → 初始化日志/DB → 注册路由 → 启动
├── internal/
│   ├── config/config.go            # viper 加载配置 + 默认值
│   ├── database/db.go              # gorm 连接 + AutoMigrate（进程内单例）
│   ├── models/models.go            # User / Post / Comment 模型
│   ├── middleware/auth.go          # JWT 签发/解析 + 认证中间件
│   ├── handler/                    # auth.go 注册登录 / post.go 文章 / comment.go 评论
│   └── router/router.go            # 路由注册（公开读、认证写）
├── test_api.sh                     # curl 端到端测试脚本（23 条用例）
├── test_results.txt                # curl 测试结果
├── postman/blog.postman_collection.json  # Postman 集合（18 条断言）
├── test_results_postman.txt        # Postman CLI 跑批结果
└── logs/app.log                    # 运行日志（gitignore）
```

## 接口文档

认证方式：登录成功后拿到 `token`，后续请求携带 Header `Authorization: Bearer <token>`（有效期 24 小时）。

| Method | Path | 认证 | 说明 | 成功码 |
|---|---|---|---|---|
| POST | `/api/regist` | ✗ | 注册，body：`{"username","password","email"}` | 201 |
| POST | `/api/login` | ✗ | 登录，返回 `{"token","user":{id,username}}` | 200 |
| POST | `/api/posts` | ✓ | 创建文章，body：`{"title","content"}` | 201 |
| GET | `/api/posts` | ✗ | 文章列表，query：`page`（默认 1）、`page_size`（默认 10） | 200 |
| GET | `/api/posts/:id` | ✗ | 文章详情（含作者信息） | 200 |
| PUT | `/api/posts/:id` | ✓ | 更新文章（**仅作者**），body：`{"title","content"}` 全量更新 | 200 |
| DELETE | `/api/posts/:id` | ✓ | 删除文章（**仅作者**，软删除） | 200 |
| POST | `/api/posts/:id/comments` | ✓ | 发表评论，body：`{"content"}` | 201 |
| GET | `/api/posts/:id/comments` | ✗ | 某文章的全部评论（时间正序） | 200 |

### 请求/响应示例

注册：

```bash
curl -X POST http://localhost:8080/api/regist \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"alice123","email":"alice@test.com"}'
# {"message":"User registered successfully","user":{"id":1,"username":"alice"}}
```

登录并创建文章：

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"alice123"}' | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

curl -X POST http://localhost:8080/api/posts \
  -H 'Content-Type: application/json' -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"hello gin","content":"first post"}'
# {"ID":1,"CreatedAt":"...","UpdatedAt":"...","DeletedAt":null,
#  "title":"hello gin","content":"first post","userId":1,
#  "user":{"ID":1,...,"username":"alice","email":"alice@test.com"}}
```

密码字段（`User.Password`）带 `json:"-"`，任何响应都不会泄露密码哈希。

### 错误码约定

| 状态码 | 场景 |
|---|---|
| 400 | 参数校验失败（缺字段、email 格式错、路径 id 非法） |
| 401 | 未带/无效 token、用户名或密码错误 |
| 403 | 已认证但非文章作者，尝试更新/删除他人文章 |
| 404 | 文章或目标资源不存在 |
| 409 | 注册时用户名或邮箱已存在 |
| 500 | 数据库等内部错误（同时写 slog ERROR 日志） |

错误响应统一为 `{"error": "..."}`。

## 测试

### 方式一：curl 脚本（23 条用例）

```bash
# 终端 1：启动服务
go run ./bin

# 终端 2：执行脚本（用户名带时间戳后缀，可重复执行）
./test_api.sh 2>&1 | tee test_results.txt
```

覆盖场景：注册两个用户、重复注册（409）、缺 email（400）、错误密码（401）、双方登录、未带 token 创建文章（401）、创建/列表/详情/更新/删除文章、越权更新与删除（403）、参数校验（400）、不存在的文章（404）、评论创建/空 content（400）/评论不存在的文章（404）/评论列表、删除文章后查询（404）。

最近一次运行结果（见 `test_results.txt`）：

```
PASS: 23  FAIL: 0  共 23 条用例
全部用例通过 ✓
```

### 方式二：Postman Collection（18 条断言）

导入 `postman/blog.postman_collection.json` 到 Postman，按文件夹顺序执行（Auth → Posts → Comments → Teardown）。Login 请求的 Tests 脚本会自动把 token 写入集合变量，后续请求自动携带 `Bearer {{token}}`；Create post 自动记录 `postId` 供后续请求使用。

CLI 跑批（结果见 `test_results_postman.txt`）：

```bash
postman collection run postman/blog.postman_collection.json
# assertions: 18 executed, 0 failed
```

说明：越权更新/删除（403）需要两个不同用户的 token，已由 curl 脚本覆盖，Postman 集合（单 token）不重复覆盖。

## 实现要点

- **分层结构**：`bin` 入口 → `internal/router` 组装路由 → `internal/handler` 业务处理 → `internal/models` + `internal/database` 数据层，`internal/middleware` JWT 认证；依赖通过构造函数注入（`NewPostHandler(db)`），DB 连接进程内只创建一次。
- **配置管理**：viper 读取 `configs/config.yaml`（`--config` 可换路径），缺省项有代码默认值兜底；端口、JWT 密钥/有效期、DB 路径、日志路径全部来自配置，经 `middleware.NewJWT(cfg)`、`database.Init(cfg)` 注入。
- **密码安全**：bcrypt（`golang.org/x/crypto/bcrypt`，DefaultCost）加密存储，登录用 `CompareHashAndPassword` 校验。
- **JWT**：`golang-jwt/jwt/v5`，HS256 签名，Claims 携带 `userId`/`username`，24 小时过期；中间件校验签名算法防算法替换攻击。
- **权限控制**：更新/删除前校验 `post.UserID == token 中的 userId`，不匹配返回 403。
- **软删除**：模型内嵌 `gorm.Model`（含 `DeletedAt`），删除为软删除，查询自动过滤已删除记录。
- **日志**：`log/slog` JSON 格式双写（控制台 + `logs/app.log`），记录启动、注册/登录失败、越权访问、500 级错误；HTTP 访问日志与 panic 恢复用 `gin.Default()`；GORM `logger.Info` 打印 SQL。
