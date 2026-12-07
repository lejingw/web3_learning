# Go 面试错题本（两轮测验复习）

> 日期：2026-12-07 · 范围：homework04 博客项目 + Go 语言核心
> 收录标准：两轮测验中答错、答偏或没答的考点。每节结构：考点 → 正确答案（含代码）→ 一句话记忆。
> 建议复习法：先看"一句话记忆"自测，能复述就跳过正文，最后做末尾的自测清单。

---

## 1. JWT 三段结构与 alg 攻击（原 Q3 / 变式 A1、A2 ❌）

### 三段结构

```
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9  .  eyJ1c2VySWQiOjF9  .  5X6Jtqt1IlGcETuTP_ACOH...
─────────── Header ─────────────────────  ─── Payload ────  ────── Signature ──────
{"alg":"HS256","typ":"JWT"}               {"userId":1,...}   HMAC-SHA256(前两段, 密钥)
```

| 段 | 内容 | 关键点 |
|---|---|---|
| Header | 签名算法、token 类型 | **声明**用什么算法，攻击入口 |
| Payload | claims（userId、username、exp 等） | Base64URL **编码，可逆**，不是加密 |
| Signature | 对前两段的签名 | **防篡改的核心**，只有持有密钥的一方能生成 |

签名保证**完整性**，不保证机密性——任何人拿到 token 都能解出 payload。

### alg 攻击（两种）

- **alg=none**：把 header 的 alg 改成 `none`、签名段留空，若服务端接受无签名 token 则直接伪造通过。
- **RS256→HS256 密钥混淆（A1 场景）**：服务端用 RS256（私钥签名、公钥验签，公钥公开）。攻击者把 alg 改成 HS256，用**公开的公钥**当 HMAC 密钥自己签一个 payload。若服务端按 header **自己声明的**算法验签，就会拿公钥做 HMAC 验签——恰好通过。

### 防御：验签时锁死算法，绝不信 header 的自述

我们的代码（`internal/middleware/auth.go` 的 `parseToken`）就是这么做的：

```go
jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
    // 白名单校验：只接受 HMAC 家族，token 说自己是别的算法一律拒绝
    if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
        return nil, errors.New("unexpected signing method")
    }
    return j.secret, nil
})
// 也可以用库自带的选项：jwt.ParseWithClaims(..., jwt.WithValidMethods([]string{"HS256"}))
```

### payload 里能放什么（A2）

能放：非敏感标识（userId、username）、时间字段、权限声明。
**绝对不放**：密码、密钥、身份证号等敏感信息——Base64URL 解码即读，抓包、浏览器 localStorage、日志里都可能泄露。

> **一句话记忆：签名管"没被改过"，不管"没人看见"；算法由验签方说了算，不听 token 自吹。**

---

## 2. bcrypt vs MD5/SHA256（原 Q2 ⚠️）

| | MD5 / SHA256 | bcrypt |
|---|---|---|
| 速度 | 极快（GPU 每秒数十亿次）→ 利于攻击者暴力碰撞 | **慢哈希**，cost 因子控制轮数（DefaultCost=10 即 2^10 轮），单次校验毫秒级 |
| 盐 | 无（需自己拼） | **自动内嵌随机盐**：同一密码每次哈希结果都不同 |
| 彩虹表 | 预计算表可直接反查 | 盐随机 → 每个哈希都独立，彩虹表失效 |

项目对应：注册 `bcrypt.GenerateFromPassword`，登录 `bcrypt.CompareHashAndPassword`（内部完成取盐+多轮比对）。

> **一句话记忆：快哈希帮的是攻击者；bcrypt 靠"慢 + 自动盐"让暴力破解和彩虹表同时失效。**

---

## 3. 项目介绍的标准答法（原 Q1 ⚠️）

漏了三块：完整功能（更新/删除的**作者权限控制**是最大亮点）、测试覆盖（23 条 curl + 18 条 Postman 断言全通过）、一句架构概括。模板：

> "分层结构的 Gin 博客后端：入口读 viper 配置，路由层挂 JWT 认证中间件，handler 层做业务，GORM + SQLite 做数据层。核心设计是**读接口公开、写接口需 Bearer token，更新/删除在 handler 层做作者归属校验**（非作者 403）；数据用软删除；日志 slog 双写。9 个接口有 41 条自动化断言覆盖，全部通过。"

---

## 4. 认证 vs 授权 & 检查-写入竞态（原 Q7 ❌）

- **认证（401）**：你是谁——JWT 验签。
- **授权（403）**：你能干什么——`post.UserID == userID` 归属比对。（这半你答对了）

竞态半题答反了：**先查后写之间文章被删，继续执行是会出 bug 的**——请求里加载的副本 `DeletedAt` 为 NULL，`Save()` 全字段回写会把软删记录"复活"（TOCTOU：check 与 use 之间状态变了）。

正确姿势：存在性 + 归属放进**同一条 SQL 的 WHERE 条件**，用 `RowsAffected` 判断结果，原子且少一次查询：

```go
res := h.db.Model(&models.Post{}).
    Where("id = ? AND user_id = ?", id, userID). // 存在 && 是作者，一步到位
    Updates(map[string]any{"title": req.Title, "content": req.Content})
if res.RowsAffected == 0 {
    c.JSON(http.StatusForbidden, gin.H{"error": "only the author can update this post"})
    return
}
```

> **一句话记忆：两步检查永远竞争不过并发，条件更新一条 SQL 收口，看 RowsAffected 定结果。**

---

## 5. DTO 与字段注入（原 Q8 ⚠️）

直接 `ShouldBindJSON(&models.User{})` 的风险叫 **mass assignment（字段注入）**：JSON 里多塞一个你没想到的字段（`ID`、`CreatedAt`，将来模型加了 `Role`/`Status` 字段）会被直接 bind 进 model 并写库。

独立 DTO 的三个好处：

1. **白名单**：只有 DTO 里声明的字段进得来；
2. **校验集中**：`binding:"required,email"` 挂在契约层，不污染数据模型；
3. **解耦**：API 契约和表结构可以独立演进。

> **一句话记忆：DTO 是接口的白名单，model 是库的全集——永远别让客户端直接写全集。**

---

## 6. GORM 软删除与 N+1（原 Q9 ✅/Q10 ✅ 补漏）

- `gorm.Model` = `ID` + `CreatedAt` + `UpdatedAt` + `DeletedAt`。
- 删除：`DELETE` 不会发出，实际是 `UPDATE posts SET deleted_at = now WHERE id = ?`；后续查询自动拼 `WHERE deleted_at IS NULL`。
- 查含已删除：**`db.Unscoped()`**（API 名要记住），真删则 `Unscoped().Delete()`。
- `Preload("User")` = 2 条 SQL：先查 posts，再 `SELECT * FROM users WHERE id IN (...)` 批量回填。
- N+1：循环里逐条查关联（GORM 无懒加载，手写 `for { 查关联 }` 就会中招）；解法 Preload / Joins / 批量 IN 查询。

> **一句话记忆：软删是 UPDATE 时间戳，Unscoped 破例；关联要么 Preload 批量拿，要么就是 N+1。**

---

## 7. slice 扩容与可见性（原 Q13 ⚠️ / 变式 C1、C2 ❌）

### 底层结构

slice = `{指向底层数组的指针, len, cap}`。传参复制的是这个三元组（浅拷贝），**底层数组共享**。

### 扩容规则（Go 1.18+，"翻倍"是旧版答案）

- 新 cap < 256：翻倍；
- ≥ 256：约 **1.25 倍**平滑增长（`newcap += (newcap + 3*256)/4` 迭代到够用）。

### append 可见性（核心陷阱）

- **没扩容**：写的是共享数组——对已有元素的修改调用方看得到；但新增元素在调用方 len 之外，**看不到**。
- **扩容了**：底层数组整个换掉，函数内的任何修改调用方**都看不到**。

### C1 答案

```go
func appendTo(s []int) []int {
    s = append(s, 99) // 情况一: 扩容换数组；情况二: cap 富余，写共享数组
    s[0] = 100
    return s
}
```

- 情况一 `a := []int{1,2,3}`（cap=3）：append 扩容，s 指向**新**数组，后续 s[0]=100 改的也是新数组
  → `a=[1 2 3]`，`b=[100 2 3 99]`
- 情况二 `a2 := make([]int,3,10)`（cap=10）：append 不扩容，写进**共享**数组 index 3，s[0]=100 同样落在共享数组上
  → `a2=[100 2 3]`（len 3，第 4 个元素看不见但已在内存里），`b2=[100 2 3 99]`

### C2 答案

`sub := s[1:3]`（共享底层数组）：

1. `sub[0] = X`：**一定影响** s（同一块内存，改的是 s[1]）；
2. `append(sub, 99)`：**看情况**——写入位置 = 共享数组 index 3；若该位置在 s 的 len 内（s 是 len≥4 的切片），会**覆盖 s[3] 的值**（s 的 len 不变，但元素被偷改）；若 sub 的 cap 已满触发扩容，则与新数组写入，不影响 s；
3. 彻底"分道扬镳"：任一方触发**扩容/重新分配**（或显式 `make+copy`）之后，两边才真正独立。

> **一句话记忆：共享看 cap，改没改看扩没扩；函数里动 slice，规范是 return 出去。**

---

## 8. defer 与命名返回值（原 Q17 ❌ / 变式 B1、B2 ❌）

### 执行模型

`return x` 分三步：① 求值 x → ② **存入返回槽** → ③ 执行 defer → 真正返回。
命名返回值 `(x int)` 的 x **就是返回槽本身**，defer 改它 = 改返回值；匿名返回值在 ①② 已经拷贝走，defer 改局部变量无效。

### B1 答案

- `f1() int`：返回 **0**——return 先把 x 的值 0 拷进返回槽，defer 的 `x++` 改的是局部变量，返回槽不动。
- `f2() (x int)`：返回 **1**——x 就是返回槽，defer 的 `x++` 直接作用在返回值上。

### B2 答案（生产事故级）

签名改成匿名 `error` 后：panic 发生时没有正常 return 路径，recover 捕获了 panic，但函数返回的是**返回槽的零值 nil**——调用方拿到 `err == nil`，以为一切正常，**panic 被无声吞掉**。这就是 recover 必须配命名返回值的原因。

> **一句话记忆：defer 只改得动"命名返回值"；recover 不配命名返回值 = 吞 panic。**

---

## 9. interface 底层与 nil 陷阱（原 Q18 ⚠️）

interface 变量 = `(动态类型 tab, 动态值 data)` 二元组：

```go
var p *User = nil
var i any = p        // i 的动态类型 = *User（非nil），动态值 = nil
i == nil             // false！type 和 value 必须**都是 nil** 才等于 nil
```

经典踩坑：函数返回 `(*T, error)`，err 为 nil 时 `return p, nil` 之前先赋给接口再判断。正确判空：不要把具体类型 nil 指针塞给接口再判 nil。

> **一句话记忆：接口判 nil 看"类型 + 值"两个格子，装了 nil 指针的接口不是 nil 接口。**

---

## 10. GMP 调度（原 Q19 ❌）

| | 全称 | 是什么 |
|---|---|---|
| G | Goroutine | 用户态协程，初始栈 2KB 可增长 |
| M | Machine | **OS 内核线程**，真正跑代码的实体 |
| P | Processor | 逻辑处理器，持**本地运行队列**，数量 = `GOMAXPROCS`（默认 CPU 核数） |

关系：M 必须绑定一个 P，才能从 P 的队列取 G 执行；P 的队列空了会从别的 P **偷任务（work stealing）**；G 陷入阻塞系统调用时 M 让出 P 给其他 M 用。

> **一句话记忆：G 是活儿，M 是工人，P 是工位——工人没工位干不了活，工位数由 GOMAXPROCS 定。**

---

## 11. channel 规则速查（原 Q15 ✅ 补漏）

| 操作 | nil channel | 已关闭 channel | 正常 channel |
|---|---|---|---|
| 读 `<-ch` | 永久阻塞 | **立即返回零值**，`v, ok := <-ch` 的 ok=false | 阻塞或有数据 |
| 写 `ch <-` | 永久阻塞 | **panic** | 阻塞或缓冲有位 |
| close | panic | **panic** | 正常 |

close 责任：**发送方**（你 homework02 里 `defer close(job)` 就是为了让 `for range` 的接收方能退出）。

---

## 12. map 并发与 sync.Map（原 Q14 ⚠️）

- 并发写 map → `fatal error: concurrent map writes`，**不可 recover**，进程直接挂。
- `sync.Mutex/RWMutex + map`：适合写多、需要复合操作（读-改-写）的场景，控制粒度自由。
- `sync.Map`：适合**读多写少、key 集合稳定**（典型：缓存、连接表）；写频繁时内部 dirty 提升反而更慢。

> **一句话记忆：sync.Map 是"读缓存特化"，不是"并发 map 的默认答案"。**

---

## 13. 指针接收者方法集（原 Q21 ⚠️）

方法集规则：`*T` 包含全部方法（值 + 指针接收者）；`T` 只包含值接收者方法。所以：

1. 类型要满足接口时，若方法是指针接收者，必须用 `&T{}` 或 `*T` 变量（值变量不行，且**值不可寻址时编译不过**）；
2. 指针接收者才能在方法内修改接收者状态（`(h *PostHandler)` 若是值接收者，改字段改的是副本）；
3. 惯例：只要有方法用了指针接收者，整个类型统一用指针接收者。

---

## 14. GC 三色标记与写屏障（原 Q20 未答）

- **三色**：白（未访问，最终可回收）/ 灰（已 reach、待扫描其引用）/ 黑（已扫描完，确认存活）。
- 流程：从根（栈、全局变量）出发把对象标灰 → 逐个取灰对象扫描引用、引用者标灰、自己标黑 → 结束后白色的就是垃圾，清扫。
- **并发标记的难题**：标记的同时用户 goroutine 在改指针，可能把"黑对象到白对象的新引用"漏掉，导致活对象被回收。
- **写屏障**：编译器在指针赋值处插一小段代码，并发标记期间记录这种变化（Go 1.8+ 用混合写屏障），保证不漏标。
- STW 只剩标记开始前（开启写屏障）和结束时（清理统计）两个极短暂停。

> **一句话记忆：三色是记账法，写屏障是并发改账时的补录员，现代 Go 的 STW 是亚毫秒级。**

---

## 15. goroutine 泄漏（原 Q16 未答）

定义：goroutine 永久阻塞、无法退出，数量随请求堆积，内存与调度开销持续增长。

高发场景：

1. **无缓冲 channel 发送无接收方**：`ch <- v` 永久阻塞在发送侧；
2. **`for range` channel 无人 close**：接收侧永久阻塞——你 homework02 用 `defer close(job)` 就是在防这个；
3. **下游超时但上游不感知**：慢 RPC 挂起的 goroutine 等永远不来的响应。

防范：谁生产谁 close；用 `context` 传递取消/超时让等待方能退出；压测时盯 `runtime.NumGoroutine()` 和 pprof 的 goroutine profile。

> **一句话记忆：每个 goroutine 都要有一条"必然能走到的退出路径"，close 和 context 就是那条路。**

---

## 16. SQLite 并发写与演进路径（原 Q22 未答）

SQLite 是**单写者**模型：任一时刻只允许一个写事务（库级写锁），并发写直接报 `SQLITE_BUSY: database is locked`。

缓解（不换库）：开 **WAL 模式**（读写不再互斥，写仍串行）+ `busy_timeout`（写冲突时排队重试）+ 服务侧把写请求串行化/限流。

演进（换库）：

1. MySQL / PostgreSQL：MVCC + 行级锁，多写并发天然支持——作业项目的标准下一步；
2. 写热点表（如计数、评论）加缓存或消息队列削峰。

> **一句话记忆：SQLite 一个本子一支笔；WAL 让人边读边写，但笔还是一支。**

---

## 17. 优雅退出（原 Q23 未答）

`r.Run(":8080")` 底层是 `http.ListenAndServe`，收到 SIGTERM 直接被杀——**在途请求全部中断**。正确写法：

```go
srv := &http.Server{Addr: ":8080", Handler: r}

go func() {
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        slog.Error("server exited", "err", err)
    }
}()

// 等 Ctrl+C / k8s 发终止信号
ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
defer stop()
<-ctx.Done()

slog.Info("shutting down...")
// 不再接新请求，等在途请求处理完（上限 5 秒）
shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
if err := srv.Shutdown(shutdownCtx); err != nil {
    slog.Error("forced shutdown", "err", err)
}
// 顺带补上 Q11 发现的遗漏：关闭数据库连接
sqlDB, _ := db.DB()
sqlDB.Close()
```

> **一句话记忆：Shutdown = 关门谢客 + 让店里客人吃完再走；r.Run 是直接拉闸。**

---

## 附：自测清单（全部能脱口而出才算过）

- [ ] JWT 三段各是什么？签名保证什么、不保证什么？
- [ ] alg=none 和 RS256→HS256 攻击原理？防御代码怎么写（说出现目项目里的那段）？
- [ ] bcrypt 靠哪两点碾压 MD5？
- [ ] TOCTOU 场景描述一遍，条件更新那条 SQL 怎么写？
- [ ] mass assignment 是什么？DTO 三个好处？
- [ ] 软删除的 UPDATE 语句？Unscoped() 干什么？
- [ ] slice 扩容规则（1.18+）？append 后调用方何时看得见？
- [ ] C1 两种情况的输出各是什么，为什么？
- [ ] 命名返回值 + defer 的执行四步？recover 不配命名返回值会怎样？
- [ ] interface 判 nil 为什么可能 false？
- [ ] G/M/P 各是什么，谁绑谁，GOMAXPROCS 控制谁？
- [ ] 向已关闭 channel 读/写各发生什么？谁负责 close？
- [ ] sync.Map 适合什么场景？
- [ ] 值/指针接收者方法集差异？
- [ ] 三色标记三种颜色含义？写屏障解决什么？
- [ ] goroutine 泄漏的两个经典场景？
- [ ] SQLite 并发写为什么报错？WAL 改善了什么、没改善什么？
- [ ] 优雅退出的完整流程（信号 → Shutdown → 关 DB）？
