package loop

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"storyc/core/agent"
)

var errMissingAgent = errors.New("loop agent is required")
var errMissingWorkflowID = errors.New("loop workflow id is required")
var errEmptyUserInput = errors.New("ask_user answer is required")

// Engine 执行 Goal -> Draft -> Evaluation -> Loop Decision 的公共循环。
type Engine struct {
	Agent           agent.Agent
	EvaluationAgent agent.Agent
	DecisionAgent   agent.Agent

	Model         string
	MaxIteration  int
	Options       map[string]string
	DeveloperNote string
	UserInput     UserInputFunc
	AskUser       bool
}

// RunRequest 描述一次 Loop Engine 执行。
type RunRequest struct {
	Goal       Goal
	Evaluation Evaluation
	Context    GoalContext
	WorkflowID string

	SessionID           string
	EvaluationSessionID string
	DecisionSessionID   string
}

// RunResult 描述 Loop Engine 的最终决策和全部轮次。
type RunResult struct {
	Action              LoopAction
	Decision            LoopDecision
	Iterations          []Iteration
	SessionID           string
	EvaluationSessionID string
	DecisionSessionID   string
}

// Run 执行公共循环，直到完成、失败、需要开发者澄清或达到最大轮次。
func (e Engine) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	if e.Agent == nil {
		return nil, errMissingAgent
	}
	if req.WorkflowID == "" {
		return nil, errMissingWorkflowID
	}
	iterationLimit := e.MaxIteration
	if iterationLimit == 0 {
		iterationLimit = 1
	}

	result := &RunResult{
		SessionID:           req.SessionID,
		EvaluationSessionID: req.EvaluationSessionID,
		DecisionSessionID:   req.DecisionSessionID,
	}
	developerAnswer := e.DeveloperNote
	req.Context = prepareRunContext(req.Context)

	for attempt := 1; attempt <= iterationLimit; attempt++ {
		goalCtx := req.Context
		goalCtx.Attempt = attempt
		goalCtx.DeveloperAnswer = developerAnswer
		goalCtx.AgentRole = "goal"
		goalCtx.WorkflowID = req.WorkflowID
		goalCtx.AgentRecordPath = agentRecordPath(goalCtx.AgentRecordDir, req.WorkflowID, attempt, goalCtx.AgentRole)
		if err := os.MkdirAll(goalCtx.AgentRecordDir, 0o755); err != nil {
			return nil, err
		}
		prompt := e.goalPrompt(req.Goal, goalCtx, result.Iterations)
		roundDir := filepath.Join(goalCtx.WorkDir, goalCtx.RuntimeDir, "runs", req.WorkflowID, fmt.Sprintf("round_%03d", attempt))
		if err := os.MkdirAll(roundDir, 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(roundDir, "goal.md"), []byte(prompt), 0o644); err != nil {
			return nil, err
		}

		task, err := e.Agent.Run(ctx, agent.TaskRequest{
			Prompt:    prompt,
			SessionID: result.SessionID,
			WorkDir:   goalCtx.WorkDir,
			Model:     e.Model,
			OutputDir: goalCtx.OutputDir,
			Options:   e.Options,
		})
		if err != nil {
			task = taskResultFromAgentError(task, result.SessionID, "Goal Agent", err)
		}
		if task.SessionID != "" {
			result.SessionID = task.SessionID
		}
		if err := writeDraftFiles(roundDir, task); err != nil {
			return nil, err
		}

		var evaluation EvaluationResult
		if err != nil {
			evaluation = agentExecutionFailedEvaluation(req.Evaluation, "Goal Agent", err)
		} else {
			evaluation, err = e.runEvaluation(ctx, req, goalCtx, prompt, task, result)
			if err != nil {
				return nil, err
			}
		}
		if err := os.WriteFile(filepath.Join(roundDir, "evaluation.md"), []byte(evaluation.Text), 0o644); err != nil {
			return nil, err
		}

		var decision LoopDecision
		if err != nil {
			decision = agentExecutionFailedDecision("Goal Agent", err)
		} else if isAgentExecutionFailedEvaluation(evaluation, "Evaluation Agent") {
			decision = agentExecutionFailedDecision("Evaluation Agent", errors.New("详见本轮 evaluation.md"))
		} else {
			decision, err = e.runDecision(ctx, req, prompt, evaluation, result, developerAnswer)
			if err != nil {
				return nil, err
			}
		}
		if err := os.WriteFile(filepath.Join(roundDir, "loop_decision.md"), []byte(formatDecision(decision)), 0o644); err != nil {
			return nil, err
		}

		iteration := Iteration{
			Index:      attempt,
			GoalName:   req.Goal.Name(),
			Prompt:     prompt,
			TaskResult: *task,
			Evaluation: evaluation,
			Decision:   decision,
		}
		result.Iterations = append(result.Iterations, iteration)
		result.Action = decision.Action
		result.Decision = decision

		if decision.Action == LoopActionAskUser && e.UserInput != nil && attempt < iterationLimit {
			answer, err := e.UserInput(ctx, UserInputRequest{
				GoalName:          req.Goal.Name(),
				Attempt:           attempt,
				Reason:            decision.Reason,
				Question:          decision.Question,
				RecommendedAnswer: decision.RecommendedAnswer,
			})
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(answer) == "" {
				return nil, errEmptyUserInput
			}
			developerAnswer = answer
			continue
		}
		if decision.Action == LoopActionDone || decision.Action == LoopActionAskUser || decision.Action == LoopActionFailed {
			return result, nil
		}
	}

	result.Action = LoopActionFailed
	result.Decision = LoopDecision{Action: LoopActionFailed, Reason: "达到最大循环轮次。"}
	return result, nil
}

func taskResultFromAgentError(task *agent.TaskResult, sessionID string, role string, err error) *agent.TaskResult {
	if task == nil {
		task = &agent.TaskResult{SessionID: sessionID}
	}
	if task.SessionID == "" {
		task.SessionID = sessionID
	}
	failureText := agentExecutionFailedText(role, err)
	if strings.TrimSpace(task.LastMessage) == "" {
		task.LastMessage = failureText
	} else {
		task.LastMessage += "\n\n" + failureText
	}
	if strings.TrimSpace(task.RawError) == "" {
		task.RawError = err.Error()
	}
	return task
}

func agentExecutionFailedText(role string, err error) string {
	return fmt.Sprintf("%s 执行失败，当前问题进入下一轮修复。\n\n错误：\n%s", role, err.Error())
}

func agentExecutionFailedEvaluation(evaluation Evaluation, role string, err error) EvaluationResult {
	text := "RESULT: needs_revision\n\n" + agentExecutionFailedText(role, err) + "\n"
	return EvaluationResult{
		Name:    evaluation.Name(),
		Text:    text,
		Status:  EvaluationStatusNeedsRevision,
		Metrics: evaluation.Metrics(),
	}
}

func isAgentExecutionFailedEvaluation(evaluation EvaluationResult, role string) bool {
	return strings.Contains(evaluation.Text, role+" 执行失败")
}

func agentExecutionFailedDecision(role string, err error) LoopDecision {
	return LoopDecision{
		Action: LoopActionRevise,
		Reason: fmt.Sprintf("%s 执行失败，进入下一轮修复：%s", role, err.Error()),
	}
}

func writeDraftFiles(roundDir string, task *agent.TaskResult) error {
	draft := taskText(*task)
	if err := os.WriteFile(filepath.Join(roundDir, "draft.md"), []byte(draft), 0o644); err != nil {
		return err
	}
	raw := task.RawOutput
	if task.RawError != "" {
		raw += "\n\nSTDERR:\n" + task.RawError
	}
	return os.WriteFile(filepath.Join(roundDir, "agent_raw_output.txt"), []byte(raw), 0o644)
}

func taskText(task agent.TaskResult) string {
	if task.LastMessage != "" {
		return task.LastMessage
	}
	return task.RawOutput
}

func formatDecision(decision LoopDecision) string {
	text := "DECISION: " + string(decision.Action)
	if decision.Reason != "" {
		text += "\n\nREASON:\n" + decision.Reason
	}
	if decision.Question != "" {
		text += "\n\nQUESTION:\n" + decision.Question
	}
	if decision.RecommendedAnswer != "" {
		text += "\n\nRECOMMENDED_ANSWER:\n" + decision.RecommendedAnswer
	}
	return text + "\n"
}

func revisionGoalContext(ctx GoalContext, history []Iteration) string {
	if len(history) == 0 {
		return ""
	}
	previous := history[len(history)-1]
	var builder strings.Builder
	builder.WriteString("循环修订上下文：\n")
	builder.WriteString(fmt.Sprintf("- 当前是第 %d 轮执行，不是首次执行。\n", ctx.Attempt))
	builder.WriteString("- 上一轮已经完成过生成任务，但审查发现问题；本轮应基于既有目标产物修正，不要当作全新任务重复生成。\n")
	if ctx.Artifact.Path != "" {
		builder.WriteString("- 目标产物路径：")
		builder.WriteString(ctx.Artifact.Path)
		builder.WriteByte('\n')
	}
	builder.WriteString("- 上一轮决策：")
	builder.WriteString(string(previous.Decision.Action))
	if previous.Decision.Reason != "" {
		builder.WriteString("；原因：")
		builder.WriteString(previous.Decision.Reason)
	}
	builder.WriteByte('\n')
	if ctx.DeveloperAnswer != "" {
		builder.WriteString("- 开发者补充：")
		builder.WriteString(ctx.DeveloperAnswer)
		builder.WriteByte('\n')
	}
	builder.WriteString("\n上一轮审查发现的问题：\n")
	builder.WriteString(previous.Evaluation.Text)
	builder.WriteString("\n\n上一轮生成 Agent 输出摘要：\n")
	builder.WriteString(taskText(previous.TaskResult))
	builder.WriteString("\n\n请先读取目标产物和上一轮审查问题，只修正被指出的问题，并保持已正确内容稳定。\n\n")
	return builder.String()
}

func (e Engine) runEvaluation(ctx context.Context, req RunRequest, goalCtx GoalContext, prompt string, task *agent.TaskResult, result *RunResult) (EvaluationResult, error) {
	evaluationCtx := EvaluationContext{
		GoalName:        req.Goal.Name(),
		GoalPrompt:      prompt,
		WorkDir:         goalCtx.WorkDir,
		RuntimeDir:      goalCtx.RuntimeDir,
		OutputDir:       goalCtx.OutputDir,
		Artifact:        goalCtx.Artifact,
		RunID:           goalCtx.RunID,
		AgentRecordDir:  goalCtx.AgentRecordDir,
		AgentRecordPath: agentRecordPath(goalCtx.AgentRecordDir, req.WorkflowID, goalCtx.Attempt, "evaluation"),
		AgentRole:       "evaluation",
		WorkflowID:      req.WorkflowID,
		DraftResult:     task,
		History:         result.Iterations,
	}
	evaluationAgent := e.EvaluationAgent
	if evaluationAgent == nil {
		evaluationAgent = e.Agent
	}
	evaluationTask, err := evaluationAgent.Run(ctx, agent.TaskRequest{
		Prompt:    e.evaluationPrompt(req.Evaluation, evaluationCtx),
		SessionID: result.EvaluationSessionID,
		WorkDir:   goalCtx.WorkDir,
		Model:     e.Model,
		OutputDir: goalCtx.OutputDir,
		Options:   e.Options,
	})
	if err != nil {
		if evaluationTask != nil && evaluationTask.SessionID != "" {
			result.EvaluationSessionID = evaluationTask.SessionID
		}
		return agentExecutionFailedEvaluation(req.Evaluation, "Evaluation Agent", err), nil
	}
	if evaluationTask.SessionID != "" {
		result.EvaluationSessionID = evaluationTask.SessionID
	}
	text := evaluationTask.LastMessage
	if text == "" {
		text = evaluationTask.RawOutput
	}
	return EvaluationResult{
		Name:    req.Evaluation.Name(),
		Text:    text,
		Status:  parseEvaluationStatus(text),
		Metrics: req.Evaluation.Metrics(),
	}, nil
}

func (e Engine) runDecision(ctx context.Context, req RunRequest, prompt string, evaluation EvaluationResult, result *RunResult, developerAnswer string) (LoopDecision, error) {
	decisionAgent := e.DecisionAgent
	if decisionAgent == nil {
		decisionAgent = e.Agent
	}
	decisionTask, err := decisionAgent.Run(ctx, agent.TaskRequest{
		Prompt:    storycAgentPrompt(agentPromptContext{WorkDir: req.Context.WorkDir, RuntimeDir: req.Context.RuntimeDir, OutputDir: req.Context.OutputDir, RunID: req.Context.RunID, WorkflowID: req.WorkflowID, AgentRecordDir: req.Context.AgentRecordDir, AgentRecordPath: agentRecordPath(req.Context.AgentRecordDir, req.WorkflowID, len(result.Iterations)+1, "decision"), AgentRole: "decision"}) + decisionPrompt(LoopContext{GoalName: req.Goal.Name(), GoalPrompt: prompt, EvaluationResult: evaluation, History: result.Iterations, DeveloperAnswer: developerAnswer}),
		SessionID: result.DecisionSessionID,
		WorkDir:   req.Context.WorkDir,
		Model:     e.Model,
		OutputDir: req.Context.OutputDir,
		Options:   e.Options,
	})
	if err != nil {
		if decisionTask != nil && decisionTask.SessionID != "" {
			result.DecisionSessionID = decisionTask.SessionID
		}
		return agentExecutionFailedDecision("Loop Decision Agent", err), nil
	}
	if decisionTask.SessionID != "" {
		result.DecisionSessionID = decisionTask.SessionID
	}
	text := decisionTask.LastMessage
	if text == "" {
		text = decisionTask.RawOutput
	}
	return parseLoopDecision(text), nil
}

func (e Engine) evaluationPrompt(evaluation Evaluation, ctx EvaluationContext) string {
	prompt := storycAgentPrompt(agentPromptContext{WorkDir: ctx.WorkDir, RuntimeDir: ctx.RuntimeDir, OutputDir: ctx.OutputDir, RunID: ctx.RunID, WorkflowID: ctx.WorkflowID, AgentRecordDir: ctx.AgentRecordDir, AgentRecordPath: ctx.AgentRecordPath, AgentRole: ctx.AgentRole}) + evaluation.BuildPrompt(ctx)
	if !e.AskUser {
		return prompt
	}
	return prompt + askUserEvaluationPolicy()
}

func (e Engine) goalPrompt(goal Goal, ctx GoalContext, history []Iteration) string {
	return storycAgentPrompt(agentPromptContext{WorkDir: ctx.WorkDir, RuntimeDir: ctx.RuntimeDir, OutputDir: ctx.OutputDir, RunID: ctx.RunID, WorkflowID: ctx.WorkflowID, AgentRecordDir: ctx.AgentRecordDir, AgentRecordPath: ctx.AgentRecordPath, AgentRole: ctx.AgentRole}) + revisionGoalContext(ctx, history) + goal.BuildPrompt(ctx)
}

type agentPromptContext struct {
	WorkDir         string
	RuntimeDir      string
	OutputDir       string
	RunID           string
	WorkflowID      string
	AgentRecordDir  string
	AgentRecordPath string
	AgentRole       string
}

func storycAgentPrompt(ctx agentPromptContext) string {
	return fmt.Sprintf(`storyc 运行上下文：
- 你是 storyc 工程当前流程中的 Agent，正在由 storyc CLI 调度执行。
- 当前工作目录：%s
- 当前 workflow 运行目录：%s
- 当前输出目录：%s
- 本次程序执行 run_id：%s
- 当前 workflow_id：%s
- 当前 Agent 角色：%s
- 本次程序执行记录目录：%s
- 当前 Agent 执行记录文件：%s
- 当前 workflow 运行目录用于保存阶段产物、验证记录和 loop 过程；不要把它当作用户原始输入目录，也不要把其中 runs/ 的过程文件当作待总结的业务素材。
- 如果当前任务是 Goal 生成或修正，才以本轮 Goal 指定的输出目录和目标文件为准。
- 可以读取本次程序执行记录目录中的既有 Markdown，了解同一 run_id 下之前 Agent 的执行摘要。
- 当前 Agent 执行结束前，必须向“当前 Agent 执行记录文件”写入一份简短 Markdown 总结，记录 run_id、workflow_id、Agent 角色、完成内容、关键产物、验证/决策结果和后续提示。
- 执行记录只写摘要，不复制大段业务产物正文，不替代正式阶段产物。

`, ctx.WorkDir, ctx.RuntimeDir, ctx.OutputDir, ctx.RunID, ctx.WorkflowID, ctx.AgentRole, ctx.AgentRecordDir, ctx.AgentRecordPath)
}

func prepareRunContext(ctx GoalContext) GoalContext {
	if ctx.RunID == "" {
		ctx.RunID = NewRunID()
	}
	if ctx.RuntimeDir == "" {
		ctx.RuntimeDir = ".storyc"
	}
	if ctx.AgentRecordDir == "" {
		workDir := ctx.WorkDir
		if workDir == "" {
			workDir = "."
		}
		ctx.AgentRecordDir = filepath.Join(workDir, ctx.RuntimeDir, "agent_records", ctx.RunID)
	}
	return ctx
}

func agentRecordPath(recordDir string, workflowID string, attempt int, role string) string {
	return filepath.Join(recordDir, fmt.Sprintf("%s_round_%03d_%s.md", safeRecordName(workflowID), attempt, safeRecordName(role)))
}

func safeRecordName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "agent"
	}
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", " ", "_")
	return replacer.Replace(value)
}

func NewRunID() string {
	data := make([]byte, 8)
	if _, err := rand.Read(data); err == nil {
		return "run_" + hex.EncodeToString(data)
	}
	return fmt.Sprintf("run_%d", time.Now().UnixNano())
}

func askUserEvaluationPolicy() string {
	return `

开发者人工澄清要求：
- 如果发现任何疑问、冲突、不确定信息、证据不足、需求边界不清、实现取舍无法自动确定，必须返回 RESULT: ask_user。
- 不要替开发者静默决定这些问题，也不要用推测结论绕过人工确认。
- 返回 ask_user 时必须提供 QUESTION 和 RECOMMENDED_ANSWER。
- QUESTION 必须在 500 字以内，展示完整但精炼的问题视图：当前场景、卡住原因、需要开发者确认的唯一决策点。
- QUESTION 不要出现“沿用 Stage 3”“进入 Stage 4”这类只有内部流程才懂的表述；请改成用户能感知的产物、代码范围、交付形态或业务取舍。
- RECOMMENDED_ANSWER 必须给出可直接采用的建议，并说明主要优点和代价，便于开发者快速输入。
- RECOMMENDED_ANSWER 同样不要依赖内部阶段编号或流水线术语。
- 输出格式如下：

RESULT: ask_user

QUESTION:
当前场景、卡住原因，以及需要开发者确认的唯一决策点。

RECOMMENDED_ANSWER:
推荐方案，以及主要优点和代价。
`
}
