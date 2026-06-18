package storyc

import (
	"context"
	"errors"
	"os"

	"flowc/core/agent"
	"flowc/core/loop"
	"flowc/core/workflow/storyc/stages/stage1"
	"flowc/core/workflow/storyc/stages/stage2"
	"flowc/core/workflow/storyc/stages/stage3"
	"flowc/core/workflow/storyc/stages/stage4"
)

const WorkflowID = "storyc"

const defaultBlueprintGoal = "基于 Stage 1 Story Material Pack 和 Stage 2 Story Structure Plan 生成完整 Narrative Blueprint。"

var errMissingAgentFactory = errors.New("storyc workflow agent factory is required")
var errInvalidStartStage = errors.New("storyc workflow start stage is invalid")

// AgentFactory 按阶段创建执行 Agent。
type AgentFactory func(stage string) agent.Agent

// StageID 标识控制流中的一个阶段。
type StageID string

const (
	StageMaterialPack StageID = "stage1"
	StageStructure    StageID = "stage2"
	StageBlueprint    StageID = "stage3"
	StageEventDraft   StageID = "stage4"
)

// ControlFlow 描述一个由多个 Stage 顺序组成的控制流。
type ControlFlow struct {
	ID     string
	Stages []StageID
}

// StoryControlFlow 返回 storyc 默认控制流。
func StoryControlFlow() ControlFlow {
	return ControlFlow{
		ID: WorkflowID,
		Stages: []StageID{
			StageMaterialPack,
			StageStructure,
			StageBlueprint,
			StageEventDraft,
		},
	}
}

// StageIDs 返回 storyc 当前可续跑阶段列表。
func StageIDs() []string {
	flow := StoryControlFlow()
	ids := make([]string, 0, len(flow.Stages))
	for _, stage := range flow.Stages {
		ids = append(ids, string(stage))
	}
	return ids
}

// StageDisplayNames 返回 storyc 阶段展示名称。
func StageDisplayNames() map[string]string {
	return map[string]string{
		string(StageMaterialPack): "材料整理",
		string(StageStructure):    "故事结构",
		string(StageBlueprint):    "叙事蓝图",
		string(StageEventDraft):   "事件图生成",
	}
}

// Request 描述一次 storyc 控制流执行。
type Request struct {
	WorkDir      string
	Sources      []string
	StartStage   StageID
	RunID        string
	NewAgent     AgentFactory
	Model        string
	MaxIteration int
	UserInput    loop.UserInputFunc
	Ask          bool
}

// Result 返回 storyc 控制流的阶段产物路径。
type Result struct {
	Flow            ControlFlow
	RunID           string
	Stage1          *stage1.Result
	Stage2          *stage2.Result
	Stage3          *stage3.Result
	Stage4          *stage4.Result
	FinalArtifact   string
	EventGroupsPath string
	EventDraftsPath string
}

// Run 执行 storyc 默认控制流：Stage 1 -> Stage 2 -> Stage 3 -> Stage 4。
func Run(ctx context.Context, req Request) (*Result, error) {
	return runControlFlow(ctx, StoryControlFlow(), req)
}

func runControlFlow(ctx context.Context, flow ControlFlow, req Request) (*Result, error) {
	if req.NewAgent == nil {
		return nil, errMissingAgentFactory
	}
	startStage, err := normalizeStartStage(flow, req.StartStage)
	if err != nil {
		return nil, err
	}
	workDir := req.WorkDir
	if workDir == "" {
		current, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		workDir = current
	}

	result := &Result{Flow: flow}
	runID := req.RunID
	if runID == "" {
		runID = loop.NewRunID()
	}
	result.RunID = runID
	started := false
	for _, stage := range flow.Stages {
		if stage == startStage {
			started = true
		}
		if !started {
			continue
		}
		switch stage {
		case StageMaterialPack:
			stageResult, err := stage1.Run(ctx, stage1.Request{
				WorkDir: workDir,
				Sources: req.Sources,
				RunID:   runID,
				NewAgent: func(role string) agent.Agent {
					return req.NewAgent(stage1AgentName(role))
				},
				Model:        req.Model,
				MaxIteration: req.MaxIteration,
				UserInput:    req.UserInput,
				Ask:          req.Ask,
			})
			if err != nil {
				return nil, err
			}
			result.Stage1 = stageResult
		case StageStructure:
			stageResult, err := stage2.Run(ctx, stage2.Request{
				WorkDir:      workDir,
				RunID:        runID,
				Agent:        req.NewAgent(string(stage)),
				Model:        req.Model,
				MaxIteration: req.MaxIteration,
				UserInput:    req.UserInput,
				Ask:          req.Ask,
			})
			if err != nil {
				return nil, err
			}
			result.Stage2 = stageResult
		case StageBlueprint:
			stageResult, err := stage3.Run(ctx, stage3.Request{
				WorkDir:      workDir,
				Goal:         defaultBlueprintGoal,
				RunID:        runID,
				Agent:        req.NewAgent(string(stage)),
				Model:        req.Model,
				MaxIteration: req.MaxIteration,
				UserInput:    req.UserInput,
				Ask:          req.Ask,
			})
			if err != nil {
				return nil, err
			}
			result.Stage3 = stageResult
		case StageEventDraft:
			stageResult, err := stage4.Run(ctx, stage4.Request{
				WorkDir:      workDir,
				RunID:        runID,
				Agent:        req.NewAgent(string(stage)),
				Model:        req.Model,
				MaxIteration: req.MaxIteration,
				UserInput:    req.UserInput,
				Ask:          req.Ask,
			})
			if err != nil {
				return nil, err
			}
			result.Stage4 = stageResult
			result.EventGroupsPath = stageResult.EventGroupsPath
			result.EventDraftsPath = stageResult.EventDraftsPath
			result.FinalArtifact = stageResult.EventGroupsPath
		}
	}
	return result, nil
}

func stage1AgentName(role string) string {
	return string(StageMaterialPack) + ":" + role
}

func normalizeStartStage(flow ControlFlow, stage StageID) (StageID, error) {
	if stage == "" {
		stage = StageMaterialPack
	}
	for _, candidate := range flow.Stages {
		if candidate == stage {
			return stage, nil
		}
	}
	return "", errInvalidStartStage
}
