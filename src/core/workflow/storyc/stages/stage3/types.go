package stage3

import (
	"flowc/core/agent"
	"flowc/core/loop"
)

// Request 描述一次 Stage 3 蓝图生成任务。
type Request struct {
	WorkDir      string
	Goal         string
	RunID        string
	Agent        agent.Agent
	Model        string
	MaxIteration int
	UserInput    loop.UserInputFunc
	Ask          bool
}

// Result 返回 Stage 3 的主要产物路径。
type Result struct {
	StageDir               string
	NarrativeBlueprintPath string
}
