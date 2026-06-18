package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"flowc/core/agent"
)

type statusAgent struct {
	stage     string
	agentName string
	inner     agent.Agent
	writer    io.Writer
	mu        sync.Mutex
	nextID    atomic.Int64
}

func newStatusAgent(stage string, agentName string, inner agent.Agent) agent.Agent {
	return &statusAgent{
		stage:     stage,
		agentName: agentName,
		inner:     inner,
		writer:    os.Stderr,
	}
}

func (a *statusAgent) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	taskID := a.nextID.Add(1)
	taskName := agentTaskName(req.Prompt)
	phase := agentTaskPhase(taskName)
	startedAt := time.Now()
	a.print("")
	a.print("%s %s %s %s", phaseTag(phase), color(a.stage, ansiDim), taskName, color(fmt.Sprintf("#%d agent=%s", taskID, a.agentName), ansiGray))

	result, err := a.inner.Run(ctx, req)
	elapsed := time.Since(startedAt).Round(time.Millisecond)
	if err != nil {
		a.print("  %s %s", color("[FAIL]", ansiRed), err)
		a.print("  %s %s", color("[TIME]", ansiGray), elapsed)
		return nil, reportedError{err: err}
	}
	if result.SessionID != "" {
		a.print("  %s %s %s", color("[DONE]", ansiGreen), elapsed, color("session="+result.SessionID, ansiGray))
		return result, nil
	}
	a.print("  %s %s", color("[DONE]", ansiGreen), elapsed)
	return result, nil
}

type reportedError struct {
	err error
}

func (e reportedError) Error() string {
	return e.err.Error()
}

func (e reportedError) Unwrap() error {
	return e.err
}

func (a *statusAgent) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	return a.inner.Status(ctx, req)
}

func (a *statusAgent) print(format string, args ...any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	fmt.Fprintf(a.writer, format+"\n", args...)
}

func agentTaskName(prompt string) string {
	switch {
	case strings.Contains(prompt, "请基于 Goal、审查结果"):
		return "loop-decision"
	case strings.Contains(prompt, "请审查 Stage"):
		return "evaluation"
	case strings.Contains(prompt, "Stage 1 材料整理 Agent"):
		return "material-pack"
	case strings.Contains(prompt, "Stage 2 故事结构规划 Agent"):
		return "story-structure"
	case strings.Contains(prompt, "Stage 3 蓝图生成 Agent"):
		return "blueprint"
	case strings.Contains(prompt, "Stage 4 事件图生成 Agent"):
		return "event-graph"
	case strings.Contains(prompt, "开发者自定义验证目标"):
		return "custom-evaluation"
	case strings.Contains(prompt, "开发者自定义目标"):
		return "custom-goal"
	default:
		return "agent-task"
	}
}

func agentTaskPhase(taskName string) string {
	switch taskName {
	case "evaluation", "custom-evaluation":
		return "CHECK"
	case "loop-decision":
		return "LOOP"
	default:
		return "EXEC"
	}
}
