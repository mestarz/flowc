package main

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
		return nil, err
	}
	if result.SessionID != "" {
		a.print("[done] [%s] %s #%d in %s (session=%s)", a.stage, taskName, taskID, elapsed, result.SessionID)
		return result, nil
	}
	a.print("[done] [%s] %s #%d in %s", a.stage, taskName, taskID, elapsed)
	return result, nil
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
	case strings.Contains(prompt, "核心分支拆分 Agent"):
		return "event-split"
	case strings.Contains(prompt, "推理链条验证 Agent"):
		return "reasoning-review"
	case strings.Contains(prompt, "Narrative Blueprint Agent"):
		return "blueprint"
	case strings.Contains(prompt, "审查 Agent"):
		return "review"
	case strings.Contains(prompt, "冲突解决 Agent"):
		return "conflict"
	case strings.Contains(prompt, "拆分 Agent"):
		return "split"
	case strings.Contains(prompt, "验证 Agent"):
		return "event-review"
	default:
		return "agent-task"
	}
}
