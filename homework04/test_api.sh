#!/usr/bin/env bash
# homework04 接口端到端测试脚本
# 前置：服务已启动（项目根目录执行 go run ./cmd/server）
# 运行：./test_api.sh 2>&1 | tee test_results.txt
# 说明：用户名/邮箱带时间戳后缀，脚本可重复执行；exit code = 失败用例数

BASE="http://localhost:8080/api"
PASS=0
FAIL=0
TS=$(date +%s)
ALICE="alice_${TS}"
BOB="bob_${TS}"

check() { # check <用例描述> <期望状态码> <实际状态码> <响应体>
  if [ "$2" = "$3" ]; then
    PASS=$((PASS + 1))
    echo "PASS  [$3] $1"
  else
    FAIL=$((FAIL + 1))
    echo "FAIL  [期望 $2, 实际 $3] $1"
  fi
  echo "      响应: $4"
  echo
}

# req <方法> <路径> <JSON body（- 表示无）> [token]
# 输出：响应体 + 最后一行 HTTP 状态码
req() {
  local method=$1 path=$2 body=$3 token=${4:-}
  local args=(-s -w '\n%{http_code}' -X "$method" "$BASE$path")
  [ -n "$token" ] && args+=(-H "Authorization: Bearer $token")
  if [ "$body" != "-" ]; then
    args+=(-H "Content-Type: application/json" -d "$body")
  fi
  curl "${args[@]}"
}

# run 执行请求并设置全局变量 BODY（响应体）/ CODE（状态码）
run() {
  local out
  out=$(req "$@")
  CODE=$(echo "$out" | tail -n1)
  BODY=$(echo "$out" | sed '$d')
}

echo "==================== 1. 用户注册与登录 ===================="
run POST /regist "{\"username\":\"$ALICE\",\"password\":\"alice123\",\"email\":\"$ALICE@test.com\"}"
check "注册用户 $ALICE" 201 "$CODE" "$BODY"

run POST /regist "{\"username\":\"$BOB\",\"password\":\"bob123\",\"email\":\"$BOB@test.com\"}"
check "注册用户 $BOB" 201 "$CODE" "$BODY"

run POST /regist "{\"username\":\"$ALICE\",\"password\":\"x123456\",\"email\":\"dup_${TS}@test.com\"}"
check "重复注册（用户名冲突）" 409 "$CODE" "$BODY"

run POST /regist "{\"username\":\"no_email_${TS}\",\"password\":\"x123456\"}"
check "注册缺 email（参数校验）" 400 "$CODE" "$BODY"

run POST /login "{\"username\":\"$ALICE\",\"password\":\"wrong-password\"}"
check "错误密码登录" 401 "$CODE" "$BODY"

run POST /login "{\"username\":\"$ALICE\",\"password\":\"alice123\"}"
check "用户 $ALICE 登录" 200 "$CODE" "$BODY"
TOKEN_ALICE=$(echo "$BODY" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

run POST /login "{\"username\":\"$BOB\",\"password\":\"bob123\"}"
check "用户 $BOB 登录" 200 "$CODE" "$BODY"
TOKEN_BOB=$(echo "$BODY" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

echo "==================== 2. 文章管理 ===================="
run POST /posts "{\"title\":\"hello gin\",\"content\":\"first post\"}"
check "未带 token 创建文章" 401 "$CODE" "$BODY"

run POST /posts "{\"title\":\"hello gin\",\"content\":\"first post by $ALICE\"}" "$TOKEN_ALICE"
check "$ALICE 创建文章" 201 "$CODE" "$BODY"
POST_ID=$(echo "$BODY" | grep -o '"ID":[0-9]*' | head -n1 | cut -d: -f2)

run GET /posts?page=1\&page_size=10 "-"
check "文章列表（分页）" 200 "$CODE" "$BODY"

run GET "/posts/$POST_ID" "-"
check "文章详情" 200 "$CODE" "$BODY"

run PUT "/posts/$POST_ID" "{\"title\":\"no content\"}" "$TOKEN_ALICE"
check "更新缺 content（参数校验）" 400 "$CODE" "$BODY"

run PUT "/posts/$POST_ID" "{\"title\":\"hello gin hacked\",\"content\":\"hacked\"}" "$TOKEN_BOB"
check "$BOB 越权更新 $ALICE 的文章" 403 "$CODE" "$BODY"

run DELETE "/posts/$POST_ID" "-" "$TOKEN_BOB"
check "$BOB 越权删除 $ALICE 的文章" 403 "$CODE" "$BODY"

run PUT "/posts/$POST_ID" "{\"title\":\"hello gin v2\",\"content\":\"updated by author\"}" "$TOKEN_ALICE"
check "作者更新自己的文章" 200 "$CODE" "$BODY"

run GET /posts/99999 "-"
check "查询不存在的文章" 404 "$CODE" "$BODY"

echo "==================== 3. 评论 ===================="
run POST "/posts/$POST_ID/comments" "{\"content\":\"nice post!\"}" "$TOKEN_BOB"
check "$BOB 对文章发表评论" 201 "$CODE" "$BODY"

run POST "/posts/$POST_ID/comments" "{\"content\":\"\"}" "$TOKEN_BOB"
check "空 content 评论（参数校验）" 400 "$CODE" "$BODY"

run POST /posts/99999/comments "{\"content\":\"ghost comment\"}" "$TOKEN_BOB"
check "评论不存在的文章" 404 "$CODE" "$BODY"

run GET "/posts/$POST_ID/comments" "-"
check "文章评论列表" 200 "$CODE" "$BODY"

echo "==================== 4. 删除文章 ===================="
run DELETE "/posts/$POST_ID" "-" "$TOKEN_ALICE"
check "作者删除自己的文章" 200 "$CODE" "$BODY"

run GET "/posts/$POST_ID" "-"
check "删除后查询文章" 404 "$CODE" "$BODY"

run GET "/posts/$POST_ID/comments" "-"
check "删除文章后查询其评论" 404 "$CODE" "$BODY"

echo "==================== 结果汇总 ===================="
echo "PASS: $PASS  FAIL: $FAIL  共 $((PASS + FAIL)) 条用例"
if [ "$FAIL" -eq 0 ]; then
  echo "全部用例通过 ✓"
else
  echo "存在失败用例 ✗"
fi
exit "$FAIL"
