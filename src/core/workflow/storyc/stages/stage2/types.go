package stage2

import (
	"storyc/core/agent"
	"storyc/core/loop"
)

// Request 描述一次 Stage 2 蓝图生成任务。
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

// Result 返回 Stage 2 的主要产物路径。
type Result struct {
	StageDir               string
	NarrativeBlueprintPath string
}
