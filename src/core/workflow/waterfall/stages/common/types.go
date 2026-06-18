package common

import (
	"storyc/core/agent"
	"storyc/core/loop"
)

// Definition 描述瀑布编码流程中的一个阶段。
type Definition struct {
	StageID      string
	WorkflowID   string
	Name         string
	Purpose      string
	OutputSubdir string
	ArtifactName string
	ArtifactFile string
	Instructions []string
	InputPaths   []string
	Completion   []string
}

// Request 描述一次瀑布阶段执行。
type Request struct {
	WorkDir      string
	Sources      []string
	RunID        string
	Agent        agent.Agent
	Model        string
	MaxIteration int
	UserInput    loop.UserInputFunc
	Ask          bool
}

// Result 返回瀑布阶段的主要产物路径。
type Result struct {
	StageID      string
	StageDir     string
	OutputDir    string
	ArtifactPath string
}
