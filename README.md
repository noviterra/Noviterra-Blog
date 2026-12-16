<div align="center">
  <img src="front/public/favicon.svg" width="72" height="72" alt="Noviterra 标志" />
  <h1>Noviterra</h1>
  <p>
    <img alt="Go 1.25.5+" src="https://img.shields.io/badge/Go-1.25.5%2B-007D9C?style=flat-square&amp;logo=go&amp;logoColor=white" />
    <img alt="go-zero 1.10" src="https://img.shields.io/badge/go--zero-1.10-1D6482?style=flat-square" />
    <img alt="Vue 3" src="https://img.shields.io/badge/Vue-3-147D61?style=flat-square&amp;logo=vuedotjs&amp;logoColor=white" />
    <img alt="Vite 8" src="https://img.shields.io/badge/Vite-8-5845B8?style=flat-square&amp;logo=vite&amp;logoColor=white" />
    <img alt="TypeScript 6" src="https://img.shields.io/badge/TypeScript-6-2863A0?style=flat-square&amp;logo=typescript&amp;logoColor=white" />
    <img alt="Tailwind CSS 4" src="https://img.shields.io/badge/Tailwind_CSS-4-087C91?style=flat-square&amp;logo=tailwindcss&amp;logoColor=white" />
    <br />
    <img alt="MySQL" src="https://img.shields.io/badge/MySQL-Storage-315E7C?style=flat-square&amp;logo=mysql&amp;logoColor=white" />
    <img alt="Redis" src="https://img.shields.io/badge/Redis-Cache-B92A38?style=flat-square&amp;logo=redis&amp;logoColor=white" />
    <img alt="etcd" src="https://img.shields.io/badge/etcd-Service_Discovery-425D89?style=flat-square" />
    <img alt="Qdrant" src="https://img.shields.io/badge/Qdrant-Vector_Search-DC244C?style=flat-square" />
  </p>
  <p><strong>一个支持文章创作、互动、站点运营与 AI 知识助手的个人博客系统。</strong></p>
  <p>Vue 3 单页应用 + go-zero REST/gRPC 微服务 + MySQL / Redis / etcd / Qdrant。</p>
  <p>
    <a href="#快速开始">🚀 快速开始</a> ·
    <a href="#功能一览">✨ 功能一览</a> ·
    <a href="#系统架构">🏗️ 系统架构</a> ·
    <a href="#接口概览">🔌 接口概览</a> ·
    <a href="#文档索引">📚 文档索引</a>
  </p>
</div>

## 功能一览

| 场景 | 当前能力 |
| --- | --- |
| 📖 阅读与发现 | 首页文章流、服务端搜索、标签筛选、排序、固定每页 15 篇的紧凑分页、归档时间线。 |
| ✍️ 内容创作 | `/dashboard` 统一后台发布、编辑、软删除文章；单画布 Markdown 编辑器、代码/文本块、封面上传。 |
| 📚 阅读体验 | 文章详情、Markdown/HTML 兼容渲染、代码语言标签、多级标题目录、平滑锚点跳转。 |
| 💬 互动社区 | 文章点赞、收藏、计数与当前用户状态；文章评论与站点评论共用同一棵评论树。 |
| 🌐 站点互动 | 友链申请与 Logo 上传、友链审核/软取消、邮件订阅/退订、站点留言。 |
| 👤 账号安全 | 注册、密码/邮箱验证码登录、资料与头像、密码修改、Refresh Token 轮换、单端/全部退出。 |
| 🛡️ 管理后台 | 文章、用户、友链、评论、公告、AI 助手配置统一放置于 `/dashboard`，列表支持分页与集中管理。 |
| 🌲 站点视觉 | 全站固定背景、冷白主题、毛玻璃卡片、文章目录、移动端适配、深浅色切换。 |
| 🤖 站点助手 | RAG 知识库、文章增量索引、来源引用、超级管理员配置；后端提供非流式与 SSE 接口，当前页面使用非流式对话。 |

> [!NOTE]
> 核心业务已经完成。Agent 是否可回答取决于超级管理员配置的外部模型服务；旧版编辑器保存的单行代码内容需要重新编辑保存一次。

## 快速开始

### 路线 A：Docker Compose 部署（推荐）

要求 Docker Desktop 已启动，并使用 Linux containers。

```powershell
cd D:\GoProject\IT\Noviterra
Copy-Item .env.example .env
# 编辑 .env，替换数据库、JWT、内部服务令牌、SMTP 和 Agent 密钥
docker compose --progress plain --env-file .env -f docker\compose.yaml build
docker compose --env-file .env -f docker\compose.yaml up -d
```

访问入口：

| 服务 | 地址 |
| --- | --- |
| 前端 | `http://127.0.0.1:8080` |
| Docker MySQL | `127.0.0.1:13306` |
| Qdrant 管理面板 | `http://127.0.0.1:6333/dashboard` |

查看状态：

```powershell
docker compose --env-file .env -f docker/compose.yaml ps
```

Compose 与原生命令两种部署、重启、局部重建和全量重建方式见 [Docker 部署](docker/README.md)。

### 路线 B：只看前端演示

需要 Node.js `>= 22.12.0`，建议 Node.js 24。

```bash
cd front
npm ci
npm run dev:demo
```

打开 `http://127.0.0.1:5173`。演示模式不会连接真实后端，也不会执行账号、评论或发布操作。

### 路线 C：本地开发

依赖：

| 依赖 | 建议版本 |
| --- | --- |
| Go | `1.25.5+` |
| Node.js / npm | `22.12.0+` |
| MySQL | 8.x |
| Redis | 7.x |
| etcd | 3.5.x |
| Qdrant | 最新稳定版，Agent 知识库检索需要 |

从 `.env.example` 创建 `.env`，准备上述基础设施并分别启动 RPC/API 服务。前端开发服务器会把 `/api/<service>` 代理到本机 `8001`～`8008` 端口，把 `/static`、`/media` 代理到 Nginx 静态入口：

```bash
cd front
npm ci
npm run dev
```

## 系统架构

```mermaid
flowchart LR
  Browser["Vue 3 SPA"] --> Edge["Nginx / Vite 代理"]
  Edge --> REST["8 个 REST API（go-zero）"]
  REST -->|gRPC| RPC["8 个业务 RPC"]
  REST -. 服务发现 .-> Etcd["etcd"]
  RPC -. 注册与发现 .-> Etcd
  REST --> MySQL[("MySQL 8")]
  RPC --> MySQL
  RPC --> Redis[("Redis 7")]
  RPC --> Qdrant[("Qdrant")]
  RPC --> SMTP["SMTP"]
  Edge --> Static["static：封面 / 正文图片 / 头像 / 友链 Logo / 背景"]
```

- **前端边界**：Vue 只负责展示、编辑体验、DTO 映射和基础交互；权限、审核、计数、评论归属与持久化由 Go 服务决定。
- **鉴权**：Bearer Access Token + Refresh Token；服务间使用 `service-token`；管理操作由 RPC 再次校验角色。
- **ID 精度**：Go `int64` 雪花 ID 在 JSON 边界保持字符串，前端使用无损 JSON 解析。
- **评论模型**：文章评论与站点评论共用 `article_comments`，以 `address` 区分位置；评论支持任意深度回复树和软删除。
- **内容模型**：文章正文保存 Markdown 字符串，前端统一完成编辑器序列化、安全渲染、标题锚点和目录提取。

### 服务与端口

| 服务 | REST | gRPC | 职责 |
| --- | ---: | ---: | --- |
| Identity | `8001` | `9001` | 注册、登录、令牌刷新/撤销、找回密码 |
| Notice | `8002` | `9002` | 公告、验证码与通知邮件 |
| User | `8003` | `9003` | 用户资料、头像、角色、封禁/解封 |
| Article | `8004` | `9004` | 文章、封面、搜索、归档、发布/编辑/删除 |
| Comment | `8005` | `9005` | 点赞、收藏、评论树、评论管理 |
| Site | `8006` | `9006` | 友链、订阅、站点留言、后台入口 |
| Agent | `8007` | `9007` | RAG、模型配置、同步索引、流式对话 |
| File | `8008` | `9008` | 头像、封面、正文图片和友链 Logo 上传 |

## 接口概览

浏览器通过 `/api/<service>/…` 访问。Vite 开发代理或 Nginx 会将其转发为 `/novblog/<service>/…`。

| 场景 | 方法与路径 | 权限 |
| --- | --- | --- |
| 文章列表 | `GET /novblog/article/list` | 公开 |
| 文章搜索 | `POST /novblog/article/search` | 公开 |
| 文章详情 | `GET /novblog/article/:article` | 公开；作者可带 JWT 查看草稿 |
| 文章发布 | `POST /novblog/article/publish` | JWT + 管理员角色 |
| 互动状态 | `GET /novblog/comment/article/:id/interaction` | Optional JWT |
| 点赞/收藏 | `POST /novblog/comment/article/like`、`/collect` | JWT |
| 顶层评论 | `POST /novblog/comment/comment/top` | 公开 |
| 展开评论树 | `POST /novblog/comment/comment/tree` | 公开 |
| 发表评论 | `POST /novblog/comment/comment/comment` | JWT |
| 评论后台 | `GET /novblog/comment/admin/comments`、`DELETE /:id` | 管理员 |
| 公开友链 | `GET /novblog/site/friendlink/list` | 公开 |
| 申请友链 | 先 `POST /novblog/file/upload/image` 上传 Logo，再 `POST /novblog/site/friendlink/apply` | JWT + JSON |
| 友链后台 | `GET /novblog/site/friendlink/admin/list`、`PATCH/DELETE /:id` | 管理员 |
| 订阅 | `POST /novblog/site/subscribe`、`/unsubscribe` | JWT |
| 站点留言 | `POST /novblog/comment/comment/top`、`/tree`、`/comment` | 与文章评论共用统一评论树接口 |
| 后台入口 | `POST /novblog/site/dashboard/home` | JWT + 管理员角色 |
| 退出当前端 | `POST /novblog/identity/logout` | Refresh Token |
| 退出全部端 | `POST /novblog/identity/logout/all` | JWT |
| Agent 对话 | `POST /novblog/agent/chat`、`/chat/stream` | JWT |
| Agent 配置 | `POST /novblog/agent/deploy`、`/enabled` | 超级管理员 |

完整契约：

- HTTP：[doc/api](doc/api/)
- Protobuf：[doc/proto](doc/proto/)
- 联调补充：[doc/project/BackendInterfaces.md](doc/project/后端接口联调说明.md)

## 仓库结构

```text
Noviterra/
├── front/                 # Vue 3 SPA、组件、状态、API 适配与测试
│   ├── src/components/    # 布局、文章、评论、编辑器、目录、小组件
│   ├── src/views/         # 首页、文章、作者、账号、后台、探索页
│   ├── src/services/      # fetch、Token、DTO 校验与接口映射
│   ├── src/stores/        # 登录态、站主、文章、主题、阅读目录、Toast
│   ├── src/utils/         # Markdown、内容渲染、评论树、分页、URL 安全
│   ├── tests/unit/        # Vitest 单元测试
│   └── e2e/               # 浏览器回归场景
├── server/
│   ├── app/               # Identity/Notice/User/Article/Comment/Site/File/Agent
│   └── pkg/               # 存储、缓存、安全、日志、Agent、共享工具
├── doc/
│   ├── api/               # goctl HTTP 契约
│   ├── proto/             # gRPC 契约
│   └── project/           # 项目说明、开发指南、后端对接、验收与历史设计
├── docker/                # Compose、Dockerfile、Nginx 与部署文档
├── static/                # 封面、正文图片、头像、友链 Logo、站点背景
```

## 开发与验证

### Go

```bash
go test -count=1 ./...
```

### 前端

```bash
cd front
npm run typecheck
npm run lint
npm run format:check
npm run test
npm run build
```

也可以直接运行综合检查：

```bash
cd front
npm run check
```

### 修改代码后的 Docker 更新

```powershell
# 前端
docker compose --env-file .env -f docker/compose.yaml build frontend
docker compose --env-file .env -f docker/compose.yaml up -d --no-deps --force-recreate frontend

# 后端共享镜像：构建一个后端服务即可重建完整后端镜像
docker compose --env-file .env -f docker/compose.yaml build siteapi
docker compose --env-file .env -f docker/compose.yaml up -d --no-deps --force-recreate siteapi siterpc
```

其他局部更新、原生 Docker 重建、无缓存构建和重启方式见 [Docker 部署](docker/README.md)。

## 数据库与静态文件

- Docker MySQL 数据库名：`noviterra`
- 宿主机管理连接：`127.0.0.1:13306`
- 数据卷：`noviterra_mysql-data`
- 文章封面：`static/articlecover`
- 文章正文图片：`static/articlecontent`
- 用户头像：`static/useravatar`
- 友链 Logo：`static/friendlink`
- 全站背景：`static/station`

`.gitignore` 已忽略 `*.jpg` / `*.JPG`。图片文件只保留在本地和部署环境中，不进入当前版本控制；部署前必须单独备份 `static/`。

## 当前限制

| 项目 | 当前边界 |
| --- | --- |
| 订阅状态查询 | 支持订阅/退订操作，但没有独立的“当前邮箱是否订阅”读取接口。 |
| Agent 外部模型 | 后端已实现非流式、SSE 和知识库接口，当前页面使用非流式对话；回答能力依赖有效的外部 Provider、Base URL、API Key、模型和 Embedding Model。 |
| 历史文章换行 | 旧版编辑器的代码块换行曾丢失；数据库中的历史单行内容需要重新编辑并保存。 |
| JPG 版本控制 | JPG 已停止追踪，仓库历史和现有本地文件不会因为忽略规则自动删除；部署和迁移需单独同步静态资源。 |
| RSS | 没有正式 RSS 契约，订阅页不提供伪造链接。 |
| 旧 Site Feedback | 旧 `/site/feedback` 系列接口已移除；文章评论与站点留言统一走 Comment 服务。 |

## 文档索引

| 文档 | 用途 |
| --- | --- |
| [项目内容](doc/project/项目内容.md) | 当前功能范围、部署组成和存储边界概览。 |
| [前端开发指南](doc/project/前端开发指南.md) | 目录、页面、主题、编辑器、目录、互动组件与测试。 |
| [后端对接与部署](doc/project/后端对接与部署.md) | HTTP 映射、Docker、MySQL 可视化、静态文件和剩余缺口。 |
| [验收与维护](doc/project/项目验收与维护.md) | 收尾检查、运行状态、日志、备份与故障排查。 |
| [后端接口联调说明](doc/project/后端接口联调说明.md) | 评论文档、友链、订阅、Agent 与部署顺序。 |
| [HTTP API](doc/api/) · [Protobuf](doc/proto/) | 修改接口和生成代码时的唯一契约源。 |
| [Docker 部署](docker/README.md) | Compose 与原生命令、构建、启动、重启、局部更新、持久化和排障。 |
| [早期架构设计](doc/project/README.md) | 历史设计参考，不作为当前实现的唯一依据。 |

## 许可证

仓库尚未包含单独的 `LICENSE` 文件。再分发前请先确认项目所有者认可的授权条款。
