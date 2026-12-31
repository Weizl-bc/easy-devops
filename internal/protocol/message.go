package protocol

const (
	MsgRegister   = "register"
	MsgHeartbeat  = "heartbeat"
	MsgExecStart  = "exec_start"
	MsgExecOutput = "exec_output"
	MsgExecDone   = "exec_done"
	MsgExecCancel = "exec_cancel"
)

type Message struct {
	Type    string `json:"type"`
	Payload any    `json:"payload,omitempty"`
}

type RegisterPayload struct {
	OS       string   `json:"os"`
	Arch     string   `json:"arch"`
	Hostname string   `json:"hostname"`
	Version  string   `json:"version"`
	Shells   []string `json:"shells"`
}

type HeartbeatPayload struct {
	Timestamp int64 `json:"timestamp"`
}

type ExecStartPayload struct {
	NodeExecID  string            `json:"node_exec_id"`
	ExecutionID string            `json:"execution_id"`
	Shell       string            `json:"shell"`
	Script      string            `json:"script"`
	WorkDir     string            `json:"work_dir"`
	Env         map[string]string `json:"env"`
	TimeoutSec  int               `json:"timeout_sec"`
	Detached    bool              `json:"detached,omitempty"`
}

type ExecOutputPayload struct {
	NodeExecID  string `json:"node_exec_id"`
	ExecutionID string `json:"execution_id"`
	Stream      string `json:"stream"` // stdout | stderr
	Data        string `json:"data"`
}

type ExecDonePayload struct {
	NodeExecID  string `json:"node_exec_id"`
	ExecutionID string `json:"execution_id"`
	Shell       string `json:"shell"`
	ExitCode    int    `json:"exit_code"`
	TimedOut    bool   `json:"timed_out"`
	Cancelled   bool   `json:"cancelled"`
	Error       string `json:"error,omitempty"`
}

type ExecCancelPayload struct {
	NodeExecID string `json:"node_exec_id"`
}
