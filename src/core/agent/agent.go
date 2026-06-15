package agent

import "context"

type Agent interface {
	Run(ctx context.Context, req TaskRequest) (*TaskResult, error)
	Status(ctx context.Context, req StatusRequest) (*AgentStatus, error)
}

type AgentState string

const (
	AgentStateIdle        AgentState = "idle"
	AgentStateThinking    AgentState = "thinking"
	AgentStateToolCalling AgentState = "tool_calling"
	AgentStateReplying    AgentState = "replying"
	AgentStateDone        AgentState = "done"
)

// TaskRequest 描述一次 Agent 任务。
type TaskRequest struct {
	Prompt     string
	SessionID  string
	WorkDir    string
	Model      string
	OutputPath string
	Options    map[string]string

	Attachments []Attachment
}

// Attachment 描述任务输入中附带的文件。
type Attachment struct {
	Path string
	Type string
}

// TaskResult 描述一次 Agent 任务结果。
//
// Agent 的业务产物应写入 TaskRequest.OutputPath。LastMessage 只用于日志、状态展示或人工排查。
type TaskResult struct {
	SessionID   string
	LastMessage string
	RawOutput   string
	RawError    string
}

// StatusRequest 描述一次 Agent 状态查询。
type StatusRequest struct {
	SessionID string
}

// AgentStatus 描述 Agent 当前执行状态。
type AgentStatus struct {
	SessionID string
	State     AgentState
	Detail    string
	ToolName  string
}
