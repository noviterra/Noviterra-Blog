# Noviterra Docker 部署

本文档说明如何使用 Docker Desktop 和 Docker Compose 部署 Noviterra。所有 Docker 相关文件均位于当前 `docker/` 目录，项目根目录只保留 Docker 构建上下文需要的 `.dockerignore`。

## 1. 部署架构

Compose 会启动以下容器：

- 7 个 REST API：Identity、User、Article、Comment、Notice、Site、Agent
- 7 个 gRPC RPC：Identity、User、Article、Comment、Notice、Site、Agent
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
| Qdrant 管理面板 | `http://127.0.0.1:6333/dashboard` |

RPC、Redis 和 etcd 只在 Compose 内部网络中访问。MySQL 映射到宿主机回环地址 `127.0.0.1:13306`，用于本机数据库客户端和可视化工具连接，不会暴露到局域网。

## 2. 文件结构

```text
docker/
├── README.md
├── build.bat
├── compose.yaml
├── Dockerfile.backend
├── Dockerfile.frontend
├── nginx.conf
├── start.bat
└── stop.bat
```

构建上下文根目录还需要：

```text
.dockerignore
.env
```

`.dockerignore` 必须留在仓库根目录，这是 Docker 的固定读取规则。

## 3. 前置条件

### 3.1 安装并启动 Docker Desktop

要求：

- Docker Desktop 已启动；
- Docker Engine 正常运行；
- 使用 Linux containers；
- `docker compose` 命令可用。

验证：

```powershell
docker version
docker compose version
docker info
```

### 3.2 准备环境变量

Docker Compose 会读取仓库根目录的 `.env`。

首次部署时：

```powershell
cd D:\GoProject\IT\Noviterra
Copy-Item .env.example .env
```

然后编辑 `.env`，至少替换以下敏感值：

```dotenv
NOVITERRA_MYSQL_PASSWORD=你的数据库密码
NOVITERRA_JWT_ACCESS_SECRET=随机访问令牌密钥
NOVITERRA_JWT_REFRESH_SECRET=随机刷新令牌密钥
NOVITERRA_SERVICE_TOKEN=内部服务令牌
NOVITERRA_SKIP_TOKEN=内部跳过令牌
NOVITERRA_AGENT_SECRET_KEY=模型密钥加密密钥
NOVITERRA_USER_SMTP_PASSWORD=用户服务邮箱密码
NOVITERRA_NOTICE_SMTP_PASSWORD=通知服务邮箱密码
```

不要提交真实 `.env`。

Compose 会自动覆盖容器内部基础设施地址：

```text
NOVITERRA_ETCD_HOST=etcd:2379
NOVITERRA_MYSQL_HOST=mysql
NOVITERRA_REDIS_ADDR=redis:6379
NOVITERRA_QDRANT_HOST=qdrant
```

因此本机运行时使用的 `127.0.0.1` 不会影响容器之间的通信。

## 4. 一键启动

在项目根目录执行：

```powershell
.\docker\start.bat
```

脚本会执行：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d
```

首次部署请先执行 `build.bat`，或直接使用下一节的分步构建命令。`start.bat` 只启动已有镜像，不会在每次启动时访问 Docker Hub。

首次构建会：

1. 下载基础镜像；
2. 编译 14 个 Go 服务；
3. 构建 Vue 前端；
4. 启动 MySQL、Redis、etcd、Qdrant；
5. 启动全部后端服务；
6. 启动 Nginx 前端。

首次构建通常需要 5～20 分钟。

## 5. 分步构建与启动

如果希望先构建、再启动：

```powershell
.\docker\build.bat
```

或者直接使用 Compose：

```powershell
docker compose --progress plain --env-file .env -f docker\compose.yaml build
```

构建完成后启动：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --force-recreate
```

## 6. 验证部署

查看容器状态：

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

验证前端：

```powershell
Invoke-WebRequest http://127.0.0.1:8080/
```

验证 Qdrant：

```powershell
Invoke-RestMethod http://127.0.0.1:6333/collections
```

验证 Agent 状态：

```powershell
Invoke-RestMethod http://127.0.0.1:8080/api/agent/status
```

## 7. 首次使用

1. 打开 `http://127.0.0.1:8080`；
2. 使用超级管理员账号登录；
3. 进入“站点助手”；
4. 配置模型 BaseURL、API Key、模型名称和 Embedding Model；
5. 根据需要重建知识库；
6. 使用超级管理员开关开启 Agent；
7. 发起对话并确认来源展示正常。

模型 API Key 会以加密形式保存在 MySQL，不会以明文写入 Docker 镜像。

## 8. 数据持久化

Compose 使用以下命名卷：

| 卷 | 内容 |
| --- | --- |
| `noviterra_mysql-data` | MySQL 数据 |
| `noviterra_redis-data` | Redis AOF |
| `noviterra_etcd-data` | etcd 注册数据 |
| `noviterra_qdrant-data` | Qdrant 向量集合 |

文章封面和用户头像使用宿主机目录：

```text
./static
```

`userapi`、`articleapi`、`siteapi` 和 `frontend` 都挂载该目录，因此头像、文章封面、友链 Logo 和站点背景在容器重建后仍然保留。

查看卷：

```powershell
docker volume ls
```

## 9. 正常停止

停止并删除容器，但保留数据库、Qdrant 和静态文件：

```powershell
.\docker\stop.bat
```

等价命令：

```powershell
docker compose --env-file .env -f docker\compose.yaml down
```

再次启动：

```powershell
.\docker\start.bat
```

## 10. 清空全部部署数据

以下命令会删除 MySQL、Redis、etcd 和 Qdrant 数据卷：

```powershell
docker compose --env-file .env -f docker\compose.yaml down -v
```

除非明确需要全新环境，否则不要执行。执行后数据库和向量库会全部清空。

## 11. 修改代码后如何更新

### 11.1 仅修改 `.env`

不需要重新构建镜像：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --force-recreate
```

### 11.2 修改 Go、Vue、YAML 或 proto

需要重新构建镜像：

```powershell
docker compose --env-file .env -f docker\compose.yaml up -d --build
```

或者：

```powershell
.\docker\start.bat
```

### 11.3 只更新前端

```powershell
docker compose --env-file .env -f docker\compose.yaml build frontend
docker compose --env-file .env -f docker\compose.yaml up -d --no-deps frontend
```

### 11.4 只更新某个后端服务

当前 14 个 Go 服务共用一个后端镜像。修改共享代码后，建议重建后端镜像并重启全部后端服务：

```powershell
docker compose --env-file .env -f docker\compose.yaml build identityrpc
docker compose --env-file .env -f docker\compose.yaml up -d --no-deps identityrpc identityapi userrpc userapi articlerpc articleapi commentrpc commentapi noticerpc noticeapi siterpc siteapi agentrpc agentapi
```

### 11.5 使用无缓存构建

依赖或构建缓存异常时：

```powershell
docker compose --progress plain --env-file .env -f docker\compose.yaml build --no-cache
```

## 12. Docker Hub 代理问题

如果构建出现：

```text
failed to fetch anonymous token
auth.docker.io
```

这是 Docker 拉取基础镜像的网络问题，不是项目代码问题。

Docker Desktop 常见的内部代理值为：

```text
http.docker.internal:3128
```

这是 Docker Desktop 自己的出口代理，不是 Docker Hub 地址。

如果 Windows 代理端口是 `7897`：

1. Docker Desktop → Settings → Resources → Proxies；
2. Docker Desktop proxies 设置为：

```text
http://host.docker.internal:7897
```

3. Container proxies 也设置为相同地址；
4. 代理软件开启 `Allow LAN`；
5. 点击 `Apply & restart`。

先单独测试：

```powershell
docker pull alpine:3.22
```

只有该命令成功后再构建项目。

如果仍失败，可启用代理软件的 TUN/虚拟网卡模式，或配置可信的 Docker 镜像加速器。

## 13. 端口占用

默认仅占用：

```text
8080   前端
13306  Docker MySQL（仅 127.0.0.1）
6333   Qdrant
```

如果端口被占用，可以编辑 `docker/compose.yaml`：

```yaml
frontend:
  ports:
    - "8081:80"

qdrant:
  ports:
    - "127.0.0.1:6334:6333"
```

调整后重新启动：

```powershell
.\docker\start.bat
```

## 14. 常见排查命令

```powershell
docker compose --env-file .env -f docker\compose.yaml ps
```

```powershell
docker compose --env-file .env -f docker\compose.yaml logs --tail=200
```

```powershell
docker images
docker volume ls
docker network ls
```

进入 MySQL：

```powershell
docker compose --env-file .env -f docker\compose.yaml exec mysql sh
```

或直接使用宿主机 MySQL 客户端：

```powershell
mysql --host=127.0.0.1 --port=13306 --user=root --password noviterra
```

连接参数：

```text
主机：127.0.0.1
端口：13306
数据库：noviterra
用户名：.env 中的 NOVITERRA_MYSQL_USER
密码：.env 中的 NOVITERRA_MYSQL_PASSWORD
```

进入后端容器：

```powershell
docker compose --env-file .env -f docker\compose.yaml exec agentrpc sh
```

## 15. 生产部署注意事项

- 不要使用仓库中的示例密码和令牌；
- 不要提交 `.env`；
- 前面应配置 HTTPS 反向代理；
- MySQL、Redis、etcd、Qdrant 和 RPC 端口不要直接暴露公网；
- 为 Redis 和 Qdrant 配置认证；
- 为 etcd 配置 TLS 或限制在内部网络；
- 定期备份 MySQL、Qdrant 和 `static/`；
- 固定 Docker 镜像版本，不建议长期使用 `latest`；
- 为 Agent 模型配置可用的 Embedding Model，确保真正生成和存储向量；
- 监控 Agent、Qdrant、MySQL 和索引失败日志。
