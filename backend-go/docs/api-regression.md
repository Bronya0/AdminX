# Go 后端接口回归清单

109 条已注册路由：108 条 HTTP，1 条 WebSocket。以下每行均来自成功的回归请求，按方法和路径去重。

在 `backend-go` 下执行 `go test ./cmd/server -run '^TestRegisteredRoutes$' -count=1 -v` 可复验。测试直接比较生产 Gin 注册表与实际请求命中的路由，漏测即失败。

- 使用临时 SQLite、临时文件目录和独立账号，复用生产装配与中间件。JSON 传输状态为 200，表中结果为业务状态；下载为 HTTP 200，WS 为 101。
- 通用优化：直连禁止共享缓存、日志记录真实业务结果和路由。公共处理与成功路径表示确认公共行为和返回结果，不代表该接口单独改了算法或覆盖了全部分支。
- 查询预算针对本地测试超管：13 个列表越界时各 1 次认证读取 + 1 次业务计数；同一分钟采样窗口内仪表盘 1 次认证读取 + 3 次业务查询。首次或到期时另需查最近采样、按需写样本。
- 未连接外部 Redis、PostgreSQL 或真实 Webhook；任务运行使用内置样例，不执行 shell。未进行生产容量或长连接压测。

## 账号与权限（24）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| POST | `/adminx/api/v1/accounts/introspect/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/accounts/login-logs/` | 200 | 按失败筛选并核对返回结果；分页及越界空数组、查询次数 |
| POST | `/adminx/api/v1/accounts/login/` | 200 | 登录并使用返回结果刷新 |
| POST | `/adminx/api/v1/accounts/logout/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/accounts/refresh/` | 200 | 轮换后实际请求后台 |
| GET | `/adminx/api/v1/accounts/roles/` | 200 | 分页及越界空数组、查询次数 |
| POST | `/adminx/api/v1/accounts/roles/` | 201 | 停用角色创建、回读 |
| DELETE | `/adminx/api/v1/accounts/roles/:id/` | 204 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/accounts/roles/:id/` | 200 | 公共处理与成功路径 |
| PATCH | `/adminx/api/v1/accounts/roles/:id/` | 200 | 公共处理与成功路径 |
| PUT | `/adminx/api/v1/accounts/roles/:id/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/accounts/roles/accessible_menus/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/accounts/roles/all/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/accounts/roles/menu_tree/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/accounts/users/` | 200 | 分页及越界空数组、查询次数 |
| POST | `/adminx/api/v1/accounts/users/` | 201 | 停用用户创建、回读 |
| DELETE | `/adminx/api/v1/accounts/users/:id/` | 204 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/accounts/users/:id/` | 200 | 公共处理与成功路径 |
| PATCH | `/adminx/api/v1/accounts/users/:id/` | 200 | 公共处理与成功路径 |
| PUT | `/adminx/api/v1/accounts/users/:id/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/accounts/users/:id/logout/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/accounts/users/me/` | 200 | 公共处理与成功路径 |
| PATCH | `/adminx/api/v1/accounts/users/me/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/accounts/users/roles/` | 200 | 公共处理与成功路径 |

## 操作审计（2）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/audit/` | 200 | 分页及越界空数组、查询次数 |
| GET | `/adminx/api/v1/audit/:id/` | 200 | 公共处理与成功路径 |

## 验证码（2）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/captcha/captcha/` | 200 | 确认返回 PNG 数据地址 |
| POST | `/adminx/api/v1/captcha/captcha/verify/` | 200 | 验证临时库中专用样例 |

## 节点与组件（18）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/cluster/components/` | 200 | 分页及越界空数组、查询次数 |
| DELETE | `/adminx/api/v1/cluster/components/:id/` | 204 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/cluster/components/:id/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/cluster/components/:id/cancel_uninstall/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/cluster/components/:id/cancel_upgrade/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/cluster/components/:id/confirm_upgrade/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/cluster/components/:id/set_uninstall/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/cluster/components/:id/set_upgrade/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/cluster/components/heartbeat/` | 200 | 核对升级与卸载指令 |
| POST | `/adminx/api/v1/cluster/components/register/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/cluster/components/unregister/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/cluster/nodes/` | 200 | 分页及越界空数组、查询次数 |
| POST | `/adminx/api/v1/cluster/nodes/` | 201 | 停用节点创建、回读 |
| DELETE | `/adminx/api/v1/cluster/nodes/:id/` | 204 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/cluster/nodes/:id/` | 200 | 公共处理与成功路径 |
| PATCH | `/adminx/api/v1/cluster/nodes/:id/` | 200 | 公共处理与成功路径 |
| PUT | `/adminx/api/v1/cluster/nodes/:id/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/cluster/nodes/overview/` | 200 | 公共处理与成功路径 |

## 站点、主题及仪表盘（10）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/common/components/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/common/dashboard/stats/` | 200 | 核对用户、角色、启用菜单数及查询次数 |
| GET | `/adminx/api/v1/common/health/` | 200 | 确认临时数据库可用 |
| GET | `/adminx/api/v1/common/ping/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/common/site-info/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/common/site-info/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/common/theme/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/common/theme/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/common/theme/export/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/common/theme/import/` | 200 | 重新导入本次导出的主题 |

## 配置中心（11）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/config/` | 200 | 分页及越界空数组、查询次数 |
| POST | `/adminx/api/v1/config/` | 201 | 公共处理与成功路径 |
| DELETE | `/adminx/api/v1/config/:id/` | 204 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/config/:id/` | 200 | 公共处理与成功路径 |
| PATCH | `/adminx/api/v1/config/:id/` | 200 | 只改说明，回读确认原值保留 |
| PUT | `/adminx/api/v1/config/:id/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/config/by_group/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/config/export/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/config/get_value/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/config/groups/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/config/import/` | 200 | 重新导入本次导出的配置 |

## 文件中心（4）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/files/records/` | 200 | 分页及越界空数组、查询次数 |
| DELETE | `/adminx/api/v1/files/records/:id/` | 204 | 删除后回查列表 |
| GET | `/adminx/api/v1/files/records/:id/download/` | 200 | 按原始内容比对文件字节 |
| POST | `/adminx/api/v1/files/upload/` | 201 | 临时目录 multipart 上传文本 |

## 任务调度（10）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/jobs/` | 200 | 分页及越界空数组、查询次数 |
| POST | `/adminx/api/v1/jobs/` | 201 | 停用任务创建、回读 |
| DELETE | `/adminx/api/v1/jobs/:id/` | 204 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/jobs/:id/` | 200 | 公共处理与成功路径 |
| PATCH | `/adminx/api/v1/jobs/:id/` | 200 | 公共处理与成功路径 |
| PUT | `/adminx/api/v1/jobs/:id/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/jobs/:id/run_once/` | 200 | 内置样例执行并查询成功日志 |
| GET | `/adminx/api/v1/jobs/logs/` | 200 | 分页及越界空数组、查询次数 |
| POST | `/adminx/api/v1/jobs/reload/` | 200 | 提交重载请求，不启动常驻调度器 |
| GET | `/adminx/api/v1/jobs/status/` | 200 | 公共处理与成功路径 |

## 菜单（8）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/menu/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/menu/` | 201 | 隐藏且停用菜单创建、回读 |
| DELETE | `/adminx/api/v1/menu/:id/` | 204 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/menu/:id/` | 200 | 公共处理与成功路径 |
| PATCH | `/adminx/api/v1/menu/:id/` | 200 | 公共处理与成功路径 |
| PUT | `/adminx/api/v1/menu/:id/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/menu/register/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/menu/user_tree/` | 200 | 公共处理与成功路径 |

## 资源监控（3）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/monitor/netstat/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/monitor/resources/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/monitor/resources/history/` | 200 | 公共处理与成功路径 |

## 通知与 Webhook（11）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/notification/messages/` | 200 | 分页及越界空数组、查询次数 |
| POST | `/adminx/api/v1/notification/messages/:id/mark_read/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/notification/messages/mark_all_read/` | 200 | 回查未读列表 |
| GET | `/adminx/api/v1/notification/messages/unread_count/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/notification/webhook-logs/` | 200 | 分页及越界空数组、查询次数 |
| GET | `/adminx/api/v1/notification/webhooks/` | 200 | 分页及越界空数组、查询次数 |
| POST | `/adminx/api/v1/notification/webhooks/` | 201 | 停用 Webhook 创建、回读 |
| DELETE | `/adminx/api/v1/notification/webhooks/:id/` | 204 | 公共处理与成功路径 |
| PATCH | `/adminx/api/v1/notification/webhooks/:id/` | 200 | 只提交名称 |
| PUT | `/adminx/api/v1/notification/webhooks/:id/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/notification/webhooks/:id/test/` | 200 | 内存接收外发并核对投递日志 |

## 密码策略（5）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/api/v1/policy/change-password-view/` | 200 | 公共处理与成功路径 |
| POST | `/adminx/api/v1/policy/change-password/` | 200 | 公共处理与成功路径 |
| GET | `/adminx/api/v1/policy/policy/` | 200 | 公共处理与成功路径 |
| PATCH | `/adminx/api/v1/policy/policy/` | 200 | 显式写入 0 并回读 |
| PUT | `/adminx/api/v1/policy/policy/` | 200 | 空库首次保存默认策略 |

## WebSocket（1）

| 方法 | 路径 | 结果 | 核对内容 |
|---|---|---:|---|
| GET | `/adminx/ws/log/` | 101 | 本机回环 WebSocket 握手，非日志流长稳测试 |
