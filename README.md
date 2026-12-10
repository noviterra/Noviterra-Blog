<div align="center">
  <img src="front/public/favicon.svg" width="72" height="72" alt="Noviterra 标志" />
  <h1>Noviterra</h1>
  <p>
    <img alt="Go 1.25.5+" src="https://img.shields.io/badge/Go-1.25.5%2B-007D9C?style=flat-square&amp;logo=go&amp;logoColor=white" />
    <img alt="go-zero 1.10" src="https://img.shields.io/badge/go--zero-1.10-1D6482?style=flat-square" />
    <img alt="Vue 3" src="https://img.shields.io/badge/Vue-3-147D61?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white" />
    <img alt="Vite 8" src="https://img.shields.io/badge/Vite-8-5845B8?style=flat-square&amp;logo=vite&amp;logoColor=white" />
    <img alt="TypeScript 6" src="https://img.shields.io/badge/TypeScript-6-2863A0?style=flat-square&amp;logo=typescript&amp;logoColor=white" />
    <br />
    <img alt="Tailwind CSS 4" src="https://img.shields.io/badge/Tailwind_CSS-4-087C91?style=flat-square&amp;logo=tailwindcss&amp;logoColor=white" />
    <img alt="MySQL" src="https://img.shields.io/badge/MySQL-Storage-315E7C?style=flat-square&amp;logo=mysql&amp;logoColor=white" />
    <img alt="Redis" src="https://img.shields.io/badge/Redis-Cache-B92A38?style=flat-square&amp;logo=redis&amp;logoColor=white" />
    <img alt="etcd" src="https://img.shields.io/badge/etcd-Service_Discovery-425D89?style=flat-square" />
  </p>
  <p><strong>一个支持多用户创作与互动的个人博客与内容站点。</strong></p>
  <p>前台阅读、创作管理与站点互动，采用 Vue 单页应用和 Go 微服务。</p>
  <p>
    <a href="#快速开始">🚀 快速开始</a> ·
    <a href="#系统架构">🏗️ 系统架构</a> ·
    <a href="#接口概览">🔌 接口概览</a> ·
    <a href="#开发与部署">🛠️ 开发与部署</a> ·
    <a href="#文档索引">📚 文档索引</a>
  </p>
</div>

## 功能一览

| 场景 | 当前能力 |
| --- | --- |
| 📖 阅读与发现 | 首页文章流、Markdown 正文、关键词搜索、时间归档，以及对已加载文章的分类和标签筛选。 |
| ✍️ 内容管理 | 授权用户可在 `/manage` 发布、编辑、删除文章及更换封面；具备相应角色的管理员可发布公告、封禁或解封用户。 |
| 👤 账号与资料 | 支持注册、密码或邮箱验证码登录、找回密码；在 `/account` 管理资料与密码，并查看自己的发布、点赞和收藏列表。 |
| 💬 社区互动 | 文章支持评论、嵌套回复，以及点赞和收藏操作；登录后可提交友情链接申请。 |
| 🌲 站点体验 | 森林主题背景、亮暗主题切换、适配桌面与移动端的阅读布局，以及可选的天气组件。 |

> [!NOTE]
> 项目仍在开发。站点助手需要管理员先配置兼容 OpenAI 协议的模型；订阅、站点评价、关于页统计和已审核友链列表仍没有完整的后端支持。具体边界见[当前限制](#当前限制)。

## 快速开始

### 路线 A：只看演示，不启动后端

需要 **Node.js ≥ 22.12.0** 和 npm，建议使用 Node.js 24。若尚未克隆仓库，在准备存放项目的目录运行：

```bash
git clone https://github.com/noviterra/Noviterra.git
cd Noviterra/front
npm ci
npm run dev:demo
```

打开 [http://127.0.0.1:5173](http://127.0.0.1:5173)。演示模式使用标记过的样例内容，不连接 Go 服务、数据库或天气服务，也不开放真实账号操作。已克隆仓库时，从项目根目录进入 `front/` 即可。

### 路线 B：连接真实后端

**1. 准备本地依赖与配置：**

| 依赖 | 本地要求 |
| --- | --- |
| Go | `1.25.5` 或更高版本，版本声明见根目录 `go.mod`。 |
| Node.js / npm | Node.js `22.12.0` 或更高版本，用 `npm ci` 按锁文件安装依赖。 |
| MySQL | 本地建议 MySQL 8，端口 `3306`。先创建 `noviterra` 数据库并授权服务账号；GORM 只负责表结构迁移。 |
| Redis | 本地建议 Redis 7，端口 `6379`，用于缓存、验证码和互动增量。 |
| etcd | 本地建议 etcd 3.5，端口 `2379`，用于 gRPC 服务注册与发现。 |
| SMTP | 仅在联调邮件功能时需要，例如邮箱验证码和友链通知。 |

Go 服务读取各自的 `etc/*.yaml`，其中的全部配置值通过环境变量注入。启动前从仓库根目录复制 `.env.example` 为 `.env`，替换数据库、JWT、内部服务令牌、SMTP、Agent 加密密钥和 Qdrant API Key；`.env` 已被 Git 忽略。各服务之间的 JWT 验签密钥和内部服务令牌必须保持一致。

> 如果 `git ls-files .env` 仍返回 `.env`，说明该文件在历史中已被跟踪。提交前执行 `git rm --cached .env` 停止跟踪，并确保真实值只保存在本地或部署平台的 Secret 中。

**2. 在仓库根目录启动 Go 服务（Windows）：**

```powershell
Copy-Item .env.example .env
# 编辑 .env 并替换全部占位值
.\start.bat
```

脚本会关闭旧的同名进程，重新编译并启动 Identity、Notice、User、Article、Comment、Site 和 Agent 的 **7 个 REST 服务与 7 个 gRPC 服务**。手动启动时，请在仓库根目录按服务表先启动依赖的 RPC 进程，再启动 REST 进程。以文章服务为例，在两个终端分别执行：

```bash
# 终端 1：文章 gRPC 服务
go run ./server/app/article/articlerpc
# 终端 2：文章 REST 服务
go run ./server/app/article/articleapi
```

**3. 在另一个终端启动前端：**

```powershell
cd front
npm ci
# 仅当本地服务地址或媒体路径需要修改时复制示例配置。
# Copy-Item .env.example .env.local
npm run dev
```

默认也是 [http://127.0.0.1:5173](http://127.0.0.1:5173)。API 模式失败时会显示错误，不会回退到样例数据。若演示模式已占用该端口，给另一个实例指定 `--port 5174`，例如 `npm run dev -- --port 5174`。

## 系统架构

```mermaid
flowchart LR
  Browser["浏览器 · Vue 3 SPA"] --> Edge["Vite 开发代理 / 生产反向代理"]
  Edge -->|"/novblog/服务名"| REST["各业务域 REST API · go-zero"]
  REST -->|gRPC| RPC["业务 RPC · Identity / Notice / User / Article / Comment / Site"]
  REST -. 服务发现 .-> Etcd["etcd"]
  RPC -. 服务注册 .-> Etcd
  REST -->|"部分业务查询"| MySQL[("MySQL · GORM")]
  RPC --> MySQL
  RPC --> Redis[("Redis")]
  RPC -->|"Notice 邮件"| SMTP["SMTP"]
  Edge -->|"/media/"| Media["静态文章封面"]
```

- 🔐 **会话与服务鉴权**：前端携带 Bearer Access Token，请求返回 `401` 时尝试使用 Refresh Token；核心 gRPC 服务使用 `service-token` 元数据认证调用方。
- ⚡ **互动写入与 ID 精度**：评论服务通过 Redis Lua 更新互动数据，后台任务定期将增量写回 MySQL；前端无损解析 Go 的 `int64` 文章和评论 ID，避免 JavaScript 数字精度丢失。
- 🧩 **前端分层**：Vue Router 管理页面导航，Pinia 管理会话、文章列表及主题；数据仓库明确区分真实 API 和演示数据源。

### 服务与端口

| 服务 | REST | gRPC | 职责与契约 |
| --- | ---: | ---: | --- |
| [Identity](server/app/identity/) | `8001` | `9001` | 登录、注册、找回密码、刷新令牌 · [API](doc/api/identity.api) |
| [Notice](server/app/notice/) | `8002` | `9002` | 站点公告、邮箱验证码、友链结果通知 · [API](doc/api/notice.api) |
| [User](server/app/user/) | `8003` | `9003` | 资料、密码、用户管理 · [API](doc/api/user.api) |
| [Article](server/app/article/) | `8004` | `9004` | 文章读写、封面、搜索、归档 · [API](doc/api/article.api) |
| [Comment](server/app/comment/) | `8005` | `9005` | 评论树、点赞、收藏 · [API](doc/api/comment.api) |
| [Site](server/app/site/) | `8006` | `9006` | 友情链接申请 · [API](doc/api/site.api) |
| [Agent](server/app/agent/) | `8007` | `9007` | 站点助手、RAG 知识库和文章增量索引 · [API](doc/api/agent.api) |

## 接口概览

浏览器请求 `/api/<service>/…`，Vite 在开发环境将它改写为服务端的 `/novblog/<service>/…`。下表列出直连后端时使用的代表性路由；完整字段和 gRPC 契约见 [`doc/api/`](doc/api/) 和 [`doc/proto/`](doc/proto/)。

| 场景 | 方法与路径 | 权限 |
| --- | --- | --- |
| 文章列表 | `GET /novblog/article/list?page=1&page_size=10` | 公开 |
| 搜索与归档 | `POST /novblog/article/search`、`GET /novblog/article/archive` | 公开 |
| 读取公告 | `GET /novblog/notice/message/list` | 公开 |
| 登录 | `POST /novblog/identity/login/id` | 公开 |
| 个人资料 | `GET /novblog/user/info` | Bearer Token |
| 发布文章 | `POST /novblog/article/publish` | Bearer Token + 对应角色 |
| 发布评论 | `POST /novblog/comment/comment/comment` | Bearer Token |
| 申请友链 | `POST /novblog/site/friendlink/apply` | Bearer Token |

联调时可直接读取文章列表，确认 Article REST 服务已经连通：

```bash
curl -fsS 'http://127.0.0.1:8004/novblog/article/list?page=1&page_size=10'
```

多数业务接口还需要检查响应体中的业务错误码，不能仅凭 HTTP `200` 判断成功。使用 Windows PowerShell 时可显式调用 `curl.exe`。

## 仓库结构

```text
Noviterra/
├── front/           # Vue 应用、Vite 配置、演示数据与前端测试
│   ├── src/         # 页面、组件、路由、状态与服务适配
│   ├── public/      # 站点标志、背景图和演示素材
│   ├── tests/unit/  # Vitest 单元测试
│   └── e2e/         # Playwright 浏览器场景
├── server/
│   ├── app/         # 各业务域 REST/gRPC 服务及共享数据模型
│   └── pkg/         # 数据库、缓存、令牌、日志、RAG 等共享能力
├── doc/             # HTTP 和 Protobuf 契约、开发和部署文档
├── static/          # 文章封面和站点素材
├── tests/           # Go 手动实验入口
└── start.bat        # Windows 本地构建与启动脚本
```

## 开发与部署

### 本地检查

| 命令 | 执行位置 | 用途 |
| --- | --- | --- |
| `go test ./...` | 仓库根目录 | 检查 Go 包能否编译，并运行已有的 Go 测试。 |
| `npm run check` | `front/` | 依次检查格式、Lint、类型、单元测试，以及 API 和演示模式构建。 |
| `npm run test:e2e` | `front/` | 重新构建演示站点，并运行桌面与移动视口下的 Playwright 测试。 |

首次运行 E2E 前，在 `front/` 执行 `npx playwright install chromium`。E2E 使用内置演示数据，不需要启动后端。

### 构建与反向代理

- **正式前端**：在 `front/` 执行 `npm run build`，发布 `front/dist/`。页面路由未匹配静态文件时回退到 `index.html`，但 `/api/` 和 `/media/` 不做这个回退。
- **独立演示**：执行 `npm run build:demo`，产物在 `front/dist-demo/`，与普通构建隔离。
- **接口与媒体**：生产环境通过 HTTPS 同源代理转发 `/api/<service>/`，静态服务单独提供 `/media/` 对应的文章封面。开发时可通过 `*_PROXY_TARGET` 覆盖后端地址，用 `MEDIA_PROXY_TARGET` 接入已有的静态媒体服务。
- **配置边界**：以 [`front/.env.example`](front/.env.example) 为前端模板；`VITE_*` 会进入浏览器构建产物，不能放密钥或令牌。完整转发规则见[后端对接与部署](doc/front/02-后端对接与部署.md)。

## 当前限制

| 功能 | 当前边界 |
| --- | --- |
| 站点助手 | 已接通会话、文章增量索引、模型配置和超级管理员开关；运行前必须通过 `.env` 配置 Agent 加密密钥，并由 role=2 管理员在页面配置模型。 |
| 友链与社区页面 | 友链支持申请，但没有已审核友链列表接口；订阅尚无 HTTP 路由，站点评价仅作本地预览，关于页统计使用示例数据。 |
| 互动与筛选 | 点赞与收藏可提交动作，但没有查询本人状态或聚合计数的接口；分类和标签只筛选已加载数据，不代表全库结果。 |

## 文档索引

| 文档 | 用途 |
| --- | --- |
| [前端开发指南](doc/front/01-开发指南.md) | 前端目录、页面、主题、数据源与测试。 |
| [后端对接与部署](doc/front/02-后端对接与部署.md) | 接口映射、配置变量、反向代理与已知缺口。 |
| [HTTP API 定义](doc/api/) · [Protobuf 定义](doc/proto/) | 修改接口、生成代码或联调时使用的契约。 |
| [架构设计说明](doc/Develop.md) | 早期架构与规划参考，现有功能以源码和实际路由为准。 |

## 参与贡献

提交前运行受影响模块的检查。修改接口时，请同步检查 REST 路由、`.api` / `.proto` 契约和前端适配，分别验证演示模式与 API 模式。提交问题时，附上复现步骤、使用的模式、相关服务和脱敏日志。

## 许可证

原 README 标注为 MIT，仓库目前没有单独的 `LICENSE` 文件。再分发前请先确认适用的授权条款。
