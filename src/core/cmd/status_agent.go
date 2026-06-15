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

	"storyc/core/agent"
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
	startedAt := time.Now()
	a.print("[start] [%s] %s #%d (agent=%s)", a.stage, taskName, taskID, a.agentName)

	result, err := a.inner.Run(ctx, req)
	elapsed := time.Since(startedAt).Round(time.Millisecond)
	if err != nil {
		a.print("[fail] [%s] %s #%d after %s: %v", a.stage, taskName, taskID, elapsed, err)
		return nil, reportedError{err: err}
	}
	if result.SessionID != "" {
		a.print("[done] [%s] %s #%d in %s (session=%s)", a.stage, taskName, taskID, elapsed, result.SessionID)
		return result, nil
	}
	a.print("[done] [%s] %s #%d in %s", a.stage, taskName, taskID, elapsed)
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
	case strings.Contains(prompt, "请审查 Stage"):
		return "evaluation"
	case strings.Contains(prompt, "Stage 1 材料整理 Agent"):
		return "material-pack"
	case strings.Contains(prompt, "Stage 2 蓝图生成 Agent"):
		return "blueprint"
	case strings.Contains(prompt, "Stage 3 事件图生成 Agent"):
		return "event-graph"
	case strings.Contains(prompt, "开发者自定义目标"):
		return "custom-goal"
	case strings.Contains(prompt, "开发者自定义验证目标"):
		return "custom-evaluation"
	default:
		return "agent-task"
	}
}
