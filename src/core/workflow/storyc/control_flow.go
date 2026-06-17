package storyc

import (
	"context"
	"errors"
	"os"

	"storyc/core/agent"
	"storyc/core/loop"
	"storyc/core/workflow/storyc/stages/stage1"
	"storyc/core/workflow/storyc/stages/stage2"
	"storyc/core/workflow/storyc/stages/stage3"
)

const WorkflowID = "storyc"

const defaultBlueprintGoal = "基于 Stage 1 Story Material Pack 生成完整 Narrative Blueprint。"

var errMissingAgentFactory = errors.New("storyc workflow agent factory is required")
var errInvalidStartStage = errors.New("storyc workflow start stage is invalid")

// AgentFactory 按阶段创建执行 Agent。
type AgentFactory func(stage string) agent.Agent

// StageID 标识控制流中的一个阶段。
type StageID string

const (
	StageMaterialPack StageID = "stage1"
	StageBlueprint    StageID = "stage2"
	StageEventDraft   StageID = "stage3"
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
			StageBlueprint,
			StageEventDraft,
		},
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
	FinalArtifact   string
	EventGroupsPath string
	EventDraftsPath string
}

// Run 执行 storyc 默认控制流：Stage 1 -> Stage 2 -> Stage 3。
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
		case StageBlueprint:
			stageResult, err := stage2.Run(ctx, stage2.Request{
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
			result.Stage2 = stageResult
		case StageEventDraft:
			stageResult, err := stage3.Run(ctx, stage3.Request{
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
			result.Stage3 = stageResult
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
