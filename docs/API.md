# BugManager 开放 API 使用文档（AK/SK）

> **一句话结论：配置好服务地址（域名）+ AK/SK 就可以调用了。** 无需登录、无需 JWT、无需 Cookie。

```text
你只需要两样东西:
├── 域名/地址   如 https://bug.example.com 或 http://10.0.0.5:38661
└── AK/SK      在网页「个人设置 → API 密钥」创建
```

---

## 1. 获取 AK/SK

1. 浏览器登录 BugManager
2. 进入 **个人设置 → API 密钥(AK/SK)**
3. 点击 **创建密钥**，填写名称（如"CI 流水线"），确认
4. 弹窗中会显示 **Access Key** 和 **Secret Key**，立即复制保存

> ⚠️ **Secret Key 仅此一次展示**，关闭弹窗后无法再查看。遗失只能删除重建。
>
> 每个用户最多 10 个密钥；密钥的权限 = 你的账户权限（能看到哪些项目，密钥就能操作哪些）。

---

## 2. 调用方式

所有接口均为 `POST/GET/PUT/DELETE <域名>/api/v1/...`，每次请求携带 3 个请求头：

| 请求头 | 内容 |
|---|---|
| `X-Access-Key` | 你的 AK |
| `X-Timestamp` | 当前 Unix 时间戳（秒） |
| `X-Sign` | 签名 |

### 签名算法（HMAC-SHA256）

```text
canonical = AK + "\n" + timestamp + "\n" + METHOD + "\n" + URI + "\n" + sha256hex(body)
X-Sign    = hex( HMAC-SHA256( SK, canonical ) )        # 小写十六进制
```

- `METHOD`：大写，如 `GET` / `POST` / `PUT`
- `URI`：**必须与实际请求完全一致**，含查询串，如 `/api/v1/bugs?page=1&status=OPEN`
- `body`：原始请求体字节；GET/DELETE 无 body 时对**空字符串**取 sha256
- 时间戳与服务端偏差需在 **±5 分钟**内（防重放）

---

## 3. 快速上手

### 方式一：Python（推荐，复制即用）

```python
import hashlib, hmac, json, time, requests

BASE = "https://bug.example.com"     # 你的域名,不带末尾斜杠
AK   = "AKxxxxxxxxxxxxxxxx"
SK   = "你的SK"

def api(method, uri, body=None):
    raw = b"" if body is None else json.dumps(body).encode()
    ts = str(int(time.time()))
    canonical = "\n".join([AK, ts, method, uri, hashlib.sha256(raw).hexdigest()])
    sign = hmac.new(SK.encode(), canonical.encode(), hashlib.sha256).hexdigest()
    headers = {"X-Access-Key": AK, "X-Timestamp": ts, "X-Sign": sign}
    r = requests.request(method, BASE + uri, headers=headers, json=body)
    return r.json()   # {"code": 0, "message": "success", "data": ...}
```

> 注意 body 序列化：签名用的是 `json.dumps(body)` 的字节，发请求时 requests 的 `json=body` 参数也是同样序列化（键顺序一致），两边一致即可。若担心序列化差异，可改用 `data=raw` + `Content-Type: application/json`，保证签名和发送的是**同一份字节**。

### 方式二：Python（零依赖，标准库）

```python
import hashlib, hmac, json, time, urllib.request

BASE = "https://bug.example.com"
AK, SK = "AKxxxxxxxxxxxxxxxx", "你的SK"

def api(method, uri, body=None):
    raw = b"" if body is None else json.dumps(body).encode()
    ts = str(int(time.time()))
    canonical = "\n".join([AK, ts, method, uri, hashlib.sha256(raw).hexdigest()])
    sign = hmac.new(SK.encode(), canonical.encode(), hashlib.sha256).hexdigest()
    req = urllib.request.Request(BASE + uri, data=raw if raw else None, method=method, headers={
        "X-Access-Key": AK, "X-Timestamp": ts, "X-Sign": sign,
        **({"Content-Type": "application/json"} if raw else {}),
    })
    with urllib.request.urlopen(req) as resp:
        return json.loads(resp.read().decode())
```

### 方式三：curl + openssl（单次调试）

```bash
AK="AKxxxxxxxxxxxxxxxx"; SK="你的SK"
TS=$(date +%s)
URI="/api/v1/bugs?page=1"

# GET 无 body:对空字符串取 sha256
BODY_HASH=$(printf '' | shasum -a 256 | awk '{print $1}')
SIGN=$(printf "$AK\n$TS\nGET\n$URI\n$BODY_HASH" \
  | openssl dgst -sha256 -hmac "$SK" -hex | awk '{print $NF}')

curl -s "https://bug.example.com$URI" \
  -H "X-Access-Key: $AK" -H "X-Timestamp: $TS" -H "X-Sign: $SIGN"
```

---

## 4. 常用接口

| 操作 | 方法与路径 | Body 示例 |
|---|---|---|
| Bug 列表 | `GET /api/v1/bugs` | — |
| Bug 详情 | `GET /api/v1/bugs/:id` | — |
| 提交 Bug | `POST /api/v1/bugs` | 见下 |
| 修改状态/字段 | `PUT /api/v1/bugs/:id` | `{"status": "RESOLVED"}` |
| 指派负责人 | `PUT /api/v1/bugs/:id` | `{"assignee_id": 2}` |
| 添加评论 | `POST /api/v1/bugs/:id/comments` | `{"content": "已修复,请验证"}` |
| 评论列表 | `GET /api/v1/bugs/:id/comments` | — |
| 操作历史 | `GET /api/v1/bugs/:id/history` | — |
| 附件列表 | `GET /api/v1/bugs/:id/attachments` | — |
| 项目列表 | `GET /api/v1/projects` | — |
| Dashboard 统计 | `GET /api/v1/dashboard` | — |

### 列表过滤参数（GET /api/v1/bugs）

```text
project_id     项目 ID
status         OPEN / IN_PROGRESS / RESOLVED / CLOSED / REOPENED
severity       BLOCKER / CRITICAL / MAJOR / MINOR
priority       P0 / P1 / P2 / P3
assignee_id    负责人用户 ID
creator_id     创建人用户 ID
keyword        搜索编号/标题/描述
unresolved     true = 未关闭
page/page_size 分页,默认 1/20
sort           bug_no | created_at | updated_at
order          asc | desc
```

### 提交 Bug 示例

```python
api("POST", "/api/v1/bugs", {
    "project_id": 1,             # 必填,项目 ID
    "title": "登录页验证码不刷新", # 必填
    "severity": "MAJOR",          # 必填: BLOCKER/CRITICAL/MAJOR/MINOR
    "priority": "P1",             # 可选,默认 P2
    "bug_type": "前端",           # 可选
    "version": "v1.2.0",          # 可选,影响版本
    "description": "## 复现步骤\n1. 打开登录页\n2. 输入错误密码",  # 可选,Markdown
    "assignee_id": 2,             # 可选,指派负责人
})
```

成功响应：

```json
{"code": 0, "message": "success", "data": {"id": 42, "bug_no": "OPS-42", "status": "OPEN", ...}}
```

分页接口的 `data` 结构为 `{"items": [...], "total": 100, "page": 1, "page_size": 20}`。

---

## 5. 权限说明

AK/SK 调用 = 密钥属主的身份，与网页登录完全一致：

- 必须是**项目成员**（或管理员）才能操作该项目下的 Bug
- **状态流转**：项目内所有成员可操作
- **修改内容字段**（标题/严重程度/负责人等）：仅创建人、负责人、管理员
- 管理员专用接口（用户管理、项目创建/归档、删 Bug）需要密钥属主是管理员

安全设计：

- **密钥不能管理密钥**：`/apikeys` 接口仅限网页登录，泄露的密钥无法创建新密钥维持访问
- 账户被禁用、密钥被禁用/删除后，**立即失效**（无需等待任何过期时间）

---

## 6. 错误排查

| 现象 | 原因与解决 |
|---|---|
| `401 签名校验失败` | 签名不对。最常见：① URI 与实际请求不一致（多/少了查询串、参数顺序不同）② body 序列化不一致（签名和发送的不是同一份字节）③ SK 复制错误 |
| `401 请求时间戳无效或已过期` | 本机时间与服务器偏差超过 5 分钟，校时后重试 |
| `401 无效的 Access Key` | AK 错误或密钥已被删除 |
| `401/403 API 密钥已被禁用` / `账户不可用或已被禁用` | 到「个人设置 → API 密钥」重新启用，或找管理员 |
| `403 没有权限执行此操作` | 不是项目成员，或无权修改该字段（见上方权限说明） |
| `404 资源不存在` | ID 错误，或该 Bug 所在项目你无权访问 |

调试建议：先用 `GET /api/v1/bugs?page=1`（无 body）跑通签名，再试带 body 的 POST/PUT——绝大多数签名问题出在 body 序列化不一致。

---

## 7. 完整示例：CI 流水线自动报 Bug + 自动关单

```python
import hashlib, hmac, json, os, time, requests

BASE, AK, SK = "https://bug.example.com", "AKxx", "SKxx"

def api(method, uri, body=None):
    raw = b"" if body is None else json.dumps(body).encode()
    ts = str(int(time.time()))
    sign = hmac.new(SK.encode(),
                    "\n".join([AK, ts, method, uri, hashlib.sha256(raw).hexdigest()]).encode(),
                    hashlib.sha256).hexdigest()
    headers = {"X-Access-Key": AK, "X-Timestamp": ts, "X-Sign": sign}
    if raw:
        headers["Content-Type"] = "application/json"
    return requests.request(method, BASE + uri, headers=headers,
                            data=raw if raw else None).json()

log_tail = "...\nTypeError: cannot read properties of undefined\n..."

# CI 构建失败 -> 自动提 Bug
bug = api("POST", "/api/v1/bugs", {
    "project_id": 1,
    "title": f"主分支构建失败 (job={os.environ.get('CI_JOB_ID', 'unknown')})",
    "severity": "CRITICAL", "priority": "P0",
    "description": f"失败日志:\n```\n{log_tail}\n```",
    "assignee_id": 3,
})["data"]
print("已创建", bug["bug_no"])

# 修复验证通过 -> 改状态 + 评论
api("PUT", f"/api/v1/bugs/{bug['id']}", {"status": "RESOLVED"})
api("POST", f"/api/v1/bugs/{bug['id']}/comments", {"content": "构建恢复,请验证"})
```

---

## 8. Docker 部署下的域名与调用地址

默认 `docker-compose.yml` 只暴露 **web 容器**（nginx）一个端口，后端 server 与 postgres 均不对外：

```text
调用方/浏览器
   │  https://你的域名
   ▼
外网反代(可选,宿主机 nginx/traefik 等)
   ▼
web 容器  38661:80  ← 唯一对外端口,域名配置在这一层
   ├── /            → Vue 静态页面
   └── /api/        → 原样转发 server:8080(无路径改写)
                        ▼
                     server 容器  :8080  ← 仅容器内网可见
                        ▼
                     postgres 容器 :5432 ← 仅容器内网可见
```

要点：

- **域名（或 IP:端口）只有一个入口**：网页和 API 共用。API 调用地址就是 `https://你的域名/api/v1/...`，不需要单独给后端配域名、开端口
- **签名不受反代影响**：签名只包含路径和查询串（`/api/v1/...`），不包含域名和协议；只要反代**原样转发路径**即可
- 套 HTTPS 反代时注意两点：
  1. **不要改写 `/api/` 路径**（如把 `/bm/api/` 重写成 `/api/` 会改变 URI 导致签名失败；如必须带前缀，签名时就用带前缀的完整 URI）
  2. 外层反代的 `client_max_body_size` 至少 25m，否则传附件会被外层 nginx 先拦下（413）
- 时间同步：AK/SK 校验时间戳偏差 ±5 分钟，调用方机器与服务器需校时（NTP）
