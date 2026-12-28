# AdminX 容器部署

命令从仓库根目录执行。镜像部署主站与 Go 后端，不包含演示业务服务。需要单独接入时使用[业务服务配置模板](../business-service/.env.example)和[接入说明](../business-service/README.md)，不要把主站的 `.env` 传给业务服务。单机选择 Compose；有托管 PostgreSQL、Redis 和存储类的集群选择 Kubernetes。默认只开放 Web，不公开数据库、缓存、调度器或原始 API。

| 场景 | 入口 | 数据与权限边界 |
| --- | --- | --- |
| Docker / 自有编排 | [多阶段构建](../Dockerfile)、[容器配置](config.yaml)、[Nginx](nginx.conf) | API 用 UID 10001；Web 用 UID 101；除 `/tmp`、API 的 `/app/media` 外根文件系统只读 |
| 单机 | [compose.yaml](../compose.yaml) | 回环地址 8080；PostgreSQL 16、Redis 7.4、媒体卷；调度器按需启用 |
| Kubernetes | [资源目录](k8s/) | 外部数据库和缓存；独立初始化 Job；双 Web、单 API + RWO 卷；可选调度器、Ingress |

## 1. Docker 镜像

使用 Linux 容器和 BuildKit，从根目录构建两个目标。`web` 是最后一个阶段，构建后端必须指定 `--target api`。镜像中包含生产配置，不复制本地主配置、`.env`、数据库、上传文件或 `node_modules`。

```bash
docker build --target api -t adminx-api:local .
docker build --target web -t adminx-web:local .
docker run --rm adminx-api:local server --help
```

自有编排需提供下表中的运行时变量及独立、受限的数据库账号。后端启动时会迁移表，账号需要应用库内的建表和变更权限，不需要 PostgreSQL 超管权限。使用 `postgres://` 或 `redis://` 时对密码中的保留字符进行 URL 编码；公网或跨主机链路用 `sslmode=verify-full`、`rediss://` 并正确配置受信 CA。

| 变量 | 配置规则 |
| --- | --- |
| `DJA_DATABASE_DSN`、`DJA_REDIS_URL` | 数据库与缓存连接串；API 与调度器共用，隔离不同环境 |
| `DJA_JWT_SECRET` | 独立高熵随机值；所有实例一致，变更会使已有会话失效 |
| `DJA_SECURITY_AES_KEY` | 32 字节随机数的标准 Base64；单独加密备份。更换前先迁移已加密的数据 |
| `DJA_SECURITY_COMPONENT_SECRET` | 组件注册及心跳共享密钥，不能与 JWT 密钥复用 |
| `DJA_SECURITY_CORS_ALLOWED_ORIGINS`、`DJA_SECURITY_WS_ALLOWED_ORIGINS` | 浏览器地址栏中的源，含协议及非默认端口，不含 `/adminx` 和末尾斜杠 |
| `TZ` | API 和调度器保持一致。例：`Asia/Shanghai`。尤其影响不带时区的一次性任务 |

以下示例假设 `deploy/private/runtime.env` 已由运维创建，包含上表变量；数据库与缓存已就绪。不要把 Compose 的 `.env` 直接当作 `runtime.env`：前者未组装连接串且包含高权限口令。首次初始化另备仅含 `DJA_DATABASE_DSN` 与 `DJA_JWT_SECRET` 的 `init.env`，以及 UID 10001 可读的单行 `password` 文件。不要把口令直接放入命令行或镜像。

```bash
docker network create adminx-net
docker volume create adminx-media
docker run --rm --network adminx-net --env-file deploy/private/init.env \
  --mount type=bind,src="$PWD/deploy/private/password",dst=/run/password,readonly \
  adminx-api:local init-data --password-file /run/password

docker run -d --name api --network adminx-net --restart unless-stopped \
  --env-file deploy/private/runtime.env --read-only --tmpfs /tmp:mode=1777,size=64m \
  --cap-drop ALL --security-opt no-new-privileges --mount source=adminx-media,target=/app/media \
  adminx-api:local
docker run -d --name adminx-web --network adminx-net --restart unless-stopped \
  -p 127.0.0.1:8080:8080 --read-only --tmpfs /tmp:mode=1777,size=64m \
  --cap-drop ALL --security-opt no-new-privileges adminx-web:local
```

Web 通过网络内的 `api:8000` 转发，先启动 API。独立 Docker 重建 API 后需重新加载或重启 Web，使 Nginx 重新解析地址。生产镜像推送到私有仓库，使用每次发布唯一的版本或摘要；定期更新并锁定基础镜像摘要，构建时做依赖和镜像扫描。不要挂载宿主 Docker 套接字、宿主根目录或使用特权模式。

### 静态资源与代理

- `web` 构建阶段在全新 `dist` 中运行 [precompress.mjs](precompress.mjs)，为大于等于 1 KiB 且压缩能节省空间的文本和 WASM 生成同名 `.gz`。保留原文件，不压缩 JPEG、ZIP 等已压缩内容。自建部署也应在干净构建目录上运行脚本，避免旧副本残留。
- [nginx.conf](nginx.conf) 面向带 `http_gzip_static_module` 的 Nginx 1.30。支持 gzip 的客户端优先命中预压缩文件，缺副本时动态压缩，其他客户端取原文件；`Vary: Accept-Encoding` 避免中间缓存混用版本。指纹资源一年缓存，HTML 与 SPA 深链每次重新验证，丢失的资源直接 404。
- `/adminx/api/` 与 `/adminx/ws/` 都不压缩、不缓存，保留原 URI、查询参数和请求体。上游连接超时 5s，普通请求读超时 125s、WS 读超时 3600s。上传为流式，Nginx 上限 105 MiB 包括 multipart 开销，应用仍限制 100 MiB。外层反向代理也应沿用以上策略并支持 Upgrade。HTTPS 与 HSTS 在真正终止 TLS 的代理配置，不给本机 HTTP 强加 HSTS。

## 2. Docker Compose 单机

需要 Compose 插件 v2.30+ 和 Python 3.9+。默认密钥只写入新建的根目录 `.env`，脚本不输出内容，不覆盖已有文件。Linux 权限设为 0600；Windows 另检查 ACL。`.env` 仅适用于受信单机，Docker 管理员能读取运行环境。不要粘贴 `docker compose config` 的完整输出。

```bash
python deploy/init-env.py
docker compose --profile bootstrap --profile scheduler config --quiet
docker compose build api web
docker compose run --rm init
docker compose up -d --wait
docker compose ps
curl -fsS http://localhost:8080/adminx/api/v1/common/health/
```

- 使用 `http://localhost:8080/adminx/`，账号 `admin`，首次密码在 `.env` 的 `ADMINX_INIT_PASSWORD`。首次登录立即修改。`init` 只通过临时文件读取初始密码，不在日志中打印；不会改已有管理员的密码。**重跑会同步内置菜单和权限定义**，不作为常规启动步骤。
- 配置键见 [根目录 .env.example](../.env.example)，不要用空白示例覆盖现有 `.env`。首次使用非默认端口可运行 `python deploy/init-env.py --port 9080`，自动匹配 `http://localhost:9080`；外部入口可另加 `--origin https://admin.example.com`。已有环境改 `ADMINX_PORT` 时同时修改 `ADMINX_ORIGIN`。通过外部 HTTPS 反向代理访问时填实际源，例如 `https://admin.example.com`；保留回环绑定，由宿主代理转发请求并支持 WebSocket。访问 `127.0.0.1` 与 `localhost` 是不同源。
- `postgres-init.sql` 仅在新数据卷执行，`POSTGRES_PASSWORD` 供数据库管理，`ADMINX_DB_PASSWORD` 供应用。只编辑 `.env` 不会修改已有数据库口令。旧库请先建好应用角色并转移现有对象权限。Compose 内部数据库连接为隔离网络内的明文传输，不适用于跨主机生产网络。
- 需要调度时执行 `docker compose --profile scheduler up -d --wait`；停用执行 `docker compose --profile scheduler stop scheduler`。它是同一镜像的 `server --scheduler`，不要再给 API 加该参数。仅在 Redis 正常、任务来源受信时启用。Shell 任务具有服务进程权限，容器不是任务沙箱；只允许可信超管配置，并限制出站访问。
- `docker compose --profile scheduler down` 保留卷。**不要加 `-v`**。数据库、Redis AOF 和上传文件分别使用 `pgdata`、`redisdata`、`media`，固定项目名 `adminx`；同机多套环境须指定不同 `-p`、端口和密钥。

### 单机容量与运行参数

| 参数 | 缺省 | 说明 |
| --- | --- | --- |
| `ADMINX_API_MEMORY`、`ADMINX_WEB_MEMORY` | 512m、128m | API、初始化、调度器各自的限制；Web 单独限制 |
| `ADMINX_POSTGRES_MEMORY`、`ADMINX_REDIS_MEMORY` | 1g、512m | 根据宿主机容量和负载调整，数据库共享内存为 128 MiB |
| `ADMINX_REDIS_MAXMEMORY` | 256mb | Redis 拒绝超额写入而不驱逐已有键；需预留 AOF 重写、内存碎片空间并设置容量告警 |
| `ADMINX_DB_MAX_OPEN`、`ADMINX_DB_MAX_IDLE` | 20、5 | 每进程数据库池上限，空闲数不应超过打开数 |
| `ADMINX_TZ`、`ADMINX_LOCK_TTL_SEC` | Asia/Shanghai、30 | 本地任务时区及锁时长，锁小于 10 秒时回退到 30 秒 |
| `ADMINX_LOG_LEVEL` | info | 应用日志级别；Compose 的 local 日志驱动每服务最多保留 5 个 10 MiB 文件，集中采集环境请改为平台支持的驱动 |

## 3. Kubernetes

示例为稳定版 API，按 Kubernetes 1.34 规范检查。准备独立命名空间、默认动态存储类、支持 NetworkPolicy 的 CNI、可从集群访问的 PostgreSQL 与 Redis。先核对当前上下文和目标命名空间，以下是运维操作示例，不要直接对生产执行整目录 `apply`。

1. 构建并推送双镜像。复制 `deploy/k8s/` 到自己的发布目录，将 **所有** `registry.example.com/...:1.0.0` 替换为实际版本，按需加 `imagePullSecrets`。把 `api.yaml` 的两个源及 `ingress.yaml` 的域名换成真实外部地址。示例命令假设已替换当前清单。无默认存储类时给 PVC 指定 `storageClassName`。检查存储驱动能为 UID/GID 10001 提供写权限。
2. 建立 Secret，建议通过企业密钥服务同步。手工方式如下：`deploy/private/k8s.env` 只写上表前五个敏感变量（两条连接串、JWT、AES、组件密钥），每行 `KEY=value`，不加引号；`password` 仅含随机初始口令。不要把实际 Secret YAML 提交入库；限制读取 Secret 的 RBAC，并启用集群静态加密。

```bash
kubectl config current-context
kubectl create namespace adminx
kubectl -n adminx create secret generic adminx-runtime --from-env-file=deploy/private/k8s.env
kubectl -n adminx create secret generic adminx-bootstrap --from-file=password=deploy/private/password
kubectl -n adminx apply --dry-run=server -f deploy/k8s/
```

3. 只在首次建库或审核过的种子升级时运行 [初始化 Job](k8s/init.yaml)。失败先查看 `kubectl -n adminx logs job/adminx-init`；修正问题后确认旧 Job 已结束再重新创建。初始化成功、确认管理员可登录后移除 `adminx-bootstrap` Secret。Job 完成一小时后由 TTL 清理。

```bash
kubectl -n adminx apply -f deploy/k8s/init.yaml
kubectl -n adminx wait --for=condition=complete job/adminx-init --timeout=300s
```

4. **上步成功后**，依次发布 API 和 Web。API 名称固定为 `api`，与 Nginx 上游一致；不对外发布 8000。可用端口转发检查静态页及健康接口；通过端口转发登录前，要把两个源设置成实际访问的本地源。

```bash
kubectl -n adminx apply -f deploy/k8s/api.yaml
kubectl -n adminx rollout status deployment/adminx-api --timeout=300s
kubectl -n adminx apply -f deploy/k8s/web.yaml
kubectl -n adminx rollout status deployment/adminx-web --timeout=180s
kubectl -n adminx port-forward svc/adminx-web 8080:8080
```

5. 选配入口：模板内 `nginx.ingress.kubernetes.io/*` 注解仅用于已有的社区 ingress-nginx 兼容环境，不是通用 K8s 设置。新集群优先采用维护中的 Gateway 或 Ingress 实现，迁移到控制器支持的原生策略，不能只改类名。先确认集群中受支持的控制器，将 `ingressClassName` 改为实际名称，预先签发同命名空间 `adminx-tls` 证书，指向 Web 的 **8080**，保留 `/adminx`，启用 HTTPS 跳转与 WebSocket。按所用控制器设置至少 105 MiB 请求体、关闭上传缓冲并延长 WS 空闲超时。再执行 `kubectl -n adminx apply -f deploy/k8s/ingress.yaml`。没有控制器时只部署 Service，接入现有 Gateway。
6. 选配调度器：确认 Redis 正常后执行 `kubectl -n adminx apply -f deploy/k8s/scheduler.yaml`。它有独立网络策略、无 Service、不挂载文件卷。检查后台组件心跳与任务日志，不要以 Pod 存活代替任务执行成功。对调度器再按实际目标限制出口。Web 只需访问 API 与 DNS；API 入口已限定同命名空间的 Web Pod。若已有默认拒绝策略，需要显式允许入口控制器到 Web、DNS、数据库、Redis 和业务回调。

Web 默认尽量跨节点分布，滚动更新至少就绪 5 秒；PodDisruptionBudget 允许自愿驱逐时至少留下 1 个 Web 实例，不保证节点故障下的可用性。API 的默认 RWO 单实例没有强制 PDB，以免阻塞维护。Web 退出预留 35 秒（含 5 秒摘流和最多 25 秒 Nginx 排空）。

## 4. 验收、扩容、备份与回滚

在已部署环境验证（Python 标准库，无需登录）。脚本读取 HTML、入口 JS、深链、故意不存在的资源和公开健康接口，不提交业务数据：

```bash
docker compose exec web nginx -t
python deploy/check-web.py http://localhost:8080
# 有 HTTPS 入口时再从外部验证一次，检查是否被网关二次改写
python deploy/check-web.py https://admin.example.com
```

脚本要求入口 JS 在 `identity` 和 `gzip` 两种请求下解压后完全一致，检查缓存头、深链回退、丢失资源 404 及 `data.db=up`。`vite preview` 不使用这里的 Nginx 配置，不能替代容器入口验收。

- **上线验收**：`GET /adminx/api/v1/common/ping/` 只检查进程；`GET /adminx/api/v1/common/health/` 的 HTTP 200 不保证数据库可用，必须确认 `data.db` 为 `up`。镜像及 K8s API 就绪检查已区分两者。Redis 不在该结果中，另监控连接、内存、逐出与持久化状态；启动时 Redis 不可用会降级，修复后检查并重启受影响实例。再实测登录、刷新深链接、上传下载、重启后下载和 `/adminx/ws/log/` 升级。
- **代理与真实地址**：Nginx 覆写客户端转发头，不信任外来 XFF。Compose 中 API 只供私网 Web 调用；多层代理或 K8s 默认只能取得上一跳地址，会影响按 IP 限流。需真实 IP 时在入口清洗请求头，只信任已知代理网段，配套限制直连，再评估开启后端信任代理；不要直接信任任意请求头。
- **容量**：默认 API 为单副本 `Recreate`，更新有短暂中断。需要多副本，先提供跨节点共享的 RWX 存储并迁移文件，统一 JWT/AES 与 Redis，串行完成数据库迁移，再切滚动发布并配置反亲和与中断预算。总连接上限按 `(API 副本 + 调度器副本 + 滚动余量) × 每实例连接池` 估算，保留管理连接。静态资源滚动升级需保留旧哈希文件，或蓝绿切换配合版本化 CDN，避免老页面按需加载失败。
- **备份**：暂停写入后做 PostgreSQL 一致性备份、媒体卷快照，并单独加密保管 AES 等密钥。按安全策略备份 Redis AOF，避免恢复过期会话状态。定期在隔离环境演练恢复，验证文件与加密配置都可读取。不要只备份容器镜像。
- **升级**：记录旧镜像摘要、配置版本、数据备份和迁移兼容性。Compose 保持项目名和原 `.env`，新版本使用不同 `ADMINX_TAG`，先构建再 `up -d --wait`，需要调度器时保持同一 profile。K8s 的环境变量不会因 Secret / ConfigMap 更新而自动刷新，修改后滚动重启对应 Deployment。不要把初始化 Job 放进每次滚动的生命周期。
- **回滚**：表结构向后兼容时，Compose 切回旧标签执行 `docker compose up -d --no-build --wait`，K8s 用 `kubectl -n adminx rollout undo deployment/adminx-api` 和 `deployment/adminx-web`，同步回退调度器及外部配置。若迁移不兼容，停写并按已演练的恢复方案同时恢复数据库、媒体和对应密钥；仅回退镜像不能回退数据。
