package stage2

import (
	"storyc/core/agent"
	"storyc/core/loop"
)

// Request 描述一次 Stage 2 蓝图生成任务。
type Request struct {
	WorkDir      string
	Goal         string
	Agent        agent.Agent
	Model        string
	MaxIteration int
	UserInput    loop.UserInputFunc
	Ask          bool
}

// Result 返回 Stage 2 的主要产物路径。
type Result struct {
	StageDir                string
	MainlineBlueprintPath   string
	BlueprintGraphPath      string
	EvidenceReportPath      string
	ReasoningValidationPath string
	OpenQuestionPath        string
	ConfirmedDecisionPath   string
}

type Evidence struct {
	Text       string `json:"text"`
	Source     string `json:"source"`
	Lines      []int  `json:"lines"`
	Confidence string `json:"confidence"`
}

type SourceInfo struct {
	ID              string `json:"id"`
	Path            string `json:"path"`
	StartLine       int    `json:"startLine"`
	EndLine         int    `json:"endLine"`
	LineCount       int    `json:"lineCount"`
	EstimatedTokens int    `json:"estimatedTokens"`
}

type MaterialDocument struct {
	Category string     `json:"category"`
	Name     string     `json:"name"`
	FileName string     `json:"fileName"`
	Content  string     `json:"content"`
	Evidence []Evidence `json:"evidence"`
}

type StoryMaterialPack struct {
	Project            string             `json:"project"`
	Sources            []SourceInfo       `json:"sources"`
	Documents          []MaterialDocument `json:"documents"`
	OpenQuestions      []Question         `json:"openQuestions"`
	ConfirmedDecisions []Decision         `json:"confirmedDecisions"`
}

// Blueprint 描述一个大粒度剧情阶段。
type Blueprint struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	Type          string          `json:"type"`
	Entry         BlueprintEntry  `json:"entry"`
	Purpose       string          `json:"purpose"`
	CoreConflict  string          `json:"coreConflict"`
	MustReveal    []string        `json:"mustReveal"`
	MustNotReveal []string        `json:"mustNotReveal"`
	Inputs        BlueprintInput  `json:"inputs"`
	Exits         []BlueprintExit `json:"exits"`
	Status        string          `json:"status"`
	Evidence      []Evidence      `json:"evidence"`
}

type BlueprintEntry struct {
	From []string `json:"from"`
}

type BlueprintInput struct {
	RequiredFacts []string `json:"requiredFacts"`
}

type BlueprintExit struct {
	ID          string `json:"id"`
	To          string `json:"to"`
	Meaning     string `json:"meaning"`
	Condition   string `json:"condition"`
	BlocksStory bool   `json:"blocksStory"`
}

type BlueprintGraph struct {
	Nodes []BlueprintGraphNode `json:"nodes"`
	Edges []BlueprintGraphEdge `json:"edges"`
}

type BlueprintGraphNode struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type BlueprintGraphEdge struct {
	From      string `json:"from"`
	To        string `json:"to"`
	ExitID    string `json:"exitId"`
	Meaning   string `json:"meaning"`
	Condition string `json:"condition"`
}

type Question struct {
	ID             string     `json:"id"`
	Question       string     `json:"question"`
	Recommendation string     `json:"recommendation"`
	Reason         string     `json:"reason"`
	Impact         []string   `json:"impact"`
	Evidence       []Evidence `json:"evidence"`
	BlockedFields  []string   `json:"blockedFields"`
}

type Decision struct {
	ID       string     `json:"id"`
	Text     string     `json:"text"`
	Reason   string     `json:"reason"`
	Evidence []Evidence `json:"evidence"`
}

type BlueprintOutput struct {
	Blueprints []Blueprint `json:"blueprints"`
	Questions  []Question  `json:"questions"`
}

type BlueprintReview struct {
	Findings  []ReviewFinding `json:"findings"`
	Questions []Question      `json:"questions"`
}

type ReviewFinding struct {
	ID           string     `json:"id"`
	BlueprintID  string     `json:"blueprintId"`
	Summary      string     `json:"summary"`
	Action       string     `json:"action"`
	Reason       string     `json:"reason"`
	Evidence     []Evidence `json:"evidence"`
	BlockedSteps []string   `json:"blockedSteps"`
}
