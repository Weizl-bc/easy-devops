package model

import "time"

// Execution / NodeExecution statuses
const (
	StatusPending       = "pending"
	StatusRunning       = "running"
	StatusSuccess       = "success"
	StatusPartialFailed = "partial_failed"
	StatusFailed        = "failed"
	StatusCancelled     = "cancelled"
	StatusTimeout       = "timeout"
	StatusInterrupted   = "interrupted"
	StatusSkipped       = "skipped"
)

// Node modes
const (
	NodeModeLocal = "local"
	NodeModeAgent = "agent"
	NodeModeSSH   = "ssh"
)

// Job execution strategies
const (
	StrategyParallel = "parallel"
	StrategySerial   = "serial"
)

// Trigger types
const (
	TriggerManual = "manual"
	TriggerAPI    = "api"
	TriggerCron   = "cron"
	TriggerRetry  = "retry"
)

// Notification channel types
const (
	NotifyWebhook  = "webhook"
	NotifyDingTalk = "dingtalk"
	NotifyFeishu   = "feishu"
	NotifyWeCom    = "wecom"
)

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Node struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	Description      string     `json:"description"`
	Mode             string     `json:"mode"`          // local | agent | ssh
	OSType           string     `json:"os_type"`       // linux | darwin | windows
	Arch             string     `json:"arch"`          // amd64 | arm64 | ...
	Hostname         string     `json:"hostname"`
	DefaultShell     string     `json:"default_shell"` // "" | sh | bash | zsh | cmd | powershell
	Tags             []string   `json:"tags"`
	AgentToken       string     `json:"agent_token,omitempty"`
	SSHHost          string     `json:"ssh_host"`
	SSHPort          int        `json:"ssh_port"`
	SSHUser          string     `json:"ssh_user"`
	SSHAuthType      string     `json:"ssh_auth_type"` // password | key
	SSHPassword      string     `json:"-"`
	SSHPrivateKey    string     `json:"-"`
	SSHPassphrase    string     `json:"-"`
	HasSSHPassword   bool       `json:"has_ssh_password"`
	HasSSHPrivateKey bool       `json:"has_ssh_private_key"`
	HasSSHPassphrase bool       `json:"has_ssh_passphrase"`
	Online           bool       `json:"online"`
	LastHeartbeat    *time.Time `json:"last_heartbeat"`
	AgentVersion     string     `json:"agent_version"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type NodeUpsertRequest struct {
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Mode          string   `json:"mode"`
	OSType        string   `json:"os_type"`
	DefaultShell  string   `json:"default_shell"`
	Tags          []string `json:"tags"`
	SSHHost       string   `json:"ssh_host"`
	SSHPort       int      `json:"ssh_port"`
	SSHUser       string   `json:"ssh_user"`
	SSHAuthType   string   `json:"ssh_auth_type"`
	SSHPassword   string   `json:"ssh_password"`
	SSHPrivateKey string   `json:"ssh_private_key"`
	SSHPassphrase string   `json:"ssh_passphrase"`
	ClearPassword bool     `json:"clear_ssh_password"`
	ClearKey      bool     `json:"clear_ssh_private_key"`
	ClearPass     bool     `json:"clear_ssh_passphrase"`
}

type JobParam struct {
	Key          string `json:"key"`
	Label        string `json:"label"`
	DefaultValue string `json:"default_value"`
	Required     bool   `json:"required"`
	Description  string `json:"description"`
}

type EnvVar struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Secret   bool   `json:"secret"`
	HasValue bool   `json:"has_value,omitempty"`
}

type Job struct {
	ID                 string     `json:"id"`
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	TargetNodeIDs      []string   `json:"target_node_ids"`
	TargetTags         []string   `json:"target_tags"`
	Strategy           string     `json:"strategy"` // parallel | serial
	FailFast           bool       `json:"fail_fast"`
	AllowConcurrent    bool       `json:"allow_concurrent"`
	Detached           bool       `json:"detached"`
	TimeoutSec         int        `json:"timeout_sec"`
	WorkDir            string     `json:"work_dir"`
	ShellOverride      string     `json:"shell_override"`
	ScriptDefault      string     `json:"script_default"`
	ScriptLinux        string     `json:"script_linux"`
	ScriptDarwin       string     `json:"script_darwin"`
	ScriptWindows      string     `json:"script_windows"`
	PreScriptEnabled   bool       `json:"pre_script_enabled"`
	PreScript          string     `json:"pre_script"`
	Params             []JobParam `json:"params"`
	EnvVars            []EnvVar   `json:"env_vars"`
	WebhookEnabled     bool       `json:"webhook_enabled"`
	WebhookToken       string     `json:"webhook_token"`
	WebhookHMACSecret  string     `json:"-"`
	HasHMACSecret      bool       `json:"has_hmac_secret"`
	WebhookIPWhitelist string     `json:"webhook_ip_whitelist"`
	CronEnabled        bool       `json:"cron_enabled"`
	CronExpr           string     `json:"cron_expr"`
	NextCronRun        *time.Time `json:"next_cron_run,omitempty"`
	NotifyChannelIDs   []string   `json:"notify_channel_ids"`
	NotifyOn           []string   `json:"notify_on"` // success | failed | partial_failed | cancelled | timeout
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type JobUpsertRequest struct {
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	TargetNodeIDs      []string   `json:"target_node_ids"`
	TargetTags         []string   `json:"target_tags"`
	Strategy           string     `json:"strategy"`
	FailFast           bool       `json:"fail_fast"`
	AllowConcurrent    bool       `json:"allow_concurrent"`
	Detached           bool       `json:"detached"`
	TimeoutSec         int        `json:"timeout_sec"`
	WorkDir            string     `json:"work_dir"`
	ShellOverride      string     `json:"shell_override"`
	ScriptDefault      string     `json:"script_default"`
	ScriptLinux        string     `json:"script_linux"`
	ScriptDarwin       string     `json:"script_darwin"`
	ScriptWindows      string     `json:"script_windows"`
	PreScriptEnabled   bool       `json:"pre_script_enabled"`
	PreScript          string     `json:"pre_script"`
	Params             []JobParam `json:"params"`
	EnvVars            []EnvVar   `json:"env_vars"`
	WebhookEnabled     bool       `json:"webhook_enabled"`
	WebhookHMACSecret  string     `json:"webhook_hmac_secret"`
	ClearHMACSecret    bool       `json:"clear_hmac_secret"`
	WebhookIPWhitelist string     `json:"webhook_ip_whitelist"`
	CronEnabled        bool       `json:"cron_enabled"`
	CronExpr           string     `json:"cron_expr"`
	NotifyChannelIDs   []string   `json:"notify_channel_ids"`
	NotifyOn           []string   `json:"notify_on"`
}

type Execution struct {
	ID                string            `json:"id"`
	JobID             string            `json:"job_id"`
	JobName           string            `json:"job_name"`
	TriggerType       string            `json:"trigger_type"` // manual | api | cron | retry
	TriggerSource     string            `json:"trigger_source"`
	Params            map[string]string `json:"params"`
	Status            string            `json:"status"`
	PreStatus         string            `json:"pre_status"`
	PreExitCode       int               `json:"pre_exit_code"`
	PreLogPath        string            `json:"pre_log_path,omitempty"`
	PreError          string            `json:"pre_error,omitempty"`
	ArtifactRunToken  string            `json:"artifact_run_token,omitempty"`
	RetryOf           string            `json:"retry_of,omitempty"`
	TotalNodes        int               `json:"total_nodes"`
	SuccessNodes      int               `json:"success_nodes"`
	FailedNodes       int               `json:"failed_nodes"`
	StartedAt         time.Time         `json:"started_at"`
	FinishedAt        *time.Time        `json:"finished_at"`
	DurationMs        int64             `json:"duration_ms"`
	NodeExecutions    []NodeExecution   `json:"node_executions,omitempty"`
	Artifacts         []Artifact        `json:"artifacts,omitempty"`
}

type NodeExecution struct {
	ID          string     `json:"id"`
	ExecutionID string     `json:"execution_id"`
	NodeID      string     `json:"node_id"`
	NodeName    string     `json:"node_name"`
	NodeMode    string     `json:"node_mode"`
	OSType      string     `json:"os_type"`
	Shell       string     `json:"shell"`
	Status      string     `json:"status"`
	ExitCode    int        `json:"exit_code"`
	LogPath     string     `json:"log_path,omitempty"`
	ErrorMsg    string     `json:"error_msg,omitempty"`
	StartedAt   *time.Time `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at"`
	DurationMs  int64      `json:"duration_ms"`
}

type Artifact struct {
	ID          string     `json:"id"`
	Token       string     `json:"token"`
	Filename    string     `json:"filename"`
	StoragePath string     `json:"-"`
	SizeBytes   int64      `json:"size_bytes"`
	SHA256      string     `json:"sha256"`
	Source      string     `json:"source"` // upload | pre_script
	ExecutionID string     `json:"execution_id,omitempty"`
	Pinned      bool       `json:"pinned"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type NotificationChannel struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // webhook | dingtalk | feishu | wecom
	URL       string    `json:"url"`
	Secret    string    `json:"-"`
	HasSecret bool      `json:"has_secret"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NotificationUpsertRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	URL         string `json:"url"`
	Secret      string `json:"secret"`
	ClearSecret bool   `json:"clear_secret"`
	Enabled     bool   `json:"enabled"`
}

type SystemSettings struct {
	ExternalURL        string `json:"external_url"`
	InternalURL        string `json:"internal_url"`
	LogRetentionDays   int    `json:"log_retention_days"`
	LogMaxMB           int64  `json:"log_max_mb"`
	ArtifactTTLHours   int    `json:"artifact_ttl_hours"`
	ArtifactMaxMB      int64  `json:"artifact_max_mb"`
	DBDriver           string `json:"db_driver,omitempty"`
	LogUsedBytes       int64  `json:"log_used_bytes,omitempty"`
	ArtifactUsedBytes  int64  `json:"artifact_used_bytes,omitempty"`
	ArtifactFileCount  int    `json:"artifact_file_count,omitempty"`
}

type TrendPoint struct {
	Date    string `json:"date"`
	Total   int    `json:"total"`
	Success int    `json:"success"`
	Failed  int    `json:"failed"`
}

type DashboardStats struct {
	TotalNodes       int          `json:"total_nodes"`
	OnlineNodes      int          `json:"online_nodes"`
	TotalJobs        int          `json:"total_jobs"`
	CronJobs         int          `json:"cron_jobs"`
	RunningExecs     int          `json:"running_execs"`
	TodayExecs       int          `json:"today_execs"`
	WeekTotalExecs   int          `json:"week_total_execs"`
	WeekSuccessExecs int          `json:"week_success_execs"`
	WeekSuccessRate  float64      `json:"week_success_rate"`
	Trend            []TrendPoint `json:"trend"`
	RecentExecs      []Execution  `json:"recent_execs"`
	QuickJobs        []Job        `json:"quick_jobs"`
}
