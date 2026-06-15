package stage1

import "storyc/core/agent"

// Request 描述一次 Stage 1 材料包生成任务。
type Request struct {
	WorkDir string
	Sources []string
	Agent   agent.Agent
	Model   string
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

// Chunk 是原始输入切分后的最小处理单元。
type Chunk struct {
	ID            string      `json:"id"`
	Source        string      `json:"source"`
	StartLine     int         `json:"startLine"`
	EndLine       int         `json:"endLine"`
	Hash          string      `json:"hash"`
	TokenEstimate int         `json:"tokenEstimate"`
	LineCount     int         `json:"lineCount"`
	Parts         []ChunkPart `json:"parts"`
	Text          string      `json:"text"`
}

// ChunkPart 描述 chunk 内一个原始文件片段。
type ChunkPart struct {
	Source        string `json:"source"`
	StartLine     int    `json:"startLine"`
	EndLine       int    `json:"endLine"`
	TextStartLine int    `json:"textStartLine"`
	TextEndLine   int    `json:"textEndLine"`
	Hash          string `json:"hash"`
	TokenEstimate int    `json:"tokenEstimate"`
	LineCount     int    `json:"lineCount"`
}

// Evidence 描述材料结论的来源证据。
type Evidence struct {
	Text       string `json:"text"`
	Source     string `json:"source"`
	Lines      []int  `json:"lines"`
	Confidence string `json:"confidence"`
}

// MaterialItem 描述角色、阵营、地点、规则、主题等材料条目。
type MaterialItem struct {
	Name       string     `json:"name"`
	Summary    string     `json:"summary"`
	Evidence   []Evidence `json:"evidence"`
	Confidence string     `json:"confidence"`
}

// MaterialFact 描述可进入 SMP 的事实。
type MaterialFact struct {
	ID         string     `json:"id"`
	Text       string     `json:"text"`
	Kind       string     `json:"kind"`
	Evidence   []Evidence `json:"evidence"`
	Confidence string     `json:"confidence"`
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

// SourceInfo 描述一个输入源及其 chunk 映射。
type SourceInfo struct {
	ID     string   `json:"id"`
	Path   string   `json:"path"`
	Chunks []string `json:"chunks"`
}

// SplitOutput 是拆分 Agent 的结构化输出。
type SplitOutput struct {
	ChunkID        string         `json:"chunkId"`
	Characters     []MaterialItem `json:"characters"`
	Factions       []MaterialItem `json:"factions"`
	Locations      []MaterialItem `json:"locations"`
	WorldRules     []MaterialItem `json:"worldRules"`
	Themes         []MaterialItem `json:"themes"`
	CharacterGoals []MaterialItem `json:"characterGoals"`
	Taboos         []MaterialItem `json:"taboos"`
	CandidateFacts []MaterialFact `json:"candidateFacts"`
	InferredFacts  []MaterialFact `json:"inferredFacts"`
	LegacyFacts    []MaterialFact `json:"legacyFacts"`
	QuestionClues  []Question     `json:"questionClues"`
}

// ReviewOutput 是审查 Agent 的结构化输出。
type ReviewOutput struct {
	Findings  []ReviewFinding `json:"findings"`
	Conflicts []Conflict      `json:"conflicts"`
	Questions []Question      `json:"questions"`
}

type ReviewFinding struct {
	ID            string     `json:"id"`
	TargetID      string     `json:"targetId"`
	Summary       string     `json:"summary"`
	Action        string     `json:"action"`
	Reason        string     `json:"reason"`
	Evidence      []Evidence `json:"evidence"`
	BlockedFields []string   `json:"blockedFields"`
}

// ConflictOutput 是冲突解决 Agent 的结构化输出。
type ConflictOutput struct {
	ResolvedDecisions []Decision `json:"resolvedDecisions"`
	Conflicts         []Conflict `json:"conflicts"`
	Questions         []Question `json:"questions"`
}

// StoryMaterialPack 是 Stage 1 的最终 SMP。
type StoryMaterialPack struct {
	Project            string         `json:"project"`
	Sources            []SourceInfo   `json:"sources"`
	Characters         []MaterialItem `json:"characters"`
	Factions           []MaterialItem `json:"factions"`
	Locations          []MaterialItem `json:"locations"`
	WorldRules         []MaterialItem `json:"worldRules"`
	Themes             []MaterialItem `json:"themes"`
	CharacterGoals     []MaterialItem `json:"characterGoals"`
	Taboos             []MaterialItem `json:"taboos"`
	CanonFacts         []MaterialFact `json:"canonFacts"`
	InferredFacts      []MaterialFact `json:"inferredFacts"`
	LegacyFacts        []MaterialFact `json:"legacyFacts"`
	Conflicts          []Conflict     `json:"conflicts"`
	OpenQuestions      []Question     `json:"openQuestions"`
	ConfirmedDecisions []Decision     `json:"confirmedDecisions"`
	Metadata           Metadata       `json:"metadata"`
}

type Metadata struct {
	GeneratedAt string `json:"generatedAt"`
	ChunkCount  int    `json:"chunkCount"`
	SourceCount int    `json:"sourceCount"`
}
