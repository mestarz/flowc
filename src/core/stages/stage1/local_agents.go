package stage1

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"storyc/core/agent"
)

// LocalAgent 提供不依赖外部模型的 Stage 1 基线实现。
type LocalAgent struct{}

func NewLocalAgent() LocalAgent {
	return LocalAgent{}
}

func (a LocalAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	_ = ctx
	var output any
	switch {
	case strings.Contains(req.Prompt, "审查 Agent"):
		output = localReview(req.Prompt)
	case strings.Contains(req.Prompt, "拆分 Agent"):
		output = localSplit(req.Prompt)
	default:
		output = localResolveConflicts(req.Prompt)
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

func localSplit(prompt string) SplitOutput {
	var chunk Chunk
	mustUnmarshalPromptJSON(prompt, "输入 chunk:", "输出目录:", &chunk)

	output := SplitOutput{ChunkID: chunk.ID}
	lines := sourceLines(chunk.Text)
	for index, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		source, lineNumber := chunkSourceLine(chunk, index)
		evidence := Evidence{
			Text:       line,
			Source:     source,
			Lines:      []int{lineNumber, lineNumber},
			Confidence: "high",
		}
		item := MaterialItem{
			Name:       materialName(line),
			Summary:    line,
			Evidence:   []Evidence{evidence},
			Confidence: "high",
		}
		switch {
		case hasAny(line, "角色", "人物"):
			output.Characters = append(output.Characters, item)
		case hasAny(line, "阵营", "组织"):
			output.Factions = append(output.Factions, item)
		case hasAny(line, "地点", "场景", "城市", "区域"):
			output.Locations = append(output.Locations, item)
		case hasAny(line, "世界规则", "规则", "法则"):
			output.WorldRules = append(output.WorldRules, item)
		case hasAny(line, "主题", "母题"):
			output.Themes = append(output.Themes, item)
		case hasAny(line, "目标", "想要", "动机"):
			output.CharacterGoals = append(output.CharacterGoals, item)
		case hasAny(line, "禁忌", "不能", "禁止"):
			output.Taboos = append(output.Taboos, item)
		}

		fact := MaterialFact{
			ID:         fmt.Sprintf("%s_fact_%04d", chunk.ID, lineNumber),
			Text:       line,
			Kind:       factKind(source, line),
			Evidence:   []Evidence{evidence},
			Confidence: "high",
		}
		switch fact.Kind {
		case "legacy":
			output.LegacyFacts = append(output.LegacyFacts, fact)
		case "inferred":
			output.InferredFacts = append(output.InferredFacts, fact)
		default:
			output.CandidateFacts = append(output.CandidateFacts, fact)
		}

		if hasAny(line, "？", "?", "待确认", "不确定", "冲突") {
			output.QuestionClues = append(output.QuestionClues, Question{
				ID:             fmt.Sprintf("%s_question_%04d", chunk.ID, lineNumber),
				Question:       line,
				Recommendation: "请确认该材料是否作为 canon。",
				Reason:         "材料中包含疑问或待确认信号。",
				Impact:         []string{"canonFacts", "inferredFacts"},
				Evidence:       []Evidence{evidence},
				BlockedFields:  []string{"canonFacts"},
			})
		}
	}
	return output
}

func chunkSourceLine(chunk Chunk, lineIndex int) (string, int) {
	if len(chunk.Parts) == 0 {
		return chunk.Source, chunk.StartLine + lineIndex
	}
	for _, part := range chunk.Parts {
		textLine := lineIndex + 1
		if textLine >= part.TextStartLine && textLine <= part.TextEndLine {
			return part.Source, part.StartLine + textLine - part.TextStartLine
		}
	}
	last := chunk.Parts[len(chunk.Parts)-1]
	return last.Source, last.EndLine
}

func localReview(prompt string) ReviewOutput {
	var splits []SplitOutput
	mustUnmarshalPromptJSON(prompt, "拆分结果:", "输出目录:", &splits)

	var review ReviewOutput
	seenCanon := map[string]MaterialFact{}
	for _, split := range splits {
		for _, fact := range split.CandidateFacts {
			key := materialName(fact.Text)
			seenCanon[key] = fact
		}
		for _, fact := range split.LegacyFacts {
			key := materialName(fact.Text)
			if canon, ok := seenCanon[key]; ok && canon.Text != fact.Text {
				review.Conflicts = append(review.Conflicts, conflictForFacts(len(review.Conflicts)+1, canon, fact))
			}
		}
		review.Findings = append(review.Findings, reviewEvidence(split)...)
	}
	return review
}

func localResolveConflicts(prompt string) ConflictOutput {
	var payload struct {
		Splits []SplitOutput `json:"splits"`
		Review ReviewOutput  `json:"review"`
	}
	mustUnmarshalPromptJSON(prompt, "材料与审查结果:", "输出目录:", &payload)

	var output ConflictOutput
	for _, conflict := range payload.Review.Conflicts {
		resolved := conflict
		if canonSide, ok := canonConflictSide(conflict); ok {
			resolved.Status = "resolved"
			resolved.Resolution = "canon 文档优先于 legacy 材料。"
			output.ResolvedDecisions = append(output.ResolvedDecisions, Decision{
				ID:       "decision_" + conflict.ID,
				Text:     canonSide.Text,
				Reason:   resolved.Resolution,
				Evidence: canonSide.Evidence,
			})
			output.Conflicts = append(output.Conflicts, resolved)
			continue
		}
		resolved.Status = "unresolved"
		output.Conflicts = append(output.Conflicts, resolved)
		output.Questions = append(output.Questions, Question{
			ID:             "question_" + conflict.ID,
			Question:       conflict.Summary,
			Recommendation: "请指定哪一侧作为 canon。",
			Reason:         "冲突材料无法根据 canon/legacy 优先级自动解决。",
			Impact:         []string{"canonFacts", "legacyFacts", "conflicts"},
			Evidence:       conflict.Evidence,
			BlockedFields:  []string{"canonFacts"},
		})
	}
	return output
}

func reviewEvidence(split SplitOutput) []ReviewFinding {
	var findings []ReviewFinding
	for _, fact := range append(append(split.CandidateFacts, split.InferredFacts...), split.LegacyFacts...) {
		if len(fact.Evidence) == 0 {
			findings = append(findings, ReviewFinding{
				ID:            "finding_" + fact.ID,
				TargetID:      fact.ID,
				Summary:       "材料缺少 evidence。",
				Action:        "reject",
				Reason:        "Stage 1 要求所有事实可追溯。",
				BlockedFields: []string{"storyMaterialPack"},
			})
		}
	}
	return findings
}

func conflictForFacts(index int, canon MaterialFact, legacy MaterialFact) Conflict {
	evidence := append([]Evidence{}, canon.Evidence...)
	evidence = append(evidence, legacy.Evidence...)
	return Conflict{
		ID:      fmt.Sprintf("conflict_%04d", index),
		Summary: "canon 与 legacy 材料存在差异：" + materialName(canon.Text),
		Status:  "open",
		Options: []ConflictSide{
			{Text: canon.Text, Priority: "canon", Evidence: canon.Evidence},
			{Text: legacy.Text, Priority: "legacy", Evidence: legacy.Evidence},
		},
		Evidence: evidence,
	}
}

func canonConflictSide(conflict Conflict) (ConflictSide, bool) {
	for _, option := range conflict.Options {
		if option.Priority == "canon" {
			return option, true
		}
	}
	return ConflictSide{}, false
}

func mustUnmarshalPromptJSON(prompt string, startMarker string, endMarker string, out any) {
	start := strings.Index(prompt, startMarker)
	if start == -1 {
		panic("prompt missing start marker")
	}
	start += len(startMarker)
	end := strings.Index(prompt[start:], endMarker)
	if end == -1 {
		panic("prompt missing end marker")
	}
	text := strings.TrimSpace(prompt[start : start+end])
	if err := json.Unmarshal([]byte(text), out); err != nil {
		panic(err)
	}
}

func factKind(source string, line string) string {
	sourceName := strings.ToLower(filepath.Base(source))
	switch {
	case hasAny(sourceName, "legacy", "old", "lua") || hasAny(line, "legacy", "旧草稿", "旧 lua", "旧Lua", "旧设定"):
		return "legacy"
	case hasAny(line, "推断", "可能", "猜测"):
		return "inferred"
	default:
		return "canon"
	}
}

func materialName(line string) string {
	for _, sep := range []string{"：", ":", "-", "—"} {
		if index := strings.Index(line, sep); index > 0 {
			return strings.TrimSpace(line[:index])
		}
	}
	return line
}

func hasAny(text string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}
