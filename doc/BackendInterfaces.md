# 后端接口联调说明

HTTP 契约定义在 `doc/api`，gRPC 契约定义在 `doc/proto`。新增接口使用项目原有的 `status`、`errcode`、`message` 响应字段；携带数据的响应通常将这三个字段放在 `response` 中。`errcode = 0` 仅表示成功。新增接口的失败会同时返回对应的 HTTP 状态；已有业务接口可能继续以 HTTP 200 携带非零业务码，客户端应检查业务码。

## Site / Comment

以下路径以 `/novblog/site` 为前缀：

| 方法与路径 | 访问权限与契约 |
| --- | --- |
| `POST /dashboard/home` | Bearer JWT；原有角色校验不变。 |
| `POST /friendlink/apply` | Bearer JWT；`request_info` 内含 `link`、`link_name`、`self_information`、`link_logo`（HTTP(S) URL）。联系邮箱可不填，默认使用绑定邮箱。新申请状态为 `0`（待审）。 |
| `GET /friendlink/list` | 公开，返回 `friend_links`：链接、名称、简介、Logo 和状态。仅返回 `1`（已通过）且未取消的记录；`2` 为取消或已删除。旧记录的 Logo 可能为空。 |
| `POST /subscribe`、`POST /unsubscribe` | Bearer JWT；JSON `{"email":"账号已验证的邮箱"}`，只允许操作本人绑定邮箱。返回 `subscribed`、`changed`、`privacy_notice`、`response`；重复操作成功且 `changed=false`。退订删除订阅记录，不返回邮箱。本批未引入独立邮箱确认或邮件投递任务。 |
| `POST /feedback` | Bearer JWT；JSON `{"comment":"必填，1–280 字","parent_id":0}`，`parent_id` 可省略；回复时传入已审核父评论的 ID，可继续回复子评论。同一账号可多次评论、回复。返回待审评论（`status=0`）及 `parent_id`、`root_id`。 |
| `GET /feedback` | 公开，默认分页读取已通过（`status=1`）的首评；传入 `root_id` 可按时间正序展开该首评的全部已审核回复。每条记录包含 `parent_id`、`root_id`，用于还原多层回复关系。支持 `page`、`page_size`，默认 `1`、`20`，`total_count` 为当前查询的匹配数量。 |
| `GET /feedback/pending` | 管理员／超级管理员；分页读取待审评价。 |
| `PATCH /feedback/:id` | 管理员／超级管理员；将待审评价标为通过。 |
| `DELETE /feedback/:id` | 管理员／超级管理员；软删除目标评论及其全部子回复。 |

`GET /novblog/comment/article/:id/interaction` 返回 `logged_in`、`liked`、`collected`、`like_count`、`collect_count`。游客也可读取计数，其余三个字段为 `false`；提供有效 Bearer JWT 时读取当前账号状态。接口读取与现有点赞、收藏写入一致的 Redis 数据。

站点评论正文会去除首尾空白，空白正文返回非零业务码。`parent_id=0` 创建首评，回复返回所属首评的 `root_id`。回复目标须已通过审核，目标或其根评论已删除时返回 `SiteFeedbackNotFound`。待审列表默认包含待审首评及回复，管理员可以通过审核后继续回复。

## Article / User

- `GET /novblog/article/list` 通过查询参数接收 `category`、`tag`、`sort`；`POST /novblog/article/search` 通过 JSON 接收同名可选字段。分类与标签同时提供时取交集，`sort` 为 `latest`（默认）或 `oldest`。`total_count` 是分页前的匹配文章总数；列表及搜索仅返回公开且未删除的文章。`page_size` 为 5–15，页码从 1 开始。
- `POST /novblog/article/publish` 仍使用 multipart，提交标题、正文、标签、摘要、封面和可选分类，不需要 `article_id`。返回顶层 `article_id`（十进制字符串，保持雪花 ID 精度）。封面持久化是原有的第二步：若文章已创建但后续封面保存失败，响应为非零业务码并保留已创建的 `article_id`，客户端不要重复发布，可对该 ID 单独更新封面。
- `GET /novblog/article/:article` 返回 `publisher_id`、`status` 和 `updated_at`。状态：`0` 草稿、`1` 已发布、`2` 私密、`3` 删除。草稿和私密文章仅作者携带有效 Bearer JWT 可见；删除状态不对外返回文章内容。
- `GET /novblog/user/batchinfo` 的用户项增加 `is_blacklisted`。沿用字段 `Role`：`0` 普通用户、`1` 管理员、`2` 超级管理员。

## Identity

- `POST /novblog/identity/logout`：JSON `{"refreshToken":"..."}`。只撤销与该凭证完全匹配的当前记录；已轮换的旧凭证不会删除新的凭证。仍在有效期内且已撤销的凭证再次退出是幂等成功。
- `POST /novblog/identity/logout/all`：使用 Bearer Access Token，无须请求体，撤销账号当前保存的所有 Refresh Token。当前存储模式每个账号只保留一条 Refresh Token，新登录会替换该记录。
- 撤销提交后 Refresh Token 立即不能再刷新；并发刷新只允许一个请求成功轮换。已经签发的 Access Token 在过期前仍有效，账号封禁仍由鉴权中间件检查。前端退出后应同时清除本地两种凭证。

## 部署顺序

1. 在测试库先验证后再在已有 Noviterra 数据库执行 `server/deploy/sql/migrations` 中的 Goose 迁移（00012–00016），之后部署新版 RPC，再部署 API。迁移假设 `article`、`friend_links` 和 `auth` 已存在，**不是空库初始化脚本**。
2. 回退时先停止新版流量并回退服务。向下迁移会删除订阅、评价及新增列的数据；先备份。若需缩回 `auth.refresh_token` 的长度，先撤销长度超过 256 的凭证；受影响用户需重新登录。
3. Agent HTTP 的 `/chat`、`/deploy` 当前仍未接入 RPC；合法请求明确返回 HTTP 501 / `AgentNotImplemented`，不是成功。
