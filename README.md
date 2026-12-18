# BugManager - 轻量级 Bug 管理系统 | Lightweight Bug Tracker

**[中文](#中文文档) | [English](#english-documentation)**

---

<a id="中文文档"></a>

# 中文文档

> 简单、快速、好看、部署方便。
> 专注核心流程:**测试提交 Bug → 指派开发 → 开发处理 → 测试验证 → 关闭 Bug**

这是一个 Bug Tracker,不是项目管理平台。没有需求管理、Sprint、甘特图、工时、Wiki 等复杂功能。

## 功能特性

- **用户系统**:管理员/普通用户两种角色,bcrypt 密码存储,JWT 认证
- **项目管理**:多项目、项目 KEY(如 OPS)、项目成员、归档
- **Bug 管理**:自动编号(OPS-1)、状态流转(待处理/处理中/已解决/已关闭/重新打开)、严重程度、优先级、Bug 类型、影响版本
- **Markdown**:描述与评论支持 Markdown,内置推荐模板
- **截图与附件**:Ctrl+V 直接粘贴截图自动上传,支持图片/日志/压缩包,本地存储
- **搜索过滤**:按项目/状态/负责人/严重程度/优先级/类型过滤,关键词搜索编号/标题/描述
- **快捷视图**:所有 Bug / 指派给我的 / 我创建的 / 按状态
- **评论协作**:Markdown 评论、@用户高亮
- **操作历史**:创建/修改字段/状态流转/评论/附件 全部留痕
- **站内通知**:指派、评论、状态变更通知,铃铛提醒 + 全部已读
- **Dashboard**:待处理/处理中/已解决/今日新增 + 最近更新 + 我的 Bug
- **开放 API**:AK/SK 签名认证(HMAC-SHA256 + 时间戳防重放),可编程提交/修改 Bug、添加评论

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go 1.26 · Gin · GORM · PostgreSQL · JWT |
| 前端 | Vue 3 · TypeScript · Vite · Element Plus · Pinia · Axios · marked + DOMPurify |
| 部署 | Docker Compose · Nginx |

## 目录结构

```text
BugManager/
├── backend/                  # Go 后端
│   ├── cmd/server/           # 程序入口
│   ├── internal/
│   │   ├── api/              # HTTP handler 与路由
│   │   ├── auth/             # JWT 与 bcrypt
│   │   ├── config/           # 环境变量配置
│   │   ├── database/         # 数据库连接与迁移
│   │   ├── errs/             # 统一业务错误
│   │   ├── middleware/       # JWT 认证/CORS/管理员校验
│   │   ├── model/            # GORM 模型
│   │   ├── repository/       # 数据访问层
│   │   └── service/          # 业务逻辑层(含单元测试)
│   ├── migrations/           # 迁移说明
│   └── Dockerfile
├── frontend/                 # Vue 3 前端
│   ├── src/
│   │   ├── api/              # Axios 统一封装
│   │   ├── components/       # Markdown 渲染/编辑器
│   │   ├── constants/        # 状态/严重程度/优先级枚举
│   │   ├── layouts/          # 主布局(侧边栏+顶栏)
│   │   ├── router/           # 路由与守卫
│   │   ├── stores/           # Pinia 状态
│   │   └── views/            # 页面
│   ├── nginx.conf
│   └── Dockerfile
├── docker-compose.yml
├── .env.example
└── README.md
```

## Docker 部署(推荐)

### 1. 准备配置

```bash
cp .env.example .env
# 编辑 .env,务必修改 DB_PASSWORD 和 JWT_SECRET
```

### 2. 启动

```bash
docker compose up -d
```

启动完成后访问:`http://服务器IP:38661`

> 首次构建需要下载依赖,可能耗时几分钟。

### 3. 默认管理员

| 用户名 | 密码 |
|---|---|
| admin | admin123 |

> **首次登录后请立即在「个人设置」中修改默认密码。**

管理员初始化逻辑:仅当数据库中不存在任何管理员时,才会根据 `ADMIN_USERNAME` / `ADMIN_PASSWORD` 环境变量创建。

## 本地开发

### 后端(需要 PostgreSQL,或用 SQLite 快速启动)

```bash
cd backend
go mod download

# 方式一:连接 PostgreSQL
export JWT_SECRET=devsecret
export DB_HOST=127.0.0.1 DB_PORT=5432 DB_NAME=bugtracker DB_USER=bugtracker DB_PASSWORD=yourpass

# 方式二:SQLite 免安装快速开发
export JWT_SECRET=devsecret DB_DRIVER=sqlite DB_NAME=./dev.db APP_ENV=dev

go run ./cmd/server
# 服务运行在 http://127.0.0.1:8080
```

### 前端

```bash
cd frontend
npm install
npm run dev
# 开发服务器 http://127.0.0.1:5173,/api 自动代理到 8080
```

### 运行测试

```bash
cd backend && go test ./...
cd backend && go vet ./... && gofmt -l .
```

## Make 构建(推荐)

项目根目录提供 `Makefile`,封装了镜像构建、推送、离线导出、Compose、测试等常用命令:

```bash
make help          # 查看全部命令
```

### 常用场景

```bash
# 1. 本机架构构建(开发机为 Apple Silicon 时产出 arm64 镜像)
make build
make build TAG=v1.0.0                      # 指定版本号

# 2. 构建 linux/amd64 镜像(部署到 x86 服务器,M1/M2 交叉构建)
make build-amd64
make build-amd64 TAG=v1.0.0

# 3. 推送到私有镜像仓库
make push-amd64 REGISTRY=registry.example.com/team TAG=v1.0.0

# 4. 离线部署:导出 tar 包,scp 到服务器后 docker load
make save-amd64 TAG=v1.0.0
# 产出 bugmanager-server-v1.0.0-amd64.tar / bugmanager-web-v1.0.0-amd64.tar
# 服务器执行:
#   docker load -i bugmanager-server-v1.0.0-amd64.tar
#   docker load -i bugmanager-web-v1.0.0-amd64.tar

# 5. Compose 生命周期
make compose-up        # 启动
make compose-down      # 停止
make compose-rebuild   # 改代码后重建并重启
make compose-logs      # 看日志

# 6. 测试
make test              # 后端 vet+test 和 前端构建
make fmt               # gofmt
```

### 可配置变量

| 变量 | 默认值 | 说明 |
|---|---|---|
| `TAG` | `latest` | 镜像标签 |
| `REGISTRY` | 空 | 镜像仓库地址(push 时必填) |
| `PLATFORM` | `linux/amd64` | 交叉构建平台(可改 `linux/arm64`) |
| `IMAGE_PREFIX` | `bugmanager` | 镜像名前缀 |

> 交叉构建使用 `docker buildx`,首次使用需确保 buildx 可用(`docker buildx ls`)。
> 镜像名格式:`<REGISTRY>/<IMAGE_PREFIX>-server:<TAG>` 与 `<REGISTRY>/<IMAGE_PREFIX>-web:<TAG>`。

### 使用预构建镜像启动

`save-amd64` 导出的镜像加载后,可修改 `docker-compose.yml`:

```yaml
  server:
    image: bugmanager-server:v1.0.0   # 替换 build: ./backend
  web:
    image: bugmanager-web:v1.0.0      # 替换 build: ./frontend
```

然后 `docker compose up -d`。

## 环境变量说明

| 变量 | 默认值 | 说明 |
|---|---|---|
| WEB_PORT | 38661 | Web 对外端口(compose 中) |
| APP_PORT | 8080 | 后端服务端口 |
| DB_DRIVER | postgres | postgres / sqlite(本地开发) |
| DB_HOST | postgres | 数据库地址 |
| DB_PORT | 5432 | 数据库端口 |
| DB_NAME | bugtracker | 数据库名 |
| DB_USER | bugtracker | 数据库用户 |
| DB_PASSWORD | change_me | 数据库密码 |
| JWT_SECRET | (必填) | JWT 签名密钥,随机长字符串 |
| UPLOAD_PATH | /data/uploads | 附件存储目录 |
| MAX_UPLOAD_SIZE | 20971520 | 单文件上传上限(字节) |
| ADMIN_USERNAME | admin | 初始管理员用户名 |
| ADMIN_PASSWORD | admin123 | 初始管理员密码 |
| TOKEN_EXPIRY_HOURS | 72 | Token 有效期(小时) |

## 数据库初始化与升级

系统使用 GORM AutoMigrate:

- **初始化**:首次启动自动创建全部表和索引,无需手动建表
- **升级**:拉取新版本镜像后 `docker compose up -d` 重启,自动补齐新增字段/索引

## 备份与恢复

所有持久化数据统一在 `./data/` 目录:

```text
data/
├── postgres/    # 数据库数据
└── uploads/     # 附件文件
```

### 备份

```bash
# 方式一:停机备份(最简单)
docker compose down
tar czf bugmanager-backup-$(date +%Y%m%d).tar.gz data/ .env
docker compose up -d

# 方式二:在线备份数据库
docker exec bugmanager-postgres pg_dump -U bugtracker bugtracker > backup.sql
tar czf uploads-backup.tar.gz data/uploads/
```

### 恢复

```bash
docker compose down
rm -rf data/
tar xzf bugmanager-backup-YYYYMMDD.tar.gz
docker compose up -d

# 或恢复 SQL 备份
cat backup.sql | docker exec -i bugmanager-postgres psql -U bugtracker bugtracker
```

## 使用流程(验收路径)

1. 管理员登录 → 创建项目(如 OPS)→ 创建用户 → 将用户加入项目
2. 用户 A 登录 → 新建 Bug(标题+严重程度,粘贴截图,选择负责人)→ 提交
3. 用户 B 在「指派给我的」看到 Bug → 状态改为「处理中」→ 添加评论 → 改为「已解决」
4. 用户 A 收到站内通知 → 打开 Bug 查看操作历史 → 验证后「已关闭」
5. 列表可按状态/负责人/严重程度过滤,搜索 `OPS-1` 直接定位

## 开放 API(AK/SK)

> 📖 **完整使用文档（签名算法、调用示例、错误排查、部署说明）见 [docs/API.md](docs/API.md)**

登录后进入 **「个人设置 → API 密钥」** 创建 AK/SK,即可通过带签名的 HTTP 请求操作 Bug(增删改查、修改状态、添加评论、上传附件等)。密钥调用以其属主用户身份执行,数据权限与网页登录完全一致;禁用账户或禁用密钥立即失效。

### 请求头

| 请求头 | 说明 |
|---|---|
| `X-Access-Key` | Access Key |
| `X-Timestamp` | Unix 秒级时间戳,与服务端偏差不超过 5 分钟(防重放) |
| `X-Sign` | 签名,HMAC-SHA256 的小写十六进制 |

### 签名算法

```text
canonical = AK + "\n" + timestamp + "\n" + METHOD(大写) + "\n" + 请求URI(含查询串) + "\n" + sha256hex(原始请求体)
X-Sign    = hex(HMAC-SHA256(SK, canonical))
```

- GET/DELETE 等无 body 请求,对空字符串取 sha256
- URI 与实际请求完全一致,包含查询串,如 `/api/v1/bugs?page=1&status=OPEN`

### Python 调用示例

```python
import hashlib, hmac, json, time, requests

AK, SK, BASE = "你的AK", "你的SK", "http://localhost:8080"

def signed(method, uri, body=None):
    ts = str(int(time.time()))
    raw = b"" if body is None else json.dumps(body).encode()
    canonical = "\n".join([AK, ts, method, uri, hashlib.sha256(raw).hexdigest()])
    sign = hmac.new(SK.encode(), canonical.encode(), hashlib.sha256).hexdigest()
    headers = {"X-Access-Key": AK, "X-Timestamp": ts, "X-Sign": sign}
    r = requests.request(method, BASE + uri, headers=headers, json=body)
    return r.json()

signed("GET",  "/api/v1/bugs?page=1")                                  # Bug 列表
signed("POST", "/api/v1/bugs", {                                       # 提交 Bug
    "project_id": 1, "title": "接口提交的 Bug", "severity": "MAJOR"})
signed("PUT",  "/api/v1/bugs/1", {"status": "RESOLVED"})               # 修改状态
signed("POST", "/api/v1/bugs/1/comments", {"content": "已修复"})        # 添加评论
```

### 密钥管理接口

```text
GET    /api/v1/apikeys              # 我的密钥列表(不含 SK)
POST   /api/v1/apikeys              # 创建密钥 {name},SK 仅返回这一次
PUT    /api/v1/apikeys/:id/status   # 启用/禁用 {status: active|disabled}
DELETE /api/v1/apikeys/:id          # 删除密钥
```

- 每个用户最多 10 个密钥;SK 仅在创建成功时展示一次,请立即保存
- 管理接口走网页登录的 JWT 认证;业务接口 JWT 与 AK/SK 双轨兼容,互不影响

## 安全说明

- 密码 bcrypt 存储,数据库错误不透出给前端
- JWT 密钥来自环境变量,禁止硬编码
- 上传文件:大小限制、文件名清洗、按日期目录隔离、下载路径穿越防护
- API 全部经过认证中间件,管理接口有 AdminOnly 校验
- 普通用户只能访问自己所在项目的 Bug
- API 密钥:HMAC-SHA256 签名 + 5 分钟时间戳防重放,SK 仅创建时一次性展示

## License

MIT

---

<a id="english-documentation"></a>

# English Documentation

> Simple, fast, beautiful, and easy to deploy.
> Focused on the core workflow: **Tester files a bug → Assign to developer → Developer fixes → Tester verifies → Close**

This is a Bug Tracker, not a project management platform. No requirement management, Sprints, Gantt charts, timesheets, or Wikis.

## Features

- **User system**: Admin / User roles, bcrypt password hashing, JWT authentication
- **Project management**: Multiple projects, project keys (e.g. OPS), project members, archiving
- **Bug management**: Auto numbering (OPS-1), status workflow (Open / In Progress / Resolved / Closed / Reopened), severity, priority, bug type, affected version
- **Markdown**: Markdown support for descriptions and comments, with a built-in recommended template
- **Screenshots & attachments**: Paste screenshots directly with Ctrl+V (auto-upload), supports images / logs / archives, local storage
- **Search & filters**: Filter by project / status / assignee / severity / priority / type; keyword search across bug number / title / description
- **Quick views**: All bugs / Assigned to me / Created by me / By status
- **Comments**: Markdown comments with @user highlighting
- **Activity history**: Creation, field changes, status transitions, comments, attachments — all tracked
- **Notifications**: In-app notifications for assignments, comments, and status changes, with bell badge + mark all as read
- **Dashboard**: Open / In Progress / Resolved / Today's new + Recently updated + My bugs
- **Open API**: AK/SK signature auth (HMAC-SHA256 + anti-replay timestamp) to create/update bugs and post comments programmatically

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.26 · Gin · GORM · PostgreSQL · JWT |
| Frontend | Vue 3 · TypeScript · Vite · Element Plus · Pinia · Axios · marked + DOMPurify |
| Deployment | Docker Compose · Nginx |

## Project Structure

```text
BugManager/
├── backend/                  # Go backend
│   ├── cmd/server/           # Entry point
│   ├── internal/
│   │   ├── api/              # HTTP handlers & routes
│   │   ├── auth/             # JWT & bcrypt
│   │   ├── config/           # Environment configuration
│   │   ├── database/         # DB connection & migration
│   │   ├── errs/             # Unified business errors
│   │   ├── middleware/       # JWT auth / CORS / admin guard
│   │   ├── model/            # GORM models
│   │   ├── repository/       # Data access layer
│   │   └── service/          # Business logic (with unit tests)
│   ├── migrations/           # Migration notes
│   └── Dockerfile
├── frontend/                 # Vue 3 frontend
│   ├── src/
│   │   ├── api/              # Unified Axios wrapper
│   │   ├── components/       # Markdown renderer/editor
│   │   ├── constants/        # Status/severity/priority enums
│   │   ├── layouts/          # Main layout (sidebar + topbar)
│   │   ├── router/           # Routes & guards
│   │   ├── stores/           # Pinia stores
│   │   └── views/            # Pages
│   ├── nginx.conf
│   └── Dockerfile
├── docker-compose.yml
├── .env.example
└── README.md
```

## Docker Deployment (Recommended)

### 1. Prepare Configuration

```bash
cp .env.example .env
# Edit .env — make sure to change DB_PASSWORD and JWT_SECRET
```

### 2. Start

```bash
docker compose up -d
```

Once started, visit: `http://<server-ip>:38661`

> The first build downloads dependencies and may take a few minutes.

### 3. Default Admin

| Username | Password |
|---|---|
| admin | admin123 |

> **Change the default password in "Settings" immediately after first login.**

Admin initialization: an admin account is created from the `ADMIN_USERNAME` / `ADMIN_PASSWORD` environment variables only if no admin exists in the database.

## Local Development

### Backend (requires PostgreSQL, or use SQLite for quick start)

```bash
cd backend
go mod download

# Option 1: Connect to PostgreSQL
export JWT_SECRET=devsecret
export DB_HOST=127.0.0.1 DB_PORT=5432 DB_NAME=bugtracker DB_USER=bugtracker DB_PASSWORD=yourpass

# Option 2: SQLite for quick development without installation
export JWT_SECRET=devsecret DB_DRIVER=sqlite DB_NAME=./dev.db APP_ENV=dev

go run ./cmd/server
# Server runs at http://127.0.0.1:8080
```

### Frontend

```bash
cd frontend
npm install
npm run dev
# Dev server at http://127.0.0.1:5173, /api is proxied to port 8080
```

### Run Tests

```bash
cd backend && go test ./...
cd backend && go vet ./... && gofmt -l .
```

## Make Builds (Recommended)

A `Makefile` at the project root wraps common commands for image building, pushing, offline export, Compose, and testing:

```bash
make help          # List all commands
```

### Common Scenarios

```bash
# 1. Build for the current architecture (arm64 images on Apple Silicon dev machines)
make build
make build TAG=v1.0.0                      # Specify a version tag

# 2. Build linux/amd64 images (for x86 servers, cross-build from M1/M2)
make build-amd64
make build-amd64 TAG=v1.0.0

# 3. Push to a private registry
make push-amd64 REGISTRY=registry.example.com/team TAG=v1.0.0

# 4. Offline deployment: export tar archives, scp to server, then docker load
make save-amd64 TAG=v1.0.0
# Produces bugmanager-server-v1.0.0-amd64.tar / bugmanager-web-v1.0.0-amd64.tar
# On the server:
#   docker load -i bugmanager-server-v1.0.0-amd64.tar
#   docker load -i bugmanager-web-v1.0.0-amd64.tar

# 5. Compose lifecycle
make compose-up        # Start
make compose-down      # Stop
make compose-rebuild   # Rebuild and restart after code changes
make compose-logs      # View logs

# 6. Tests
make test              # Backend vet+test and frontend build
make fmt               # gofmt
```

### Configurable Variables

| Variable | Default | Description |
|---|---|---|
| `TAG` | `latest` | Image tag |
| `REGISTRY` | empty | Registry address (required for push) |
| `PLATFORM` | `linux/amd64` | Cross-build platform (can be `linux/arm64`) |
| `IMAGE_PREFIX` | `bugmanager` | Image name prefix |

> Cross-builds use `docker buildx`; make sure buildx is available (`docker buildx ls`).
> Image names: `<REGISTRY>/<IMAGE_PREFIX>-server:<TAG>` and `<REGISTRY>/<IMAGE_PREFIX>-web:<TAG>`.

### Start with Pre-built Images

After loading images exported by `save-amd64`, edit `docker-compose.yml`:

```yaml
  server:
    image: bugmanager-server:v1.0.0   # replaces build: ./backend
  web:
    image: bugmanager-web:v1.0.0      # replaces build: ./frontend
```

Then run `docker compose up -d`.

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| WEB_PORT | 38661 | External web port (in compose) |
| APP_PORT | 8080 | Backend service port |
| DB_DRIVER | postgres | postgres / sqlite (local dev) |
| DB_HOST | postgres | Database host |
| DB_PORT | 5432 | Database port |
| DB_NAME | bugtracker | Database name |
| DB_USER | bugtracker | Database user |
| DB_PASSWORD | change_me | Database password |
| JWT_SECRET | (required) | JWT signing secret, a long random string |
| UPLOAD_PATH | /data/uploads | Attachment storage directory |
| MAX_UPLOAD_SIZE | 20971520 | Max upload size per file (bytes) |
| ADMIN_USERNAME | admin | Initial admin username |
| ADMIN_PASSWORD | admin123 | Initial admin password |
| TOKEN_EXPIRY_HOURS | 72 | Token validity (hours) |

## Database Initialization & Upgrades

The system uses GORM AutoMigrate:

- **Initialization**: All tables and indexes are created automatically on first startup — no manual setup needed
- **Upgrades**: Pull the new image and restart with `docker compose up -d`; new fields/indexes are applied automatically

## Backup & Restore

All persistent data lives in the `./data/` directory:

```text
data/
├── postgres/    # Database data
└── uploads/     # Attachment files
```

### Backup

```bash
# Option 1: Offline backup (simplest)
docker compose down
tar czf bugmanager-backup-$(date +%Y%m%d).tar.gz data/ .env
docker compose up -d

# Option 2: Online database backup
docker exec bugmanager-postgres pg_dump -U bugtracker bugtracker > backup.sql
tar czf uploads-backup.tar.gz data/uploads/
```

### Restore

```bash
docker compose down
rm -rf data/
tar xzf bugmanager-backup-YYYYMMDD.tar.gz
docker compose up -d

# Or restore from SQL backup
cat backup.sql | docker exec -i bugmanager-postgres psql -U bugtracker bugtracker
```

## Usage Workflow (Acceptance Path)

1. Admin logs in → creates a project (e.g. OPS) → creates users → adds users to the project
2. User A logs in → creates a bug (title + severity, paste screenshot, choose assignee) → submits
3. User B sees it under "Assigned to me" → sets status to "In Progress" → adds a comment → sets to "Resolved"
4. User A receives an in-app notification → opens the bug and reviews the history → verifies and closes it
5. The list can be filtered by status / assignee / severity; searching `OPS-1` finds the bug directly

## Open API (AK/SK)

> 📖 **Full usage guide (signature algorithm, examples, troubleshooting, deployment) in [docs/API.md](docs/API.md)**

After logging in, create an AK/SK pair under **"Settings → API Keys"**, then call the Bug APIs (CRUD, status changes, comments, attachments, etc.) with signed HTTP requests. A key acts as its owner, so data permissions are identical to the web session; disabling the account or the key takes effect immediately.

### Request Headers

| Header | Description |
|---|---|
| `X-Access-Key` | Access Key |
| `X-Timestamp` | Unix seconds; must be within 5 minutes of server time (anti-replay) |
| `X-Sign` | Signature: lowercase hex of HMAC-SHA256 |

### Signature Algorithm

```text
canonical = AK + "\n" + timestamp + "\n" + METHOD(uppercase) + "\n" + requestURI(including query) + "\n" + sha256hex(raw body)
X-Sign    = hex(HMAC-SHA256(SK, canonical))
```

- For body-less requests (GET/DELETE), hash the empty string with sha256
- The URI must match the actual request exactly, including the query string, e.g. `/api/v1/bugs?page=1&status=OPEN`

### Python Example

```python
import hashlib, hmac, json, time, requests

AK, SK, BASE = "your-ak", "your-sk", "http://localhost:8080"

def signed(method, uri, body=None):
    ts = str(int(time.time()))
    raw = b"" if body is None else json.dumps(body).encode()
    canonical = "\n".join([AK, ts, method, uri, hashlib.sha256(raw).hexdigest()])
    sign = hmac.new(SK.encode(), canonical.encode(), hashlib.sha256).hexdigest()
    headers = {"X-Access-Key": AK, "X-Timestamp": ts, "X-Sign": sign}
    r = requests.request(method, BASE + uri, headers=headers, json=body)
    return r.json()

signed("GET",  "/api/v1/bugs?page=1")                                  # List bugs
signed("POST", "/api/v1/bugs", {                                       # Create a bug
    "project_id": 1, "title": "Bug via API", "severity": "MAJOR"})
signed("PUT",  "/api/v1/bugs/1", {"status": "RESOLVED"})               # Change status
signed("POST", "/api/v1/bugs/1/comments", {"content": "Fixed"})        # Add a comment
```

### Key Management Endpoints

```text
GET    /api/v1/apikeys              # List my keys (SK never returned)
POST   /api/v1/apikeys              # Create key {name}; SK is shown only once
PUT    /api/v1/apikeys/:id/status   # Enable/disable {status: active|disabled}
DELETE /api/v1/apikeys/:id          # Delete key
```

- Up to 10 keys per user; the SK is displayed once at creation — save it immediately
- Key management uses the web JWT session; business endpoints accept both JWT and AK/SK independently

## Security Notes

- Passwords stored with bcrypt; database errors are never exposed to the frontend
- JWT secret comes from environment variables — never hardcoded
- File uploads: size limits, filename sanitization, date-based directory isolation, path traversal protection on download
- All APIs go through the auth middleware; admin endpoints have AdminOnly guards
- Regular users can only access bugs in projects they belong to
- API keys: HMAC-SHA256 signature + 5-minute anti-replay window; the SK is shown only once at creation

## License

MIT