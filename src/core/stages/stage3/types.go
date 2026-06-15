package stage3

import (
	"storyc/core/agent"
	"storyc/core/loop"
)

// Request 描述一次 Stage 3 事件草稿生成任务。
type Request struct {
	WorkDir      string
	Agent        agent.Agent
	Model        string
	MaxIteration int
	UserInput    loop.UserInputFunc
	Ask          bool
}

// Result 返回 Stage 3 的主要产物路径。
type Result struct {
	StageDir              string
	GraphViewPath         string
	EventDraftsPath       string
	ValidationReportPath  string
	BranchEvidencePath    string
	OpenQuestionPath      string
	ConfirmedDecisionPath string
}

type Evidence struct {
	Text       string `json:"text"`
	Source     string `json:"source"`
	Lines      []int  `json:"lines"`
	Confidence string `json:"confidence"`
}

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

type EventDraft struct {
	ID                string      `json:"id"`
	BlueprintID       string      `json:"blueprintId"`
	Title             string      `json:"title"`
	Type              string      `json:"type"`
	Summary           string      `json:"summary"`
	PlayerQuestion    string      `json:"playerQuestion"`
	EntryFrom         []string    `json:"entryFrom"`
	Exits             []EventExit `json:"exits"`
	InheritsExitID    string      `json:"inheritsExitId"`
	InheritsMeaning   string      `json:"inheritsMeaning"`
	Optional          bool        `json:"optional"`
	Impact            string      `json:"impact"`
	AffectsMainBranch bool        `json:"affectsMainBranch"`
	Status            string      `json:"status"`
	Evidence          []Evidence  `json:"evidence"`
}

type EventExit struct {
	ID      string `json:"id"`
	To      string `json:"to"`
	Meaning string `json:"meaning"`
}

type EventOutput struct {
	Events    []EventDraft `json:"events"`
	Questions []Question   `json:"questions"`
}

type EventReview struct {
	Findings  []ReviewFinding `json:"findings"`
	Questions []Question      `json:"questions"`
}

type ReviewFinding struct {
	ID          string     `json:"id"`
	EventID     string     `json:"eventId"`
	BlueprintID string     `json:"blueprintId"`
	Summary     string     `json:"summary"`
	Action      string     `json:"action"`
	Reason      string     `json:"reason"`
	Evidence    []Evidence `json:"evidence"`
}

type GraphView struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

type GraphNode struct {
	ID          string `json:"id"`
	BlueprintID string `json:"blueprintId"`
	Title       string `json:"title"`
	Type        string `json:"type"`
	Optional    bool   `json:"optional"`
	Status      string `json:"status"`
}

type GraphEdge struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Meaning string `json:"meaning"`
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
