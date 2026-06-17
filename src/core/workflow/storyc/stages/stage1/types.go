package stage1

import (
	"storyc/core/agent"
	"storyc/core/loop"
)

// AgentFactory 按 Stage 1 内部角色创建 Agent。
type AgentFactory func(role string) agent.Agent

// Request 描述一次 Stage 1 材料包生成任务。
type Request struct {
	WorkDir          string
	Sources          []string
	RunID            string
	Agent            agent.Agent
	NewAgent         AgentFactory
	Model            string
	MaxIteration     int
	ChunkParallelism int
	UserInput        loop.UserInputFunc
	Ask              bool
}

// Result 返回 Stage 1 的主要产物路径。
type Result struct {
	StageDir         string
	MaterialPackPath string
	SourceMapPath    string
	ConflictPath     string
	ValidationPath   string
	OpenQuestionPath string
}

// Evidence 描述材料结论的来源证据。
type Evidence struct {
	Text       string `json:"text"`
	Source     string `json:"source"`
	Lines      []int  `json:"lines"`
	Confidence string `json:"confidence"`
}

// Question 描述需要向开发者 grill-to 澄清的问题。
type Question struct {
	ID             string     `json:"id"`
	Question       string     `json:"question"`
	Recommendation string     `json:"recommendation"`
	Reason         string     `json:"reason"`
	Impact         []string   `json:"impact"`
	Evidence       []Evidence `json:"evidence"`
	BlockedFields  []string   `json:"blockedFields"`
}

// Conflict 描述材料之间的冲突。
type Conflict struct {
	ID         string         `json:"id"`
	Summary    string         `json:"summary"`
	Status     string         `json:"status"`
	Options    []ConflictSide `json:"options"`
	Resolution string         `json:"resolution"`
	Evidence   []Evidence     `json:"evidence"`
}

type ConflictSide struct {
	Text     string     `json:"text"`
	Priority string     `json:"priority"`
	Evidence []Evidence `json:"evidence"`
}

// Decision 描述已确认的开发者决策或可自动确认的冲突处理结果。
type Decision struct {
	ID       string     `json:"id"`
	Text     string     `json:"text"`
	Reason   string     `json:"reason"`
	Evidence []Evidence `json:"evidence"`
}

// SourceInfo 描述一个输入源。
type SourceInfo struct {
	ID              string `json:"id"`
	Path            string `json:"path"`
	StartLine       int    `json:"startLine"`
	EndLine         int    `json:"endLine"`
	LineCount       int    `json:"lineCount"`
	EstimatedTokens int    `json:"estimatedTokens"`
}

// MaterialDocument 描述 Stage 1 整理出的 Markdown 材料文档。
type MaterialDocument struct {
	Category string     `json:"category"`
	Name     string     `json:"name"`
	FileName string     `json:"fileName"`
	Content  string     `json:"content"`
	Evidence []Evidence `json:"evidence"`
}

// StoryMaterialPack 是 Stage 1 的最终文档型 SMP。
type StoryMaterialPack struct {
	Project            string             `json:"project"`
	Sources            []SourceInfo       `json:"sources"`
	Documents          []MaterialDocument `json:"documents"`
	OpenQuestions      []Question         `json:"openQuestions"`
	ConfirmedDecisions []Decision         `json:"confirmedDecisions"`
	Metadata           Metadata           `json:"metadata"`
}

type Metadata struct {
	GeneratedAt string `json:"generatedAt"`
	SourceCount int    `json:"sourceCount"`
}

// SourceChunk 描述一次 Stage 1 Agent 允许分析的源材料分片。
type SourceChunk struct {
	ID              string       `json:"id"`
	Sources         []SourceInfo `json:"sources"`
	LineCount       int          `json:"lineCount"`
	EstimatedTokens int          `json:"estimatedTokens"`
	OutputPath      string       `json:"outputPath"`
}

type ChunkManifest struct {
	MaxLinesPerChunk    int           `json:"maxLinesPerChunk"`
	MaxTokensPerChunk   int           `json:"maxTokensPerChunk"`
	SplitFileTokenLimit int           `json:"splitFileTokenLimit"`
	Chunks              []SourceChunk `json:"chunks"`
	GeneratedAt         string        `json:"generatedAt"`
}
