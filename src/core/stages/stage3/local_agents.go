package stage3

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"storyc/core/agent"
)

// LocalAgent 提供不依赖外部模型的 Stage 3 基线实现。
type LocalAgent struct{}

func NewLocalAgent() LocalAgent {
	return LocalAgent{}
}

func (a LocalAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	var output any
	if strings.Contains(req.Prompt, "验证 Agent") {
		output = localReview(req.Prompt)
	} else {
		output = localEvents(req.Prompt)
	}
	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return nil, err
	}
	if req.OutputDir != "" {
		if err := writeJSON(filepath.Join(req.OutputDir, "output.json"), output); err != nil {
			return nil, err
		}
	}
	return &agent.TaskResult{LastMessage: string(data)}, nil
}

func (a LocalAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return &agent.AgentStatus{SessionID: req.SessionID, State: agent.AgentStateDone}, nil
}

func localEvents(prompt string) EventOutput {
	var payload struct {
		Blueprints []Blueprint    `json:"blueprints"`
		Graph      BlueprintGraph `json:"graph"`
	}
	mustUnmarshalPromptJSON(prompt, "输入:", "输出目录:", &payload)

	var output EventOutput
	for _, blueprint := range payload.Blueprints {
		prefix := eventPrefix(blueprint.ID)
		openingID := prefix + "_01_opening"
		conflictID := prefix + "_02_conflict"
		choiceID := prefix + "_03_choice"
		output.Events = append(output.Events,
			EventDraft{
				ID:             openingID,
				BlueprintID:    blueprint.ID,
				Title:          blueprint.Title + "入口",
				Type:           "entry",
				Summary:        blueprint.Purpose,
				PlayerQuestion: "玩家为什么进入该阶段？",
				EntryFrom:      blueprint.Entry.From,
				Exits:          []EventExit{{ID: "next", To: conflictID, Meaning: "进入核心冲突"}},
				Status:         "ready",
				Evidence:       blueprint.Evidence,
			},
			EventDraft{
				ID:             conflictID,
				BlueprintID:    blueprint.ID,
				Title:          blueprint.Title + "冲突展开",
				Type:           "conflict",
				Summary:        blueprint.CoreConflict,
				PlayerQuestion: "玩家如何理解并应对冲突？",
				EntryFrom:      []string{openingID},
				Exits:          []EventExit{{ID: "next", To: choiceID, Meaning: "进入玩家决策"}},
				Status:         "ready",
				Evidence:       blueprint.Evidence,
			},
			EventDraft{
				ID:             choiceID,
				BlueprintID:    blueprint.ID,
				Title:          blueprint.Title + "玩家决策",
				Type:           "choice",
				Summary:        "玩家围绕阶段目标作出关键选择。",
				PlayerQuestion: "玩家选择如何推进或承担代价？",
				EntryFrom:      []string{conflictID},
				Exits:          resultChoiceExits(prefix, blueprint.Exits),
				Status:         "ready",
				Evidence:       blueprint.Evidence,
			},
		)
		for index, exit := range blueprint.Exits {
			output.Events = append(output.Events, EventDraft{
				ID:              fmt.Sprintf("%s_%02d_%s", prefix, index+4, slug(exit.ID)),
				BlueprintID:     blueprint.ID,
				Title:           blueprint.Title + "结果：" + exit.ID,
				Type:            "result",
				Summary:         exit.Meaning,
				PlayerQuestion:  exit.Condition,
				EntryFrom:       []string{choiceID},
				Exits:           []EventExit{{ID: "to_blueprint", To: exit.To, Meaning: exit.Meaning}},
				InheritsExitID:  exit.ID,
				InheritsMeaning: exit.Meaning,
				Status:          "ready",
				Evidence:        blueprint.Evidence,
			})
		}
	}
	return output
}

func localReview(prompt string) EventReview {
	var payload struct {
		Blueprints []Blueprint    `json:"blueprints"`
		Graph      BlueprintGraph `json:"graph"`
		Events     []EventDraft   `json:"events"`
	}
	mustUnmarshalPromptJSON(prompt, "输入:", "输出目录:", &payload)

	var review EventReview
	eventsByBlueprint := map[string][]EventDraft{}
	for _, event := range payload.Events {
		eventsByBlueprint[event.BlueprintID] = append(eventsByBlueprint[event.BlueprintID], event)
		if event.Optional && event.AffectsMainBranch {
			review.Findings = append(review.Findings, ReviewFinding{
				ID:          "finding_optional_" + event.ID,
				EventID:     event.ID,
				BlueprintID: event.BlueprintID,
				Summary:     "额外事件影响了主分支。",
				Action:      "reject",
				Reason:      "Stage 3 额外事件不得影响主分支。",
				Evidence:    event.Evidence,
			})
		}
	}
	for _, blueprint := range payload.Blueprints {
		for _, exit := range blueprint.Exits {
			if !hasResultForExit(eventsByBlueprint[blueprint.ID], exit.ID) {
				review.Findings = append(review.Findings, ReviewFinding{
					ID:          "finding_missing_" + blueprint.ID + "_" + exit.ID,
					BlueprintID: blueprint.ID,
					Summary:     "蓝图出口缺少对应结果节点：" + exit.ID,
					Action:      "needs_confirmation",
					Reason:      "Stage 3 要求每个蓝图出口都有对应分支。",
					Evidence:    blueprint.Evidence,
				})
				review.Questions = append(review.Questions, Question{
					ID:             "question_missing_" + blueprint.ID + "_" + exit.ID,
					Question:       "是否为出口 " + exit.ID + " 补充结果节点？",
					Recommendation: "补充对应结果节点并继承出口 meaning。",
					Reason:         "缺失出口会导致剧情图无法浏览完整分支。",
					Impact:         []string{blueprint.ID},
					Evidence:       blueprint.Evidence,
					BlockedFields:  []string{"graph_view.json", "event_drafts.json"},
				})
			}
		}
	}
	return review
}

func resultChoiceExits(prefix string, exits []BlueprintExit) []EventExit {
	result := make([]EventExit, 0, len(exits))
	for index, exit := range exits {
		result = append(result, EventExit{
			ID:      exit.ID,
			To:      fmt.Sprintf("%s_%02d_%s", prefix, index+4, slug(exit.ID)),
			Meaning: exit.Meaning,
		})
	}
	return result
}

func hasResultForExit(events []EventDraft, exitID string) bool {
	for _, event := range events {
		if event.InheritsExitID == exitID {
			return true
		}
	}
	return false
}

func eventPrefix(blueprintID string) string {
	return "E_" + strings.TrimPrefix(blueprintID, "BP_")
}

func slug(text string) string {
	text = strings.TrimSpace(strings.ToLower(text))
	replacer := strings.NewReplacer(" ", "_", "/", "_", "\\", "_", "：", "_", ":", "_", "，", "_", ",", "_")
	text = replacer.Replace(text)
	if text == "" {
		return "node"
	}
	runes := []rune(text)
	if len(runes) > 24 {
		return string(runes[:24])
	}
	return text
}

func textBetween(text string, startMarker string, endMarker string) string {
	start := strings.Index(text, startMarker)
	if start == -1 {
		panic("prompt missing start marker")
	}
	start += len(startMarker)
	end := strings.Index(text[start:], endMarker)
	if end == -1 {
		panic("prompt missing end marker")
	}
	return strings.TrimSpace(text[start : start+end])
}

func mustUnmarshalPromptJSON(prompt string, startMarker string, endMarker string, out any) {
	text := textBetween(prompt, startMarker, endMarker)
	if err := json.Unmarshal([]byte(text), out); err != nil {
		panic(err)
	}
}
