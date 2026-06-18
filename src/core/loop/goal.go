package loop

// Goal 描述一次循环要完成的业务目标。
type Goal interface {
	Name() string
	BuildPrompt(ctx GoalContext) string
}

// GoalContext 是业务 Goal 生成 Prompt 时可使用的公共上下文。
type GoalContext struct {
	ProjectDir string
	WorkDir    string
	RuntimeDir string
	OutputDir  string
	Artifact   ArtifactSpec
	RunID      string

	AgentRecordDir  string
	AgentRecordPath string
	AgentRole       string
	WorkflowID      string

	Inputs             []InputSpec
	Constraints        []string
	CompletionCriteria []string
	DeveloperAnswer    string
	Attempt            int
}

// ArtifactSpec 描述本轮循环期望产出的目标文件。
type ArtifactSpec struct {
	Path   string
	Format string
	Name   string
}

// InputSpec 描述 Goal 可引用的输入材料。
type InputSpec struct {
	Path        string
	Description string
}
