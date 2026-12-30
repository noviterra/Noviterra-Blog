# 后端开发指南

[重构说明](../../README.md) · [前端开发](前端开发指南.md) · [HTTP 联调](后端接口联调说明.md) · [部署](../../docker/README.md) · [验收](项目验收与维护.md)

本文对应 `version2-gin`。从一个页面追踪代码时，先在 [Gin 路由表](../../server/router/router.go) 查 HTTP 方法和路径，找到绑定的结构体方法，再按方法中调用的 RPC 名称进入相应服务。

## 按业务找入口

Gin 统一监听 `8000`。表中端口是 RPC 默认监听端口，浏览器不直接访问。

| 业务 | HTTP 实现 | 下游服务 | 主要职责 |
| --- | --- | --- | --- |
| 身份 | [IdentityAPI](../../server/api/identityapi.go) | [identityrpc · 9001](../../server/rpc/identity/logic/) | 注册、登录、刷新与撤销令牌、查询账号状态 |
| 通知 | [NoticeAPI](../../server/api/noticeapi.go) | [noticerpc · 9002](../../server/rpc/notice/logic/) | 公告管理、验证码与邮件 |
| 用户 | [UserAPI](../../server/api/userapi.go) | [userrpc · 9003](../../server/rpc/user/logic/) | 本人资料、公开资料、密码、封禁与解封 |
| 文章 | [ArticleAPI](../../server/api/articleapi.go) | [articlerpc · 9004](../../server/rpc/article/logic/) | 发布、编辑、搜索、归档与可见性 |
| 互动 | [CommentAPI](../../server/api/commentapi.go) | [commentrpc · 9005](../../server/rpc/comment/logic/) | 点赞、收藏、文章评论与站点留言 |
| 站点 | [SiteAPI](../../server/api/siteapi.go) | [siterpc · 9006](../../server/rpc/site/logic/) | 后台入口、友链、订阅和关于页 |
| 助手 | [AgentAPI](../../server/api/agentapi.go) | [agentrpc · 9007](../../server/rpc/agent/logic/) | 会话、流式对话、模型配置和知识库 |
| 文件 | [FileAPI](../../server/api/fileapi.go) | [filerpc · 9008](../../server/rpc/file/logic/) | 校验图片、生成文件名、保存与删除 |
| 第三方服务 | 由 User RPC 调用 | [thirdpartyrpc · 9009](../../server/rpc/thirdparty/logic/) | IP 定位与天气 |

## 一次登录如何影响后续请求

1. `POST /api/identity/login/id` 进入 [IdentityAPI.LoginByID](../../server/api/identityapi.go)。Gin 绑定请求并检查字段，再调用 `IdentityService.LoginByID`。
2. [LoginByIDLogic](../../server/rpc/identity/logic/loginbyidlogic.go) 校验账号密码，调用 [GenerateTokenLogic](../../server/rpc/identity/logic/generatetokenlogic.go) 生成双令牌并保存刷新凭证。HTTP 层只需把结果映射成登录响应。
3. 客户端随后请求 `GET /api/user/info`。[Auth.Handler](../../server/internal/middleware/auth.go) 解析 Access Token，向 [GetAccountState](../../server/rpc/identity/logic/getaccountstatelogic.go) 查询账号是否存在、是否封禁及当前角色，再把校验结果写入本次请求的上下文。
4. [UserAPI.GetUserInfo](../../server/api/userapi.go) 从上下文取用户 ID，调用 [GetSelfInfo](../../server/rpc/user/logic/getselfinfologic.go)。用户服务查缓存和仓储，并为本人资料补充天气。天气服务暂时不可用时仍能返回资料。
5. [用户响应映射](../../server/api/response/user.go) 分别组装本人资料和公开资料。公开资料按允许展示的字段逐项赋值，避免把邮箱带到作者页。

路由上有三种身份处理方式。`auth.Required` 要求有效账号，`auth.Optional` 在认证失败时按游客继续，其余路由由各自接口决定是否需要凭证。例如全部退出由 Identity RPC 单独验证 Bearer Token。进入 RPC 后，[一元拦截器](../../server/internal/interceptor/serviceTokenInterceptor.go) 校验内部服务凭证并传递身份。管理员操作还需由对应业务检查权限。

## 各层怎样协作

| 位置 | 开发时放在这里的内容 |
| --- | --- |
| [server/cmd](../../server/cmd/) | 进程入口，加载配置、初始化依赖、注册并启动服务 |
| [server/api](../../server/api/) | Gin 请求绑定、字段检查、初步身份和权限检查、构造 RPC 请求 |
| [server/api/response](../../server/api/response/) | HTTP 状态、前端字段、空列表、雪花 ID 和流式事件的输出 |
| `server/rpc/<域>/logic` | 每个业务用例的校验、调用顺序、异常处理，以及对其他 RPC 的调用 |
| `server/rpc/<域>/svc` | 服务使用的依赖接口及 `ServiceContext` 的组装 |
| [server/domain](../../server/domain/) | 领域模型、状态判断和可复用的业务校验 |
| [server/infrastructure](../../server/infrastructure/) | GORM 仓储、Redis 与 Lua、向量存储、文件、邮件及第三方服务实现 |
| [server/internal](../../server/internal/) | Gin 和 gRPC 启动、拦截器、连接管理及环境变量配置 |
| [server/pkg](../../server/pkg/) | JWT、密码处理、RPC 响应、日志与后台同步任务 |

### 什么时候抽接口

以 [ArticleRepository 和 ArticleCache](../../server/rpc/article/svc/servicecontext.go) 为例，业务逻辑只需要知道如何读取文章。MySQL 查询放在 [repo](../../server/infrastructure/storage/repo/)，Redis 的键与读写策略放在 [cache](../../server/infrastructure/storage/cache/)。测试时可替换服务需要的依赖。跨服务调用直接使用生成的 gRPC 客户端接口。

如果规则只依赖领域数据，例如 [Article.VisibleTo](../../server/domain/model/articlesModel.go)，就把它写成模型方法。需要同时操作缓存、数据库和下游服务的流程保留在 RPC 用例里。这样同一条可见性规则能覆盖缓存命中和回源查询两条路径。

### 新增 HTTP 接口

1. 在 [dto](../../server/api/dto/) 对应模块定义 HTTP 字段和校验标签。区分 `uri`、`form`、`header` 和 `json`。
2. 在对应 API 结构体上实现接收 `*gin.Context` 的方法。按请求绑定、校验、准备调用上下文、调用 RPC、返回响应分段。API 实例由多个请求共享，用户 ID 和请求体保留在本次调用中。
3. 复用 [response.go](../../server/api/response/response.go) 的基础响应，含业务数据的结构在对应模块中映射。RPC 侧的 [pkg/rpc/response](../../server/pkg/rpc/response/) 负责 Protobuf 响应。
4. 在 [router.go](../../server/router/router.go) 注册方法并选择鉴权方式。检查 [api.ts](../../front/src/services/api.ts) 的字段映射，补充路由和响应测试。新增路由时同步核对 [路由数量断言](../../server/router/router_test.go)。

## 修改或新增 RPC

所有 RPC 方法和消息字段的源文件都在 [doc/proto](../proto/)。以下以文章服务为例。

1. 修改 [article.proto](../proto/article.proto)。保留已有字段编号，删除字段时预留原编号。新增方法需要同时声明请求和返回消息。
2. 在仓库根目录运行 `go run ./tools/protogen`。工具调用 `protoc`、`protoc-gen-go`、`protoc-gen-go-grpc` 和仓库内的服务端适配生成器。
3. 在 [logic](../../server/rpc/article/logic/) 实现对应的 `New<方法名>Logic` 和同名方法。生成器只生成协议与转发代码，业务实现由开发者维护。
4. 更新调用方、DTO 映射和测试。若新增独立服务，还要在 `server/cmd` 注册服务，配置监听地址、调用地址和 Compose 入口。

| 生成结果 | 作用 |
| --- | --- |
| [article.pb.go](../../server/rpc/article/types/articlerpc/article.pb.go) | 消息类型与序列化信息 |
| [article_grpc.pb.go](../../server/rpc/article/types/articlerpc/article_grpc.pb.go) | gRPC 客户端、服务端接口与注册函数 |
| [articleserviceserver.go](../../server/rpc/article/server/articleserviceserver.go) | 把请求转交给对应的 Logic |

这三类文件均由工具生成。当前文章生成文件头记录了 `protoc v5.29.3`、`protoc-gen-go v1.36.12` 和 `protoc-gen-go-grpc v1.6.2`。复现生成结果时可按文件头核对本机工具版本。

```sh
go run ./tools/protogen -check
go test ./server/api/response ./server/router ./server/rpc/identity/server
go test ./...
go vet ./...
go build ./...
```

`-check` 在临时目录重新生成并比对输出。它能发现生成文件缺失或内容不一致。业务兼容性仍要通过测试和[联调](后端接口联调说明.md)确认。
