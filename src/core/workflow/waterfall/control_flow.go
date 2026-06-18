package waterfall

import (
	"context"
	"errors"
	"os"

	"flowc/core/agent"
	"flowc/core/loop"
	"flowc/core/workflow/waterfall/stages/common"
	"flowc/core/workflow/waterfall/stages/stage1"
	"flowc/core/workflow/waterfall/stages/stage2"
	"flowc/core/workflow/waterfall/stages/stage3"
	"flowc/core/workflow/waterfall/stages/stage4"
	"flowc/core/workflow/waterfall/stages/stage5"
	"flowc/core/workflow/waterfall/stages/stage6"
)

const WorkflowID = "waterfall"

var errMissingAgentFactory = errors.New("waterfall workflow agent factory is required")
var errInvalidStartStage = errors.New("waterfall workflow start stage is invalid")

// AgentFactory 按阶段创建执行 Agent。
type AgentFactory func(stage string) agent.Agent

// StageID 标识瀑布编码流程中的一个阶段。
type StageID string

const (
	StageRequirements   StageID = "stage1"
	StageDesign         StageID = "stage2"
	StageTaskPlan       StageID = "stage3"
	StageImplementation StageID = "stage4"
	StageVerification   StageID = "stage5"
	StageDelivery       StageID = "stage6"
)

// ControlFlow 描述瀑布编码流程的阶段顺序。
type ControlFlow struct {
	ID     string
	Stages []StageID
}

// WaterfallControlFlow 返回瀑布编码默认控制流。
func WaterfallControlFlow() ControlFlow {
	return ControlFlow{
		ID: WorkflowID,
		Stages: []StageID{
			StageRequirements,
			StageDesign,
			StageTaskPlan,
			StageImplementation,
			StageVerification,
			StageDelivery,
		},
	}
}

// StageIDs 返回 waterfall 当前可续跑阶段列表。
func StageIDs() []string {
	flow := WaterfallControlFlow()
	ids := make([]string, 0, len(flow.Stages))
	for _, stage := range flow.Stages {
		ids = append(ids, string(stage))
	}
	return ids
}

// StageDisplayNames 返回 waterfall 阶段展示名称。
func StageDisplayNames() map[string]string {
	return map[string]string{
		string(StageRequirements):   "需求整理",
		string(StageDesign):         "方案设计",
		string(StageTaskPlan):       "任务拆分",
		string(StageImplementation): "代码实现",
		string(StageVerification):   "验证检查",
		string(StageDelivery):       "交付整理",
	}
}

// Request 描述一次瀑布编码控制流执行。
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

// Result 返回瀑布编码控制流的阶段产物路径。
type Result struct {
	Flow          ControlFlow
	RunID         string
	Stage1        *common.Result
	Stage2        *common.Result
	Stage3        *common.Result
	Stage4        *common.Result
	Stage5        *common.Result
	Stage6        *common.Result
	FinalArtifact string
}

// Run 执行瀑布编码默认控制流。
func Run(ctx context.Context, req Request) (*Result, error) {
	return runControlFlow(ctx, WaterfallControlFlow(), req)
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
		stageReq := common.Request{
			WorkDir:      workDir,
			Sources:      req.Sources,
			RunID:        runID,
			Agent:        req.NewAgent(string(stage)),
			Model:        req.Model,
			MaxIteration: req.MaxIteration,
			UserInput:    req.UserInput,
			Ask:          req.Ask,
		}
		stageResult, err := runStage(ctx, stage, stageReq)
		if err != nil {
			return nil, err
		}
		assignStageResult(result, stage, stageResult)
		result.FinalArtifact = stageResult.ArtifactPath
	}
	return result, nil
}

func runStage(ctx context.Context, stage StageID, req common.Request) (*common.Result, error) {
	switch stage {
	case StageRequirements:
		return stage1.Run(ctx, req)
	case StageDesign:
		return stage2.Run(ctx, req)
	case StageTaskPlan:
		return stage3.Run(ctx, req)
	case StageImplementation:
		return stage4.Run(ctx, req)
	case StageVerification:
		return stage5.Run(ctx, req)
	case StageDelivery:
		return stage6.Run(ctx, req)
	}
	return nil, errInvalidStartStage
}

func assignStageResult(result *Result, stage StageID, stageResult *common.Result) {
	switch stage {
	case StageRequirements:
		result.Stage1 = stageResult
	case StageDesign:
		result.Stage2 = stageResult
	case StageTaskPlan:
		result.Stage3 = stageResult
	case StageImplementation:
		result.Stage4 = stageResult
	case StageVerification:
		result.Stage5 = stageResult
	case StageDelivery:
		result.Stage6 = stageResult
	}
}

func normalizeStartStage(flow ControlFlow, stage StageID) (StageID, error) {
	if stage == "" {
		stage = StageRequirements
	}
	for _, candidate := range flow.Stages {
		if candidate == stage {
			return stage, nil
		}
	}
	return "", errInvalidStartStage
}
