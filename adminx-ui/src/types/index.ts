// API 类型定义

// 通用响应结构
export interface ApiResponse<T = any> {
  code: number
  msg: string
  data: T
}

// 分页响应
export interface PaginatedResponse<T> {
  count: number
  next: string | null
  previous: string | null
  results: T[]
}

// 用户相关
export interface User {
  id: string
  username: string
  email: string
  phone: string
  avatar: string
  desc?: string
  is_active: boolean
  is_superuser?: boolean
  is_online?: boolean
  last_activity?: string | null
  roles: string[]
  role_names: string[]
  // 与 roles 一一对应的展示名（后端把角色中文名与标识分开）
  role_labels: string[]
  home_page?: string
  date_joined: string
  last_login: string | null
}

export interface LoginRequest {
  username: string
  password: string
  captcha_id?: string
  captcha_text?: string
}

export interface LoginResponse {
  access: string
  refresh: string
  user: User
}

export interface UserInfo {
  user: User
  permissions: string[]
  menus: Menu[]
}

// 角色相关
export interface Role {
  id: string
  name: string
  // 界面展示名（中文），为空时前端回退显示 name
  display_name: string
  desc: string
  is_active: boolean
  is_system?: boolean
  permissions: string[]
  business_permissions: string[]
  // 后端返回的是菜单对象数组（非 code 字符串），列表页用它算数量，编辑时映射成 code 回显
  menus: Menu[]
  created_at: string
  updated_at: string
}

// 权限相关
export interface Permission {
  id: number
  name: string
  codename: string
  content_type: number
  content_type_name: string
  app_label: string
}

export interface BusinessPermission {
  id: string
  app_label: string
  codename: string
  name: string
  desc: string
  created_at: string
}

export interface BusinessCommand {
  id: string
  app_label: string
  name: string
  icon: string
  menu_path: string
  allowed_paths: string
  description: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface FileRecord {
  id: string
  original_name: string
  size: number
  mime_type: string
  storage_backend: string
  storage_path: string
  // 鉴权下载地址（需带 JWT 访问，不能直接当 <img src>/<a href> 用）
  url: string
  uploaded_by: string
  created_at: string
}

// 菜单相关
export interface Menu {
  id: number
  code: string
  name: string
  icon: string
  path: string
  component: string
  permission_code: string
  menu_type: 'menu' | 'button' | 'iframe'
  is_active: boolean
  is_visible: boolean
  sort_order: number
  depth: number
  // 真实父子关系（后端字段名 parent_id）。老数据可能为空，此时前端才退回 path 前缀推断。
  parent_id: number | null
  children?: Menu[]
  allowed_paths: string[]
  created_at: string
  updated_at: string
}

// 配置相关
export interface Config {
  id: number
  key: string
  value: string
  value_type: 'string' | 'int' | 'bool' | 'json' | 'options'
  is_encrypted: boolean
  desc: string
  group: string
  is_active: boolean
  display_value: string | any[]
  options: unknown
  created_at: string
  updated_at: string
}

// 字典配置导入导出文件（与后端 config_transfer 对齐）
export interface ConfigExportFile {
  kind: string
  version: number
  exported_at: string
  items: Array<{
    key: string
    value: string
    value_type: Config['value_type']
    group: string
    desc: string
    is_active: boolean
  }>
}

export interface ConfigImportResult {
  created: number
  updated: number
}

// 主题设置导入导出文件（与后端 theme_service 对齐）
export interface ThemeExportFile {
  kind: string
  version: number
  exported_at: string
  theme: ThemeConfig
}

// 集群节点相关
export interface ClusterNode {
  id: string
  name: string
  host: string
  port: number
  role: 'master' | 'slave'
  status: 'online' | 'offline' | 'maintenance'
  version: string
  last_heartbeat: string | null
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface ClusterOverview {
  total: number
  online: number
  offline: number
  nodes: ClusterNode[]
}

// 系统资源监控
export interface SystemResources {
  cpu: {
    percent: number
    count: number
  }
  memory: {
    total: number
    available: number
    percent: number
    used: number
    free: number
  }
  disk: Array<{
    device: string
    mountpoint: string
    fstype: string
    total: number
    used: number
    free: number
    percent: number
  }>
  disk_io: {
    read_count: number
    write_count: number
    read_bytes: number
    write_bytes: number
    read_time: number
    write_time: number
  }
  network_io: {
    bytes_sent: number
    bytes_recv: number
    packets_sent: number
    packets_recv: number
    errin: number
    errout: number
    dropin: number
    dropout: number
  }
  load_avg: number[] | null
  timestamp: number
}

export interface MonitorHistoryPoint {
  timestamp: number
  // 空桶（该时段没有采样）为 null：图上应断开而不是画成 0
  cpu_percent: number | null
  memory_percent: number | null
  disk_percent: number | null
  disk_read_mbps: number | null
  disk_write_mbps: number | null
}

export interface SystemResourceHistory {
  range: string
  interval: string
  from: number
  to: number
  points: MonitorHistoryPoint[]
}

export interface NetstatInfo {
  LISTEN: number
  ESTABLISHED: number
  TIME_WAIT: number
  CLOSE_WAIT: number
  OTHER: number
}

// 定时任务相关
export interface ScheduleJob {
  id: string
  name: string
  command_type: 'python' | 'shell'
  handler: string
  command: string
  trigger_type: 'cron' | 'interval' | 'date'
  trigger_config: string
  args: string
  kwargs: string
  is_active: boolean
  last_run: { status: string; result: string; started_at: string; finished_at: string } | null
  created_at: string
  updated_at: string
}

export interface JobLog {
  id: string
  job: string
  job_name: string
  status: 'running' | 'success' | 'failed'
  result: string
  started_at: string
  finished_at: string | null
}

// 通知
export interface Notification {
  id: string
  title: string
  content: string
  notification_type: 'info' | 'success' | 'warning' | 'error'
  is_read: boolean
  created_at: string
}

// Webhook 配置（后端只回传是否已配置签名密钥，不回传密钥本身）
export interface WebhookConfig {
  id: string
  name: string
  url: string
  has_secret: boolean
  events: string
  is_active: boolean
  created_at: string
  updated_at: string
}

// Webhook 测试发送结果。后端如实回传投递结果，前端据此区分“发出去了”与“对方拒收/不可达”
export interface WebhookTestResult {
  ok: boolean
  status_code: number
  message: string
}

// Webhook 发送日志
export interface WebhookLog {
  id: string
  webhook: string
  webhook_name: string
  notification: string | null
  status: 'success' | 'failed'
  response_status: number | null
  response_body: string
  error_message: string
  created_at: string
}

// 审计日志
export interface AuditLog {
  id: string
  operator: string
  object_repr: string
  model_name: string
  action: string
  diff_summary: string
  operator_ip: string
  object_id: string
  old_values: Record<string, unknown> | null
  new_values: Record<string, unknown> | null
  created_at: string
}

// 登录日志
export interface LoginLog {
  id: string
  user: string | null
  username: string
  ip: string | null
  user_agent: string
  success: boolean
  message: string
  created_at: string
}

// 验证码
export interface CaptchaResponse {
  captcha_id: string
  // data:image/png;base64,... 完整 data URI
  image: string
}

// 侧边栏/导航菜单项（由 Menu 转换而来）
export interface SidebarItem {
  key: string
  title: string
  icon?: string
  menu_type?: 'menu' | 'button' | 'iframe'
  url?: string          // 外部菜单的实际 URL，key 此时为 menu.code
  children?: SidebarItem[]
}

// 主题配置
export interface ThemeConfig {
  primaryColor: string
  isDark: boolean
  layout: 'side' | 'top' | 'mix'
  collapsed: boolean
  showLogo: boolean
  showBreadcrumb: boolean
  showTabs: boolean
  showFooter: boolean
  showVersion: boolean
  borderRadius: number
  fontSize: number
  /** 顶栏（一级导航那一行）高度，px */
  navHeight: number
  /** 页头高度，px：面包屑 + 配置中心/通知/账号所在的那一行 */
  headerHeight: number
  /** 顶栏（一级导航那一行）底色 */
  navTopBgColor: string
  /** 侧栏底色（可与顶栏不同） */
  navSideBgColor: string
  /** 导航菜单文字大小，px */
  navTextSize: number
  /** 导航文字/边框颜色是否按底色亮度自动取（为 true 时忽略 navTextColor） */
  navTextAuto: boolean
  /** 导航文字颜色（navTextAuto 为 false 时生效） */
  navTextColor: string
}

// 业务组件
export interface ServiceComponent {
  id: string
  app_label: string
  name: string
  version: string
  host: string
  description: string
  last_heartbeat: string | null
  status: 'online' | 'offline'
  upgrade_version: string
  upgrade_url: string
  upgrade_checksum: string
  uninstall_pending: boolean
  extra_info: Record<string, any>
  registered_at: string
  updated_at: string
}

// 系统组件（DB/Redis/调度器）
export interface SystemComponentItem {
  key: string
  name: string
  type: 'system'
  status: 'ok' | 'error' | 'offline'
  backend?: string
  message: string
}

export interface SystemComponentsData {
  platform: {
    runtime_version: string
    os: string
  }
  components: SystemComponentItem[]
}
