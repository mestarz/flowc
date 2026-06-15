package stage2

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"storyc/core/agent"
)

// LocalAgent 提供不依赖外部模型的 Stage 2 基线实现。
type LocalAgent struct{}

func NewLocalAgent() LocalAgent {
	return LocalAgent{}
}

func (a LocalAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	var output any
	if strings.Contains(req.Prompt, "推理链条验证 Agent") {
		output = localReview(req.Prompt)
	} else {
		output = localBlueprints(req.Prompt)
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

func localBlueprints(prompt string) BlueprintOutput {
	var payload struct {
		Goal string            `json:"goal"`
		Pack StoryMaterialPack `json:"pack"`
	}
	payload.Goal = textBetween(prompt, "用户目标:", "Story Material Pack:")
	mustUnmarshalPromptJSON(prompt, "Story Material Pack:", "输出目录:", &payload.Pack)

	facts := payload.Pack.CanonFacts
	if len(facts) == 0 {
		return BlueprintOutput{
			Questions: []Question{{
				ID:             "stage2_question_no_canon_fact",
				Question:       "Stage 1 SMP 中没有 canonFacts，是否允许基于 inferredFacts 建立主线蓝图？",
				Recommendation: "补充或确认至少一个 canon fact 后再生成主线蓝图。",
				Reason:         "Stage 2 要求蓝图阶段目标有 SMP 事实依据。",
				Impact:         []string{"mainline_blueprint.yaml", "blueprint_graph.json"},
				BlockedFields:  []string{"blueprints"},
			}},
		}
	}

	blueprints := make([]Blueprint, 0, len(facts))
	for index, fact := range facts {
		id := fmt.Sprintf("BP_%03d_%s", index+1, slug(materialTitle(fact.Text)))
		nextID := ""
		if index+1 < len(facts) {
			nextID = fmt.Sprintf("BP_%03d_%s", index+2, slug(materialTitle(facts[index+1].Text)))
		}
		entryFrom := []string{}
		if index > 0 {
			entryFrom = []string{blueprints[index-1].ID}
		}
		blueprints = append(blueprints, Blueprint{
			ID:           id,
			Title:        materialTitle(fact.Text),
			Type:         "major_event",
			Entry:        BlueprintEntry{From: entryFrom},
			Purpose:      stagePurpose(payload.Goal, fact.Text),
			CoreConflict: fact.Text,
			MustReveal:   []string{fact.ID},
			Inputs:       BlueprintInput{RequiredFacts: []string{fact.ID}},
			Exits: []BlueprintExit{
				{
					ID:          "success",
					To:          nextID,
					Meaning:     "玩家推动该阶段目标成立",
					Condition:   "核心冲突被解决或获得可推进结论",
					BlocksStory: false,
				},
				{
					ID:          "fail",
					To:          nextID,
					Meaning:     "玩家未完全解决冲突，但产生后果并进入下一阶段",
					Condition:   "核心冲突未解决或代价较高",
					BlocksStory: nextID == "",
				},
			},
			Status:   "ready",
			Evidence: fact.Evidence,
		})
	}
	return BlueprintOutput{Blueprints: blueprints}
}

func localReview(prompt string) BlueprintReview {
	var payload struct {
		Pack       StoryMaterialPack `json:"pack"`
		Blueprints []Blueprint       `json:"blueprints"`
		Graph      BlueprintGraph    `json:"graph"`
	}
	mustUnmarshalPromptJSON(prompt, "输入:", "输出目录:", &payload)

	var review BlueprintReview
	for _, blueprint := range payload.Blueprints {
		if len(blueprint.Evidence) == 0 {
			review.Findings = append(review.Findings, ReviewFinding{
				ID:           "finding_" + blueprint.ID,
				BlueprintID:  blueprint.ID,
				Summary:      "蓝图缺少 SMP evidence。",
				Action:       "needs_confirmation",
				Reason:       "Stage 2 要求每个蓝图有证据链。",
				BlockedSteps: []string{"stage3"},
			})
			review.Questions = append(review.Questions, Question{
				ID:             "question_" + blueprint.ID,
				Question:       "蓝图 " + blueprint.ID + " 缺少证据，是否允许保留？",
				Recommendation: "补充 SMP 证据或删除该蓝图。",
				Reason:         "无证据蓝图不能直接进入 Stage 3。",
				Impact:         []string{blueprint.ID},
				BlockedFields:  []string{"stage3"},
			})
		}
		if len(blueprint.Exits) == 0 {
			review.Findings = append(review.Findings, ReviewFinding{
				ID:           "finding_exit_" + blueprint.ID,
				BlueprintID:  blueprint.ID,
				Summary:      "蓝图缺少出口。",
				Action:       "needs_confirmation",
				Reason:       "Stage 2 蓝图必须单进多出。",
				Evidence:     blueprint.Evidence,
				BlockedSteps: []string{"blueprint_graph"},
			})
		}
	}
	return review
}

func stagePurpose(goal string, fact string) string {
	if strings.TrimSpace(goal) == "" {
		return "围绕 SMP 事实推进主线阶段：" + fact
	}
	return "服务主线目标“" + strings.TrimSpace(goal) + "”： " + fact
}

func materialTitle(text string) string {
	for _, sep := range []string{"：", ":", "-", "—"} {
		if index := strings.Index(text, sep); index > 0 {
			return strings.TrimSpace(text[:index])
		}
	}
	return strings.TrimSpace(text)
}

func slug(text string) string {
	text = strings.TrimSpace(strings.ToLower(text))
	replacer := strings.NewReplacer(" ", "_", "/", "_", "\\", "_", "：", "_", ":", "_", "，", "_", ",", "_")
	text = replacer.Replace(text)
	if text == "" {
		return "stage"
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
