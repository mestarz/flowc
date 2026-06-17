package stage3

import (
	"storyc/core/agent"
	"storyc/core/loop"
)

// Request 描述一次 Stage 3 事件草稿生成任务。
type Request struct {
	WorkDir      string
	RunID        string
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
	EventGroupsPath       string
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

type EventOutput struct {
	EventGroups []EventGroup `json:"eventGroups"`
	Questions   []Question   `json:"questions"`
}

type EventGroup struct {
	ID                  string           `json:"id"`
	BlueprintID         string           `json:"blueprintId"`
	Title               string           `json:"title"`
	Type                string           `json:"type"`
	Summary             string           `json:"summary"`
	EntryNodeID         string           `json:"entryNodeId"`
	TriggerConditions   []CardCondition  `json:"triggerConditions"`
	Participants        []ParticipantRef `json:"participants"`
	Nodes               []EventNode      `json:"nodes"`
	RandomBranches      []RandomBranch   `json:"randomBranches"`
	SuccessOutcomeText  string           `json:"successOutcomeText"`
	FailureOutcomeText  string           `json:"failureOutcomeText"`
	Status              string           `json:"status"`
	Evidence            []Evidence       `json:"evidence"`
	AffectsMainBranch   bool             `json:"affectsMainBranch"`
	SourceBlueprintPath string           `json:"sourceBlueprintPath"`
}

type ParticipantRef struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Required bool   `json:"required"`
}

type EventNode struct {
	ID                string          `json:"id"`
	Title             string          `json:"title"`
	Type              string          `json:"type"`
	Summary           string          `json:"summary"`
	Content           string          `json:"content"`
	PlayerQuestion    string          `json:"playerQuestion"`
	TriggerConditions []CardCondition `json:"triggerConditions"`
	Participants      []string        `json:"participants"`
	Slots             []EventSlot     `json:"slots"`
	Outcomes          NodeOutcomes    `json:"outcomes"`
	Optional          bool            `json:"optional"`
	Impact            string          `json:"impact"`
	Status            string          `json:"status"`
	Evidence          []Evidence      `json:"evidence"`
}

type EventSlot struct {
	ID                    string          `json:"id"`
	Purpose               string          `json:"purpose"`
	Required              bool            `json:"required"`
	Requires              SlotRequirement `json:"requires"`
	Check                 *EventCheck     `json:"check"`
	CandidateParticipants []string        `json:"candidateParticipants"`
	InvalidHint           string          `json:"invalidHint"`
}

type SlotRequirement struct {
	Category string   `json:"category"`
	CardIDs  []string `json:"cardIds"`
}

type EventCheck struct {
	Attr       string `json:"attr"`
	Difficulty int    `json:"difficulty"`
}

type NodeOutcomes struct {
	GreatSuccess EventOutcome `json:"greatSuccess"`
	Success      EventOutcome `json:"success"`
	Failure      EventOutcome `json:"failure"`
	GreatFailure EventOutcome `json:"greatFailure"`
}

type EventOutcome struct {
	Enabled       bool         `json:"enabled"`
	NextNodeID    string       `json:"nextNodeId"`
	EffectText    string       `json:"effectText"`
	BranchMeaning string       `json:"branchMeaning"`
	CardEffects   []CardEffect `json:"cardEffects"`
}

type RandomBranch struct {
	ID          string `json:"id"`
	NodeID      string `json:"nodeId"`
	Weight      int    `json:"weight"`
	TriggerText string `json:"triggerText"`
}

type CardCondition struct {
	CardID   string `json:"cardId"`
	Category string `json:"category"`
	MinCount int    `json:"minCount"`
	Meaning  string `json:"meaning"`
}

type CardEffect struct {
	Action  string `json:"action"`
	CardID  string `json:"cardId"`
	Name    string `json:"name"`
	Count   int    `json:"count"`
	Meaning string `json:"meaning"`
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
	ID                string          `json:"id"`
	GroupID           string          `json:"groupId"`
	BlueprintID       string          `json:"blueprintId"`
	Title             string          `json:"title"`
	Type              string          `json:"type"`
	Optional          bool            `json:"optional"`
	Status            string          `json:"status"`
	TriggerConditions []CardCondition `json:"triggerConditions"`
}

type GraphEdge struct {
	From        string       `json:"from"`
	To          string       `json:"to"`
	Outcome     string       `json:"outcome"`
	Meaning     string       `json:"meaning"`
	EffectText  string       `json:"effectText"`
	CardEffects []CardEffect `json:"cardEffects"`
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
