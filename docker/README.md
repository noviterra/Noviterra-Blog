# Noviterra Docker 部署与更新

本文档说明如何使用 Docker Desktop 部署、重启和更新 Noviterra。所有 Docker 相关文件都位于 `docker/` 目录，仓库根目录只需要保留供 Docker 使用的 `.dockerignore` 和 `.env`。

部署与维护统一使用本文中的 Docker Compose 或 Docker 原生命令。除特别说明外，所有命令均从项目根目录执行：

```powershell
cd D:\GoProject\IT\Noviterra
```

## 1. 部署架构

Compose 会创建以下容器：

- 8 个 REST API：Identity、User、Article、Comment、Notice、Site、File、Agent
- 8 个 gRPC RPC：Identity、User、Article、Comment、Notice、Site、File、Agent
- MySQL 8
- Redis 7
- etcd 3.5
- Qdrant
- Nginx + Vue 前端

访问入口：

| 服务 | 地址 |
| --- | --- |
| 前端 | `http://127.0.0.1:8080` |
| Docker MySQL | `127.0.0.1:13306` |
| Adminer 数据库面板 | `http://服务器IP:8081` |
| Redis Commander | `http://服务器IP:8082` |
| Qdrant 管理面板 | `http://服务器IP:6333/dashboard` |

RPC、Redis 和 etcd 只在容器网络内部访问。MySQL 和 Redis 服务端口仍只映射到宿主机回环地址；Adminer、Redis Commander 和 Qdrant 面板默认监听 `0.0.0.0`，可通过 `NOVITERRA_ADMIN_BIND_ADDR=127.0.0.1` 收紧为本机访问。公网开放管理面板时，必须在云防火墙中限制来源 IP。

后端 16 个 Go 服务共用一个镜像 `noviterra-project:local`；`Dockerfile.backend` 会一次编译全部二进制文件。前端使用独立镜像 `noviterra-frontend:local`。

## 2. 文件结构

```text
docker/
├── README.md
├── compose.yaml
├── Dockerfile.backend
├── Dockerfile.frontend
└── nginx.conf
```

仓库根目录还需要：

```text
.dockerignore
.env
```

`.dockerignore` 必须位于仓库根目录，这是 Docker 的固定读取规则。

## 3. 前置条件

### 3.1 安装并启动 Docker Desktop

要求：

- Docker Desktop 已启动；
- Docker Engine 正常运行；
- 使用 Linux containers；
- 使用 Compose 方案时，`docker compose` 命令可用。

验证：

```powershell
docker version
docker compose version
docker info
```

### 3.2 准备环境变量

Compose 和原生 Docker 命令都使用仓库根目录的 `.env`。

首次部署时：

```powershell
Copy-Item .env.example .env
```

然后编辑 `.env`，至少替换以下敏感值：

```dotenv
NOVITERRA_MYSQL_PASSWORD=你的数据库密码
NOVITERRA_MYSQL_DATABASE=你的数据库名
NOVITERRA_JWT_ACCESS_SECRET=随机访问令牌密钥
NOVITERRA_JWT_REFRESH_SECRET=随机刷新令牌密钥
NOVITERRA_SERVICE_TOKEN=内部服务令牌
NOVITERRA_SKIP_TOKEN=内部跳过令牌
NOVITERRA_AGENT_SECRET_KEY=模型密钥加密密钥
NOVITERRA_USER_SMTP_PASSWORD=用户服务邮箱密码
NOVITERRA_NOTICE_SMTP_PASSWORD=通知服务邮箱密码
```

不要提交真实 `.env`。

容器内部必须使用 Docker 网络中的服务名，因此 Compose 会覆盖以下变量：

```text
NOVITERRA_ETCD_HOST=etcd:2379
NOVITERRA_MYSQL_HOST=mysql
NOVITERRA_MYSQL_PORT=3306
NOVITERRA_REDIS_ADDR=redis:6379
NOVITERRA_QDRANT_HOST=qdrant
NOVITERRA_QDRANT_PORT=6333
```

本机直接运行 Go 服务时使用的 `127.0.0.1` 不应影响这套容器配置。

## 4. 首次部署

Compose 和原生 Docker 是两套并列方案。请选择其中一种管理同一组容器，不要在同一套部署上混用两套容器名。

### 4.1 Compose 方案

先构建全部镜像：

```powershell
docker compose --progress plain --env-file .env -f docker\compose.yaml build
```

再启动全部服务：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d
```

也可以在一次命令中完成构建和启动：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --build
```

首次构建会：

1. 下载基础镜像；
2. 编译 16 个 Go 服务；
3. 构建 Vue 前端；
4. 启动 MySQL、Redis、etcd、Qdrant；
5. 启动全部后端服务；
6. 启动 Nginx 前端。

首次构建通常需要 5～20 分钟。`docker compose ... up -d` 只启动已有镜像，不会自动重新编译源码。

### 4.2 原生 Docker 方案

原生方案需要手动创建网络、数据卷和容器。以下命令使用独立的 `noviterra-net` 网络，以及 `noviterra-*` 形式的容器名。

#### 4.2.1 构建镜像

```powershell
docker build -f docker/Dockerfile.backend -t noviterra-project:local .
docker build -f docker/Dockerfile.frontend -t noviterra-frontend:local .
```

#### 4.2.2 创建网络和数据卷

```powershell
docker network create noviterra-net
docker volume create noviterra-mysql-data
docker volume create noviterra-redis-data
docker volume create noviterra-etcd-data
docker volume create noviterra-qdrant-data
```

如果资源已经存在，Docker 会提示 already exists，可忽略后继续。

#### 4.2.3 启动基础设施

MySQL 命令中的两个值需要替换为 `.env` 中的 `NOVITERRA_MYSQL_PASSWORD` 和 `NOVITERRA_MYSQL_DATABASE`：

```powershell
docker run -d --name noviterra-mysql --network noviterra-net --restart unless-stopped -p 127.0.0.1:13306:3306 -e MYSQL_ROOT_PASSWORD=你的数据库密码 -e MYSQL_DATABASE=你的数据库名 -e TZ=Asia/Shanghai -v noviterra-mysql-data:/var/lib/mysql mysql:8.0 --character-set-server=utf8mb4 --collation-server=utf8mb4_unicode_ci

docker run -d --name noviterra-redis --network noviterra-net --restart unless-stopped -p 127.0.0.1:16379:6379 -v noviterra-redis-data:/data redis:7-alpine redis-server --appendonly yes

docker run -d --name noviterra-etcd --network noviterra-net --restart unless-stopped -v noviterra-etcd-data:/etcd-data quay.io/coreos/etcd:v3.5.21 /usr/local/bin/etcd --name=default --data-dir=/etcd-data --listen-client-urls=http://0.0.0.0:2379 --advertise-client-urls=http://etcd:2379 --listen-peer-urls=http://0.0.0.0:2380 --initial-advertise-peer-urls=http://etcd:2380 --initial-cluster=default=http://etcd:2380 --initial-cluster-state=new

docker run -d --name noviterra-qdrant --network noviterra-net --restart unless-stopped -p 127.0.0.1:6333:6333 -v noviterra-qdrant-data:/qdrant/storage qdrant/qdrant:latest
```

等待约 15～30 秒，确认 MySQL、Redis 和 etcd 已经可用：

```powershell
docker ps
docker logs --tail=100 noviterra-mysql
docker logs --tail=100 noviterra-redis
docker logs --tail=100 noviterra-etcd
```

#### 4.2.4 启动后端服务

下面的 PowerShell 函数封装原生 `docker run` 的公共参数：

```powershell
function Start-NoviterraBackend {
  param(
    [Parameter(Mandatory)][string]$Service,
    [Parameter(Mandatory)][string]$Binary
  )

  $dockerArgs = @(
    'run', '-d',
    '--name', "noviterra-$Service",
    '--network', 'noviterra-net',
    '--restart', 'unless-stopped',
    '--env-file', '.env',
    '-e', 'NOVITERRA_ETCD_HOST=etcd:2379',
    '-e', 'NOVITERRA_MYSQL_HOST=mysql',
    '-e', 'NOVITERRA_MYSQL_PORT=3306',
    '-e', 'NOVITERRA_REDIS_ADDR=redis:6379',
    '-e', 'NOVITERRA_QDRANT_HOST=qdrant',
    '-e', 'NOVITERRA_QDRANT_PORT=6333'
  )

  if ($Service -in @('userapi', 'articleapi', 'siteapi', 'fileapi', 'filerpc')) {
    $dockerArgs += @('-v', "$((Get-Location).Path)\static:/app/static")
  }

  $dockerArgs += @('noviterra-project:local', $Binary)
  & docker @dockerArgs
}
```

启动全部 16 个后端服务：

```powershell
$backendServices = [ordered]@{
  identityrpc = '/app/bin/identityrpc'
  identityapi = '/app/bin/identityapi'
  userrpc     = '/app/bin/userrpc'
  userapi     = '/app/bin/userapi'
  articlerpc  = '/app/bin/articlerpc'
  articleapi  = '/app/bin/articleapi'
  commentrpc  = '/app/bin/commentrpc'
  commentapi  = '/app/bin/commentapi'
  noticerpc   = '/app/bin/noticerpc'
  noticeapi   = '/app/bin/noticeapi'
  siterpc     = '/app/bin/siterpc'
  siteapi     = '/app/bin/siteapi'
  filerpc     = '/app/bin/filerpc'
  fileapi     = '/app/bin/fileapi'
  agentrpc    = '/app/bin/agentrpc'
  agentapi    = '/app/bin/agentapi'
}

foreach ($item in $backendServices.GetEnumerator()) {
  Start-NoviterraBackend -Service $item.Key -Binary $item.Value
}
```

#### 4.2.5 启动前端

```powershell
docker run -d --name noviterra-frontend --network noviterra-net --restart unless-stopped -p 8080:80 -v "$((Get-Location).Path)\static:/usr/share/nginx/static:ro" noviterra-frontend:local
```

## 5. 启动、重启与停止

### 5.1 Compose

启动已有容器：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d
```

只重启前端进程，不重建镜像、不重新读取 `.env`：

```powershell
docker compose --env-file .env -f docker\compose.yaml restart frontend
```

只重启一个后端容器：

```powershell
docker compose --env-file .env -f docker\compose.yaml restart userapi
```

重启全部容器：

```powershell
docker compose --env-file .env -f docker\compose.yaml restart
```

停止并删除容器，但保留命名卷和 `static/` 数据：

```powershell
docker compose --env-file .env -f docker\compose.yaml down
```

`restart` 只重启现有容器，不会使用新镜像，也不会应用修改后的 `.env`、端口、挂载或 Compose 配置。需要应用这些变化时，应重建容器，见第 7 节。

### 5.2 原生 Docker

重启前端：

```powershell
docker restart noviterra-frontend
```

重启一个后端：

```powershell
docker restart noviterra-userapi
```

重启所有项目容器：

```powershell
docker ps -q --filter "name=^/noviterra-" | ForEach-Object { docker restart $_ }
```

停止所有项目容器：

```powershell
docker ps -q --filter "name=^/noviterra-" | ForEach-Object { docker stop $_ }
```

重新启动已停止的项目容器：

```powershell
docker ps -aq --filter "name=^/noviterra-" | ForEach-Object { docker start $_ }
```

原生 `docker restart` 同样不会更新镜像、环境变量或容器配置。镜像或运行参数变化后必须删除并重新创建对应容器。

## 6. 验证部署

### 6.1 Compose

查看状态：

```powershell
docker compose --env-file .env -f docker\compose.yaml ps
```

查看全部日志：

```powershell
docker compose --env-file .env -f docker\compose.yaml logs -f --tail=200
```

只查看 Agent：

```powershell
docker compose --env-file .env -f docker\compose.yaml logs -f agentapi agentrpc
```

### 6.2 原生 Docker

```powershell
docker ps --filter "name=^/noviterra-"
docker logs --tail=200 noviterra-frontend
docker logs -f --tail=200 noviterra-userapi
```

### 6.3 接口检查

```powershell
Invoke-WebRequest http://127.0.0.1:8080/
Invoke-RestMethod http://127.0.0.1:6333/collections
Invoke-RestMethod http://127.0.0.1:8080/api/agent/status
```

## 7. 修改代码后如何更新

先判断改动类型：

| 修改内容 | 是否需要构建镜像 | 更新方式 |
| --- | --- | --- |
| 只修改 `static/` 中的图片、头像或封面 | 否 | 文件由宿主机目录挂载，刷新页面即可 |
| 只修改 `.env` | 否 | 重新创建相关容器，让新环境变量生效 |
| 只修改 `docker/compose.yaml` | 否 | 重新创建受影响的 Compose 容器 |
| 修改 Vue、前端样式或 `docker/nginx.conf` | 是，前端镜像 | 构建 `frontend`，再重建前端容器 |
| 修改 Go 后端代码或 `Dockerfile.backend` | 是，后端共享镜像 | 构建后端镜像，再重建受影响的后端容器 |
| 不确定缓存是否正常、基础镜像变更或全量升级 | 是 | 无缓存全量构建并重建全部容器 |

重新执行 `build` 只会生成新镜像；正在运行的容器仍使用旧镜像。构建之后必须使用 `up --force-recreate`（Compose）或 `docker rm` 加 `docker run`（原生 Docker）重建容器。

### 7.1 只修改前端

#### Compose

```powershell
docker compose --env-file .env -f docker\compose.yaml build frontend
docker compose --env-file .env -f docker\compose.yaml up -d --no-deps --force-recreate frontend
```

`--no-deps` 表示只处理前端，不重启它依赖的后端服务。

#### 原生 Docker

```powershell
docker build -f docker/Dockerfile.frontend -t noviterra-frontend:local .
docker rm -f noviterra-frontend
docker run -d --name noviterra-frontend --network noviterra-net --restart unless-stopped -p 8080:80 -v "$((Get-Location).Path)\static:/usr/share/nginx/static:ro" noviterra-frontend:local
```

### 7.2 只更新某个后端服务

后端 16 个服务共用一个 `noviterra-project:local` 镜像。即使只构建一个后端服务名，Docker 也会执行同一个 `Dockerfile.backend` 并编译全部二进制文件；实际变化取决于重建了哪些容器。

#### Compose

先重建共享后端镜像。下面任选一个后端服务名即可触发同一个后端 Dockerfile：

```powershell
docker compose --env-file .env -f docker\compose.yaml build identityrpc
```

只重建确实改动过的后端容器，例如 `userapi`：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --no-deps --force-recreate userapi
```

如果一个共享模块影响了多个服务，在命令末尾列出全部需要重建的服务，例如：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --no-deps --force-recreate userrpc userapi articlerpc articleapi
```

如果改动影响所有后端服务，重建全部后端容器：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --no-deps --force-recreate identityrpc identityapi userrpc userapi articlerpc articleapi commentrpc commentapi noticerpc noticeapi siterpc siteapi filerpc fileapi agentrpc agentapi
```

#### 原生 Docker

先重建共享镜像：

```powershell
docker build -f docker/Dockerfile.backend -t noviterra-project:local .
```

再删除并重新创建受影响的后端容器。以 `identityapi` 为例：

```powershell
docker rm -f noviterra-identityapi
docker run -d --name noviterra-identityapi --network noviterra-net --restart unless-stopped --env-file .env -e NOVITERRA_ETCD_HOST=etcd:2379 -e NOVITERRA_MYSQL_HOST=mysql -e NOVITERRA_MYSQL_PORT=3306 -e NOVITERRA_REDIS_ADDR=redis:6379 -e NOVITERRA_QDRANT_HOST=qdrant -e NOVITERRA_QDRANT_PORT=6333 noviterra-project:local /app/bin/identityapi
```

`userapi`、`articleapi`、`siteapi`、`fileapi`、`filerpc` 还需要挂载静态目录。以 `userapi` 为例：

```powershell
docker rm -f noviterra-userapi
docker run -d --name noviterra-userapi --network noviterra-net --restart unless-stopped --env-file .env -e NOVITERRA_ETCD_HOST=etcd:2379 -e NOVITERRA_MYSQL_HOST=mysql -e NOVITERRA_MYSQL_PORT=3306 -e NOVITERRA_REDIS_ADDR=redis:6379 -e NOVITERRA_QDRANT_HOST=qdrant -e NOVITERRA_QDRANT_PORT=6333 -v "$((Get-Location).Path)\static:/app/static" noviterra-project:local /app/bin/userapi
```

其他后端服务只需替换容器名和最后一个二进制文件名。如果在一个新的 PowerShell 会话中操作，也可以重新执行 4.2.4 节的 `Start-NoviterraBackend` 函数，然后执行：

```powershell
docker rm -f noviterra-userapi
Start-NoviterraBackend -Service userapi -Binary /app/bin/userapi
```

### 7.3 只修改 `.env`

不需要重新构建镜像，但要重新创建容器，因为 `docker restart` 不会重新读取环境变量。

#### Compose

重建全部容器：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --force-recreate
```

只更新一个服务：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --no-deps --force-recreate userapi
```

#### 原生 Docker

需要删除并重新执行对应容器的 `docker run` 命令。前端不读取 `.env`，通常不需要重建；后端容器都使用 `--env-file .env`，修改公共变量后应逐个重新创建受影响的后端容器。

### 7.4 全量重建

#### Compose

普通全量重建：

```powershell
docker compose --progress plain --env-file .env -f docker\compose.yaml build
docker compose --env-file .env -f docker\compose.yaml up -d --force-recreate
```

也可以执行：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --build --force-recreate
```

缓存异常、依赖升级或基础镜像变化时使用无缓存构建：

```powershell
docker compose --progress plain --env-file .env -f docker\compose.yaml build --no-cache
docker compose --env-file .env -f docker\compose.yaml up -d --force-recreate
```

如果端口、服务依赖或 Compose 配置结构变化较大，应先正常 `down` 再启动：

```powershell
docker compose --env-file .env -f docker\compose.yaml down
docker compose --env-file .env -f docker\compose.yaml up -d --force-recreate
```

不要加 `-v`，否则会删除数据库和其他持久化卷。

#### 原生 Docker

无缓存重建两个镜像：

```powershell
docker build --no-cache -f docker/Dockerfile.backend -t noviterra-project:local .
docker build --no-cache -f docker/Dockerfile.frontend -t noviterra-frontend:local .
```

删除旧项目容器，但保留数据卷和 `static/`：

```powershell
docker ps -aq --filter "name=^/noviterra-" | ForEach-Object { docker rm -f $_ }
```

然后重新执行 4.2.3 至 4.2.5 节的启动命令。命名卷没有被删除，MySQL、Redis、etcd 和 Qdrant 数据会继续保留。

## 8. 首次使用

1. 打开 `http://127.0.0.1:8080`；
2. 使用超级管理员账号登录；
3. 进入“站点助手”；
4. 配置模型 BaseURL、API Key、模型名称和 Embedding Model；
5. 根据需要重建知识库；
6. 使用超级管理员开关开启 Agent；
7. 发起对话并确认来源展示正常。

模型 API Key 会以加密形式保存在 MySQL，不会以明文写入 Docker 镜像。

## 9. 数据持久化

Compose 使用以下命名卷：

| Compose 卷 | 原生 Docker 卷 | 内容 |
| --- | --- | --- |
| `noviterra_mysql-data` | `noviterra-mysql-data` | MySQL 数据 |
| `noviterra_redis-data` | `noviterra-redis-data` | Redis AOF |
| `noviterra_etcd-data` | `noviterra-etcd-data` | etcd 注册数据 |
| `noviterra_qdrant-data` | `noviterra-qdrant-data` | Qdrant 向量集合 |

Compose 的卷名带有项目前缀 `noviterra_`。原生 Docker 命令使用 4.2.2 节手动创建的 `noviterra-*` 卷名。

文章封面、正文图片、用户头像、友链 Logo 和站点背景使用仓库中的 `static/` 目录。`userapi`、`articleapi`、`siteapi`、`fileapi`、`filerpc` 和 `frontend` 都挂载该目录。上传由 `fileapi` 写入，删除由 `filerpc` 执行。

查看卷：

```powershell
docker volume ls
```

## 10. 清空全部部署数据

以下操作会永久删除 MySQL、Redis、etcd 和 Qdrant 数据，仅在明确需要全新环境时执行。

### Compose

```powershell
docker compose --env-file .env -f docker\compose.yaml down -v
```

### 原生 Docker

```powershell
docker ps -aq --filter "name=^/noviterra-" | ForEach-Object { docker rm -f $_ }
docker volume rm noviterra-mysql-data noviterra-redis-data noviterra-etcd-data noviterra-qdrant-data
```

这些命令不会删除仓库中的 `static/`。如果需要清空上传文件，应自行确认后手动处理该目录。

## 11. 代理问题

如果构建出现：

```text
failed to fetch anonymous token
auth.docker.io
```

这是 Docker 拉取基础镜像的网络问题，不是项目代码问题。

如果 Windows 代理端口是 `7897`：

1. 打开 Docker Desktop → Settings → Resources → Proxies；
2. Docker Desktop proxies 设置为 `http://host.docker.internal:7897`；
3. Container proxies 设置为相同地址；
4. 代理软件开启 `Allow LAN`；
5. 点击 `Apply & restart`。

先单独测试：

```powershell
docker pull alpine:3.22
```

只有该命令成功后再构建项目。如果仍失败，可启用代理软件的 TUN/虚拟网卡模式，或配置可信的 Docker 镜像加速器。

## 12. 端口占用

默认占用：

```text
8080   前端
8081   Adminer 数据库面板（默认监听 0.0.0.0）
8082   Redis Commander（默认监听 0.0.0.0）
13306  Docker MySQL（仅 127.0.0.1）
16379  Docker Redis（仅 127.0.0.1）
6333   Qdrant REST API 与面板（默认监听 0.0.0.0）
```

如端口被占用，可编辑 `docker/compose.yaml`：

```yaml
frontend:
  ports:
    - "8081:80"

qdrant:
  ports:
    - "127.0.0.1:6334:6333"
```

修改后重新创建受影响的 Compose 容器：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --force-recreate
```

原生 Docker 需要删除并重新执行对应 `docker run` 命令，修改 `-p` 参数。

## 13. 常见排查命令

Compose：

```powershell
docker compose --env-file .env -f docker\compose.yaml ps
docker compose --env-file .env -f docker\compose.yaml logs --tail=200
```

原生 Docker：

```powershell
docker ps --filter "name=^/noviterra-"
docker logs --tail=200 noviterra-frontend
docker images
docker volume ls
docker network ls
```

进入 MySQL：

```powershell
docker compose --env-file .env -f docker\compose.yaml exec mysql sh
```

原生 Docker：

```powershell
docker exec -it noviterra-mysql sh
```

或使用宿主机 MySQL 客户端：

```powershell
mysql --host=127.0.0.1 --port=13306 --user=root --password
```

连接参数：

```text
主机：127.0.0.1
端口：13306
数据库：.env 中的 NOVITERRA_MYSQL_DATABASE
用户名：.env 中的 NOVITERRA_MYSQL_USER
密码：.env 中的 NOVITERRA_MYSQL_PASSWORD
```

进入后端容器：

```powershell
docker compose --env-file .env -f docker\compose.yaml exec agentrpc sh
```

原生 Docker：

```powershell
docker exec -it noviterra-agentrpc sh
```

## 14. 生产部署注意事项

- 不要使用仓库中的示例密码和令牌；
- 不要提交 `.env`；
- 公网部署时在前端前面配置 HTTPS 反向代理；
- Adminer、Redis Commander 和 Qdrant 面板默认未启用额外登录鉴权，开放公网时必须通过安全组只允许自己的 IP 访问；
- 不使用管理面板时设置 `NOVITERRA_ADMIN_BIND_ADDR=127.0.0.1`，或直接通过 SSH 隧道访问；
- MySQL、Redis、etcd 和 RPC 端口不要直接暴露公网；
- 为 Redis 和 Qdrant 配置认证；
- 为 etcd 配置 TLS 或限制在内部网络；
- 定期备份 MySQL、Qdrant 和 `static/`；
- 固定 Docker 镜像版本，不建议长期使用 `latest`；
- 为 Agent 模型配置可用的 Embedding Model；
- 监控 Agent、Qdrant、MySQL 和索引失败日志。
