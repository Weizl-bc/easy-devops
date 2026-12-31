export interface User {
  id: number
  username: string
  created_at: string
  updated_at: string
}

export interface Node {
  id: string
  name: string
  description: string
  mode: 'local' | 'agent' | 'ssh'
  os_type: 'linux' | 'darwin' | 'windows'
  arch: string
  hostname: string
  default_shell: string
  tags: string[]
  agent_token?: string
  ssh_host: string
  ssh_port: number
  ssh_user: string
  ssh_auth_type: 'password' | 'key'
  has_ssh_password: boolean
  has_ssh_private_key: boolean
  has_ssh_passphrase: boolean
  online: boolean
  last_heartbeat: string | null
  agent_version: string
  created_at: string
  updated_at: string
}

export interface NodeUpsertPayload {
  name: string
  description: string
  mode: 'local' | 'agent' | 'ssh'
  os_type: string
  default_shell: string
  tags: string[]
  ssh_host: string
  ssh_port: number
  ssh_user: string
  ssh_auth_type: 'password' | 'key'
  ssh_password?: string
  ssh_private_key?: string
  ssh_passphrase?: string
  clear_ssh_password?: boolean
  clear_ssh_private_key?: boolean
  clear_ssh_passphrase?: boolean
}

export interface JobParam {
  key: string
  label: string
  default_value: string
  required: boolean
  description: string
}

export interface EnvVar {
  key: string
  value: string
  secret: boolean
  has_value?: boolean
}

export interface Job {
  id: string
  name: string
  description: string
  target_node_ids: string[]
  target_tags: string[]
  strategy: 'parallel' | 'serial'
  fail_fast: boolean
  allow_concurrent: boolean
  detached: boolean
  timeout_sec: number
  work_dir: string
  shell_override: string
  script_default: string
  script_linux: string
  script_darwin: string
  script_windows: string
  pre_script_enabled: boolean
  pre_script: string
  params: JobParam[]
  env_vars: EnvVar[]
  webhook_enabled: boolean
  webhook_token: string
  has_hmac_secret: boolean
  webhook_ip_whitelist: string
  cron_enabled: boolean
  cron_expr: string
  next_cron_run?: string | null
  notify_channel_ids: string[]
  notify_on: string[]
  created_at: string
  updated_at: string
}

export interface JobUpsertPayload {
  name: string
  description: string
  target_node_ids: string[]
  target_tags: string[]
  strategy: 'parallel' | 'serial'
  fail_fast: boolean
  allow_concurrent: boolean
  detached: boolean
  timeout_sec: number
  work_dir: string
  shell_override: string
  script_default: string
  script_linux: string
  script_darwin: string
  script_windows: string
  pre_script_enabled: boolean
  pre_script: string
  params: JobParam[]
  env_vars: EnvVar[]
  webhook_enabled: boolean
  webhook_hmac_secret?: string
  clear_hmac_secret?: boolean
  webhook_ip_whitelist: string
  cron_enabled: boolean
  cron_expr: string
  notify_channel_ids: string[]
  notify_on: string[]
}

export interface NodeExecution {
  id: string
  execution_id: string
  node_id: string
  node_name: string
  node_mode: string
  os_type: string
  shell: string
  status: string
  exit_code: number
  log_path?: string
  error_msg?: string
  started_at: string | null
  finished_at: string | null
  duration_ms: number
}

export interface Artifact {
  id: string
  token: string
  filename: string
  size_bytes: number
  sha256: string
  source: 'upload' | 'pre_script'
  execution_id?: string
  pinned: boolean
  expires_at: string | null
  created_at: string
}

export interface Execution {
  id: string
  job_id: string
  job_name: string
  trigger_type: 'manual' | 'api' | 'cron' | 'retry'
  trigger_source: string
  params: Record<string, string>
  status: string
  pre_status: string
  pre_exit_code: number
  pre_log_path?: string
  pre_error?: string
  artifact_run_token?: string
  retry_of?: string
  total_nodes: number
  success_nodes: number
  failed_nodes: number
  started_at: string
  finished_at: string | null
  duration_ms: number
  node_executions?: NodeExecution[]
  artifacts?: Artifact[]
}

export interface NotificationChannel {
  id: string
  name: string
  type: 'webhook' | 'dingtalk' | 'feishu' | 'wecom'
  url: string
  has_secret: boolean
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface SystemSettings {
  external_url: string
  internal_url: string
  log_retention_days: number
  log_max_mb: number
  artifact_ttl_hours: number
  artifact_max_mb: number
  db_driver?: string
  log_used_bytes?: number
  artifact_used_bytes?: number
  artifact_file_count?: number
}

export interface TrendPoint {
  date: string
  total: number
  success: number
  failed: number
}

export interface DashboardStats {
  total_nodes: number
  online_nodes: number
  total_jobs: number
  cron_jobs: number
  running_execs: number
  today_execs: number
  week_total_execs: number
  week_success_execs: number
  week_success_rate: number
  trend: TrendPoint[]
  recent_execs: Execution[]
  quick_jobs: Job[]
}

export interface PlatformInstallCmd {
  run: string
  service: string
  script: string
  filename: string
}

export interface InstallCommands {
  server_url: string
  token: string
  linux: PlatformInstallCmd
  darwin: PlatformInstallCmd
  windows_ps: PlatformInstallCmd
  windows_cmd: PlatformInstallCmd
}

export interface StreamEvent {
  type: 'log' | 'node_status' | 'pre_status' | 'exec_status' | 'done' | 'ping'
  execution_id?: string
  node_exec_id?: string
  target?: string
  stream?: string
  data?: string
  status?: string
  shell?: string
  exit_code?: number
  error_msg?: string
  duration_ms?: number
  success_nodes?: number
  failed_nodes?: number
  timestamp?: number
}
