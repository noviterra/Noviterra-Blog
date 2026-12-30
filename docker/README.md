# 使用 Docker Compose 部署 Gin 版

本文对应 `version2-gin` 的 [compose.yaml](compose.yaml)。以下 PowerShell 命令从仓库根目录执行，Docker 需要能运行 Linux 容器。只想预览页面时，可直接使用[前端演示模式](../doc/project/前端开发指南.md)。

## 1. 准备独立配置和数据

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
New-Item -ItemType Directory -Force static | Out-Null
```

对照 [.env.example](../.env.example) 编辑 `.env`。已有配置时逐项核对，特别是从 `main` 迁移的环境。

| 配置 | 需要核对的内容 |
| --- | --- |
| 数据库 | `NOVITERRA_MYSQL_PASSWORD`、`NOVITERRA_MYSQL_DATABASE`。默认 Compose 初始化 MySQL 的 root 账号，应用的 `NOVITERRA_MYSQL_USER` 默认也为 root |
| 登录和服务通信 | 分别设置 `NOVITERRA_JWT_ACCESS_SECRET`、`NOVITERRA_JWT_REFRESH_SECRET`、`NOVITERRA_SERVICE_TOKEN`、`NOVITERRA_SKIP_TOKEN`。同一部署中的服务共享对应配置 |
| 站点 | `NOVITERRA_SERVER_OWNER` 指向已有站主账号。该变量只提供站主 ID，角色和账号资料来自数据库 |
| 邮件与天气 | 邮件验证码需要 SMTP 发件配置和对应服务的授权码。定位、天气请求读取 `GAODE_WEB_APIKEY` |
| 助手 | 设置 `NOVITERRA_AGENT_SECRET_KEY`，迁移已有模型配置时保留原密钥。模型、嵌入和知识库还需要相应的服务配置 |
| 管理面板 | Compose 默认为 `0.0.0.0`。仅在本机使用时，在 `.env` 中加入 `NOVITERRA_ADMIN_BIND_ADDR=127.0.0.1`，限制 Adminer、Redis Commander 和 Qdrant 的宿主机绑定地址 |

Compose 将数据库、Redis、Qdrant 和 RPC 的连接地址覆盖为容器服务名。保留默认的内部监听端口，特别是 [Nginx](nginx.conf) 使用的 `api:8000`。如果修改监听端口，也要同步修改相应上游地址。

### 从旧部署迁移

- Compose 项目名为 `noviterra-gin`。默认创建独立的 `mysql-data`、`redis-data` 和 `qdrant-data` 卷。仅切换代码分支不会迁移旧数据。
- 先备份原数据库、向量数据、静态目录和部署配置。在独立环境恢复副本后再启动新版 RPC。[仓储初始化](../server/infrastructure/storage/repo/initMySQL.go) 会对相关表执行 GORM 自动迁移。
- `static/` 是宿主机目录，独立于数据卷。请复制上传图片、站点背景和默认头像。仓库忽略 JPG 文件，新克隆的目录可能没有这些素材。
- 同机运行两个版本时还需检查宿主机端口冲突。修改端口映射的宿主机一侧后，按实际映射访问页面和数据库。

## 2. 启动和检查

```powershell
docker compose --env-file .env -f docker/compose.yaml config --quiet
docker compose --env-file .env -f docker/compose.yaml up -d --build
docker compose --env-file .env -f docker/compose.yaml ps
Invoke-RestMethod "http://127.0.0.1:8080/api/user/host"
```

| 宿主机入口 | 用途 |
| --- | --- |
| `http://127.0.0.1:8080` | Vue 页面、`/api` 接口、`/media` 与 `/static` 静态文件 |
| `127.0.0.1:13306` | MySQL。容器内使用 `mysql:3306` |
| `127.0.0.1:16379` | Redis。容器内使用 `redis:6379` |
| `http://127.0.0.1:8081` | Adminer，数据库服务器填 `mysql` |
| `http://127.0.0.1:8082` | Redis Commander |
| `http://127.0.0.1:6333/dashboard` | Qdrant 管理页面 |

容器内的 Gin 和九个 gRPC 服务都没有直接发布宿主机端口。`frontend` 将 `/api/` 原样转发给 Gin，并关闭代理缓冲以支持流式对话。`filerpc` 写入 `/app/static`，`frontend` 只读挂载同一目录。

站主接口只验证入口是否可达。后续按[验收清单](../doc/project/项目验收与维护.md)检查下游依赖和实际业务。

## 3. 更新和重启

[后端镜像](Dockerfile.backend) 一次编译 `server/cmd` 下的所有入口。`api` 和九个 RPC 服务共用该镜像，各自运行不同的二进制文件。

```powershell
# 只修改了前端或 Nginx 配置
docker compose --env-file .env -f docker/compose.yaml up -d --build --no-deps frontend

# 只修改了 Gin 接口，且下游协议未变
docker compose --env-file .env -f docker/compose.yaml build api
docker compose --env-file .env -f docker/compose.yaml up -d --no-deps --force-recreate api

# 修改了共享代码或 RPC 契约，更新整套后端
docker compose --env-file .env -f docker/compose.yaml build api
docker compose --env-file .env -f docker/compose.yaml up -d --no-deps --force-recreate api identityrpc noticerpc userrpc articlerpc commentrpc siterpc agentrpc filerpc thirdpartyrpc

# 镜像与配置均未变化，只需重启进程
docker compose --env-file .env -f docker/compose.yaml restart api
```

局部更新假设其余依赖已经运行。修改 `.env` 后用 `up -d --force-recreate` 重新创建受影响的容器。修改数据库初始化变量不会自动修改已有数据卷里的账号或密码。

## 4. 排查问题

```powershell
docker compose --env-file .env -f docker/compose.yaml ps -a
docker compose --env-file .env -f docker/compose.yaml logs --tail=100 frontend api
docker compose --env-file .env -f docker/compose.yaml logs --tail=100 identityrpc userrpc thirdpartyrpc
docker compose --env-file .env -f docker/compose.yaml logs --tail=100 articlerpc commentrpc
```

遇到 HTTP 502 先核对 `frontend` 和 `api`。如果仅某一业务失败，再按[服务表](../doc/project/README.md)检查目标 RPC 和它依赖的基础设施。停止项目并保留命名卷可以使用 `docker compose --env-file .env -f docker/compose.yaml down`。
