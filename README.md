# Noviterra Blog · Gin 重构版

Noviterra 是一个前后端分离的个人博客，支持文章创作、评论与收藏、友链、订阅和带知识库的站点助手。前端使用 Vue 3 与 TypeScript，后端由一个 Gin HTTP 入口和九个 gRPC 服务组成。

| 分支 | 实现 | 适合从哪里读起 |
| --- | --- | --- |
| [main](https://github.com/noviterra/Noviterra-Blog/tree/main) | 原版，基于 go-zero | 按业务域拆分的 API、RPC 与 goctl 工程 |
| [version2-gin](https://github.com/noviterra/Noviterra-Blog/tree/version2-gin) | 本文介绍的重构版，使用 Gin 和原生 gRPC-Go | [路由表](server/router/router.go)、[Gin 接口](server/api/) 和 [RPC 业务实现](server/rpc/) |

## 为什么重构

在 `main` 分支，追踪一条 HTTP 请求通常要在路由、Handler、API Logic 和 RPC Logic 之间切换。以阅读草稿为例，开发者需要找出两处判断。一处确认访问者的身份，另一处决定这位访问者能否阅读文章。

这次重构将原来分散在 Handler 和 API Logic 中的请求处理合并成 Gin 结构体方法。中间件识别访问者，接口方法解析请求，文章 RPC 负责取出文章、判断可见性和记录浏览量。这样，改请求参数时可以从 API 入手，改草稿访问规则时可以直接找到领域模型。

## 请求如何走到业务代码

```mermaid
flowchart TD
    Web["Vue 3 · front"] --> Proxy["Vite / Nginx"]
    Proxy -->|"/api/*"| Gin["Gin · router + middleware"]
    Proxy -->|"/static/* · /media/*"| Files["静态资源"]
    Gin --> API["按业务组织的 API 方法"]
    API -->|"gRPC"| RPC["RPC 服务 · logic"]
    RPC --> Domain["领域模型与校验规则"]
    RPC -->|通过接口调用| Infra["基础设施实现"]
    Infra --> Store["MySQL · Redis · Qdrant · 文件系统"]
    Infra --> External["邮件 · 地理位置与天气"]
```

| 关注点 | `main` | `version2-gin` |
| --- | --- | --- |
| HTTP 入口 | 8 个业务模块分别启动 REST 服务 | 一个 Gin 进程监听 `8000`，按模块注册路由 |
| 接口实现 | `.api` 生成路由和 Handler，API Logic 处理请求 | 结构体方法完成参数绑定、初步校验和 RPC 调用，`api/response` 统一写响应 |
| 业务编排 | go-zero 的 RPC 工程与 zrpc | gRPC-Go 服务接入，`rpc/<业务域>/logic` 实现具体用例 |
| 领域与存储 | 业务代码和共享包分担规则与持久化 | `domain` 放模型与校验，`infrastructure` 实现仓储、缓存和外部能力 |
| 服务寻址 | YAML 配置与 etcd 服务发现 | 环境变量指定地址，Compose 内通过服务名访问 |
| 接口生成 | goctl 工程生成流程 | HTTP 路由和 DTO 由 Go 代码维护，RPC 始终从 `.proto` 生成 |

迁移保留了原有的 64 组 HTTP 方法与路径组合。Vite 和 Nginx 只需配置一个 API 上游，各模块的 HTTP 接口随同一个进程发布。下游 RPC 仍可单独运行，服务地址变更由部署配置负责。

## 沿着文章详情读一遍

以 `GET /api/article/:article` 为例。路由直接绑定到结构体方法。

```go
r.GET("/api/article/:article", auth.Optional, api.ArticleAPI.GetArticleDetail)
```

1. [鉴权中间件](server/internal/middleware/auth.go) 解析 Bearer Token，调用 Identity RPC 查询账号状态。这个路由允许游客访问，通过校验的用户会携带账号和角色信息。
2. [ArticleAPI.GetArticleDetail](server/api/articleapi.go) 读取路径参数，把 `?t=edit` 映射到 `SkipView`，调用由 [article.proto](doc/proto/article.proto) 生成的客户端。
3. [文章 RPC](server/rpc/article/logic/getarticledetaillogic.go) 校验文章 ID，依次检查布隆过滤器、Redis 和 MySQL。缓存命中和数据库查询最终都调用 [Article.VisibleTo](server/domain/model/articlesModel.go)。
4. 公开文章允许游客阅读，草稿和私密文章仅作者可读。可见性判断通过后才记录浏览量，编辑预览跳过计数。最后由 [文章响应代码](server/api/response/article.go) 将 RPC 结果映射为前端 DTO。

这里借用了 DDD 的分层思路。可见性规则可以直接对领域模型做[单元测试](server/domain/model/article_test.go)。读缓存、查数据库、调用其他服务的顺序由 RPC 用例决定。仓储和缓存等依赖在[使用它们的服务](server/rpc/article/svc/servicecontext.go)中定义接口，具体实现放在基础设施层。

## 如何修改接口

### HTTP 接口

从 [router.go](server/router/router.go) 进入 [api](server/api/)。请求和响应字段见 [dto](server/api/dto/)，JSON 输出和 SSE 事件见 [response](server/api/response/)。修改时同步检查[前端接口适配](front/src/services/api.ts)。

### RPC 契约

新增或修改方法、请求字段、响应字段时，先改 [doc/proto](doc/proto/)，再在仓库根目录执行生成命令。

```sh
go run ./tools/protogen
```

[生成工具](tools/protogen/main.go) 调用 `protoc` 和 Go 插件，生成消息、客户端、服务端接口及服务端适配代码。在对应的 `logic` 目录实现业务后，执行以下检查。

```sh
go run ./tools/protogen -check
go test ./...
go vet ./...
```

生成文件由工具维护。插件版本、输出位置和新增方法的步骤见[后端开发指南](doc/project/README.md)。

## 运行与迁移

- **体验页面**　使用 Node.js 22.12 或更高版本，在 `front` 下执行 `npm ci` 和 `npm run dev:demo`，访问 [本地演示页](http://127.0.0.1:5173)。演示模式使用本地数据。
- **启动完整项目**　按 [Docker 部署说明](docker/README.md) 准备 `.env` 和 `static/`，启动后从 [Nginx 入口](http://127.0.0.1:8080) 访问。
- **本地调试后端**　使用 Go 1.25.5 或更高版本。进程入口在 [server/cmd](server/cmd/)，配置示例见 [.env.example](.env.example)。[本地联调](doc/project/后端接口联调说明.md) 说明了如何选用本机 Gin 或容器中的 API。

从 `main` 迁移时，浏览器沿用 `/api` 路径。直接调用旧 REST 端口或 `/novblog` 路径的客户端需要修改地址。登录签发令牌、文件上传等内部 RPC 契约有调整，请配套更新调用方和服务端。Compose 项目名为 `noviterra-gin`，旧项目的数据卷不会自动迁入。切换前请备份数据库和静态资源，先在独立环境验证。

## 相关文档

[后端开发指南](doc/project/README.md) · [接口联调](doc/project/后端接口联调说明.md) · [前端开发指南](doc/project/前端开发指南.md) · [部署与更新](docker/README.md) · [验收与维护](doc/project/项目验收与维护.md)
