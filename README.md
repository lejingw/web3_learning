# web3_learning —— Go 学习作业合集

Go 后端学习路径的作业仓库：从算法与语法基础、并发编程、GORM 数据库操作，进阶到完整的 Gin Web 服务开发。每个作业是独立的 Go module，互不依赖。

## 作业一览

| 目录 | 主题 | 关键内容 | 运行方式 |
|---|---|---|---|
| [homework01](homework01/) | 算法基础 | 8 道题：只出现一次的数字、回文数、有效括号、最长公共前缀、加一、删除有序数组重复项、合并区间、两数之和 | `go test -v` |
| [homework02](homework02/) | Go 语法与并发 | 指针、面向对象、goroutine、channel、锁与同步 | `go run homework_xxx.go`（每文件一个独立 demo） |
| [homework03](homework03/) | GORM 数据库 | 建模与关联（User/Post/Comment）、常用查询、钩子 | `go test -v ./...` |
| [homework04](homework04/) | Web 服务开发 | Gin + GORM + SQLite 博客后端：JWT 认证、文章 CRUD、评论、viper 配置、slog 日志 | `go run ./bin`（详见其 README） |

## 运行环境

- Go ≥ 1.27（开发使用 go1.27.1）
- homework03 / homework04 使用 SQLite（CGO，底层 mattn/go-sqlite3），需要本机 C 编译器：
  - macOS：Xcode Command Line Tools（`xcode-select --install`）
  - Linux：gcc（`apt install build-essential`）
- homework04 的接口测试可选装 Postman CLI

## 各作业要点

### homework01 算法基础

`homework.go` 内 8 个函数 + `homework_test.go` 表驱动测试；push 后 GitHub Actions（`.github/workflows/grading.yml`）自动运行测试评分。

### homework02 Go 语法与并发

按主题分文件的独立小程序，每个文件含自己的 `main`，需单文件运行：

- `homework_pointer.go`：指针
- `homework_object_orinted.go`：结构体与方法（面向对象）
- `homework_goroutine.go`：goroutine 与 sync
- `homework_channel.go`：channel 与 close/range 配合
- `homework_lock.go`：互斥锁

### homework03 GORM

测试驱动的 GORM 练习（`package basic`）：

- `01_init_db_test.go`：建表与关联建模（User —Post—Comment，一对多 Has Many）
- `02_gorm_query_test.go`：常用查询
- `03_gorm_hook_test.go`：钩子——评论全部删除后由 `AfterDelete` 把文章的评论状态置为“无评论”

SQLite 文件落在 `db/` 目录，连接工具在 `utils/`。

### homework04 个人博客系统后端

分层结构（`bin` 入口 + `internal/{config, database, models, middleware, handler, router}`）的完整 REST 服务：

- **认证**：注册/登录（bcrypt 加密）、JWT（golang-jwt/jwt/v5，HS256，24h 有效），写接口需 `Authorization: Bearer <token>`
- **业务**：文章 CRUD（仅作者可更新/删除，越权 403）、评论发表与列表，读接口公开
- **配置**：viper 读取 `configs/config.yaml`（端口、JWT 密钥/有效期、DB 与日志路径），缺省项有代码默认值
- **日志**：`log/slog` JSON 双写控制台 + `logs/app.log`；gin 访问日志 + Recovery
- **测试**：`test_api.sh` 23 条 curl 用例 + Postman 集合 18 条断言，全部通过

接口文档、错误码约定与测试结果详见 [homework04/README.md](homework04/README.md)。

## 目录结构

```
web3_learning/
├── homework01/     # 算法基础（8 题，GitHub Actions 自动评分）
├── homework02/     # Go 语法与并发练习（单文件 demo）
├── homework03/     # GORM 练习（测试驱动）
├── homework04/     # Gin 博客后端（完整 Web 服务）
├── .github/workflows/grading.yml
├── LICENSE
└── README.md
```
