package codex

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"

	"storyc/core/agent"
)

const defaultBinary = "codex"

const (
	optionSandbox        = "sandbox"
	optionApprovalPolicy = "approval_policy"
	optionConfigPrefix   = "config."
)

// Client 负责通过本机 Codex CLI 下发任务。
type Client struct {
	BinaryPath  string
	EventWriter io.Writer
	status      *statusStore
}

var _ agent.Agent = Client{}

var fallbackStatuses = newStatusStore()

// NewClient 创建使用默认 codex 命令的客户端。
func NewClient() Client {
	return Client{BinaryPath: defaultBinary, status: newStatusStore()}
}

// Run 下发任务；TaskRequest.SessionID 为空时创建新会话，非空时继续已有会话。
func (c Client) Run(ctx context.Context, req agent.TaskRequest) (*agent.TaskResult, error) {
	statuses := c.statusStore()
	if req.SessionID != "" {
		statuses.set(agent.AgentStatus{
			SessionID: req.SessionID,
			State:     agent.AgentStateThinking,
			Detail:    "任务开始",
		})
	}

	lastMessageFile, err := os.CreateTemp("", "storyc-codex-last-*.txt")
	if err != nil {
		return nil, err
	}
	lastMessagePath := lastMessageFile.Name()
	lastMessageFile.Close()
	defer os.Remove(lastMessagePath)

	cmd := exec.CommandContext(ctx, c.binaryPath(), c.args(req, lastMessagePath)...)
	cmd.Dir = req.WorkDir
	cmd.Stdin = bytes.NewBufferString(withProgressSummaryInstruction(req.Prompt))

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	statusWriter := newStatusWriter(statuses, req.SessionID)
	stdoutWriters := []io.Writer{&stdout, statusWriter}
	if c.EventWriter != nil {
		stdoutWriters = append(stdoutWriters, newEventWriter(c.EventWriter))
	}
	cmd.Stdout = io.MultiWriter(stdoutWriters...)
	cmd.Stderr = &stderr

	err = cmd.Run()
	statusWriter.flush()
	lastMessage, readErr := os.ReadFile(lastMessagePath)
	stdoutText := stdout.String()
	sessionID := firstSessionID(stdoutText)
	if sessionID == "" {
		sessionID = req.SessionID
	}
	task := &agent.TaskResult{
		SessionID:   sessionID,
		LastMessage: string(lastMessage),
		RawOutput:   stdoutText,
		RawError:    stderr.String(),
	}
	if err != nil {
		if strings.TrimSpace(stderr.String()) != "" {
			return task, fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
		}
		return task, err
	}
	if readErr != nil {
		return task, readErr
	}
	if sessionID != "" {
		statuses.set(agent.AgentStatus{
			SessionID: sessionID,
			State:     agent.AgentStateDone,
			Detail:    "任务完成",
		})
	}
	return task, nil
}

// Status 查询最近一次记录的会话状态。
func (c Client) Status(ctx context.Context, req agent.StatusRequest) (*agent.AgentStatus, error) {
	_ = ctx
	return c.statusStore().get(req.SessionID), nil
}

func (c Client) binaryPath() string {
	if c.BinaryPath != "" {
		return c.BinaryPath
	}
	return defaultBinary
}

func (c Client) statusStore() *statusStore {
	if c.status != nil {
		return c.status
	}
	return fallbackStatuses
}

func (c Client) args(req agent.TaskRequest, lastMessagePath string) []string {
	args := []string{"exec"}
	if req.SessionID != "" {
		args = append(args, "resume")
	}

	if req.SessionID == "" {
		args = appendNewTaskArgs(args, req)
	} else {
		args = appendResumeTaskArgs(args, req)
	}
	args = append(args, "--json", "--output-last-message", lastMessagePath)

	if req.SessionID != "" {
		args = append(args, req.SessionID)
	}
	return append(args, "-")
}

func appendNewTaskArgs(args []string, req agent.TaskRequest) []string {
	if req.WorkDir != "" {
		args = append(args, "--cd", req.WorkDir)
		args = append(args, "--skip-git-repo-check")
	}
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}
	if req.Options[optionSandbox] != "" {
		args = append(args, "--sandbox", req.Options[optionSandbox])
	}
	if req.Options[optionApprovalPolicy] != "" {
		args = append(args, "--ask-for-approval", req.Options[optionApprovalPolicy])
	}
	return appendConfigAndImages(args, req)
}

func appendResumeTaskArgs(args []string, req agent.TaskRequest) []string {
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}
	return appendConfigAndImages(args, req)
}

func appendConfigAndImages(args []string, req agent.TaskRequest) []string {
	keys := make([]string, 0, len(req.Options))
	for key := range req.Options {
		if !strings.HasPrefix(key, optionConfigPrefix) {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := req.Options[key]
		configKey := strings.TrimPrefix(key, optionConfigPrefix)
		args = append(args, "--config", configKey+"="+value)
	}
	for _, attachment := range req.Attachments {
		if attachment.Type == "image" {
			args = append(args, "--image", attachment.Path)
		}
	}
	return args
}

func firstSessionID(stdout string) string {
	decoder := json.NewDecoder(bytes.NewBufferString(stdout))
	for {
		var event map[string]any
		if err := decoder.Decode(&event); err != nil {
			if err == io.EOF {
				return ""
			}
			return ""
		}
		if sessionID, ok := event["session_id"].(string); ok {
			return sessionID
		}
	}
	return ""
}

type statusStore struct {
	mu     sync.RWMutex
	values map[string]agent.AgentStatus
}

func newStatusStore() *statusStore {
	return &statusStore{values: map[string]agent.AgentStatus{}}
}

func (s *statusStore) set(status agent.AgentStatus) {
	if status.SessionID == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[status.SessionID] = status
}

func (s *statusStore) get(sessionID string) *agent.AgentStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, ok := s.values[sessionID]
	if !ok {
		return &agent.AgentStatus{SessionID: sessionID, State: agent.AgentStateIdle}
	}
	return &status
}

type statusWriter struct {
	store     *statusStore
	sessionID string
	pending   []byte
}

func newStatusWriter(store *statusStore, sessionID string) *statusWriter {
	return &statusWriter{store: store, sessionID: sessionID}
}

func (w *statusWriter) Write(p []byte) (int, error) {
	w.pending = append(w.pending, p...)
	for {
		index := bytes.IndexByte(w.pending, '\n')
		if index == -1 {
			return len(p), nil
		}
		line := bytes.TrimSpace(w.pending[:index])
		w.pending = w.pending[index+1:]
		w.applyLine(line)
	}
}

func (w *statusWriter) flush() {
	line := bytes.TrimSpace(w.pending)
	w.pending = nil
	w.applyLine(line)
}

func (w *statusWriter) applyLine(line []byte) {
	if len(line) == 0 {
		return
	}

	var event map[string]any
	if err := json.Unmarshal(line, &event); err != nil {
		return
	}

	oldSessionID := w.sessionID
	if sessionID, ok := event["session_id"].(string); ok && sessionID != "" {
		w.sessionID = sessionID
		if oldSessionID == "" {
			w.store.set(agent.AgentStatus{
				SessionID: sessionID,
				State:     agent.AgentStateThinking,
				Detail:    "任务开始",
			})
		}
	}
	if w.sessionID == "" {
		return
	}

	state, detail, toolName := eventStatus(event)
	if state == "" {
		return
	}
	w.store.set(agent.AgentStatus{
		SessionID: w.sessionID,
		State:     state,
		Detail:    detail,
		ToolName:  toolName,
	})
}

func eventStatus(event map[string]any) (agent.AgentState, string, string) {
	eventType := strings.ToLower(stringValue(event["type"]))
	status := strings.ToLower(stringValue(event["status"]))
	text := strings.ToLower(eventText(event))

	if isDoneEvent(eventType, status) {
		return agent.AgentStateDone, "任务完成", ""
	}
	if strings.Contains(text, "tool_call") || strings.Contains(text, "tool call") || strings.Contains(text, "tool_name") || strings.Contains(text, "toolname") {
		return agent.AgentStateToolCalling, "工具调用中", eventToolName(event)
	}
	if strings.Contains(text, "assistant message") || strings.Contains(text, "assistant_message") || strings.Contains(text, "reply") || strings.Contains(text, "response") {
		return agent.AgentStateReplying, "回复生成中", ""
	}
	if strings.Contains(text, "reasoning") || strings.Contains(text, "thinking") {
		return agent.AgentStateThinking, "推理中", ""
	}
	return "", "", ""
}

func isDoneEvent(eventType string, status string) bool {
	return eventType == "done" ||
		eventType == "finished" ||
		eventType == "turn.completed" ||
		eventType == "turn.finished" ||
		status == "done" ||
		status == "finished"
}

func eventToolName(value any) string {
	switch current := value.(type) {
	case map[string]any:
		for _, key := range []string{"tool_name", "toolName", "name"} {
			if name := stringValue(current[key]); name != "" {
				return name
			}
		}
		for _, nested := range current {
			if name := eventToolName(nested); name != "" {
				return name
			}
		}
	case []any:
		for _, nested := range current {
			if name := eventToolName(nested); name != "" {
				return name
			}
		}
	}
	return ""
}

func eventText(value any) string {
	var builder strings.Builder
	appendEventText(&builder, value)
	return builder.String()
}

func appendEventText(builder *strings.Builder, value any) {
	switch current := value.(type) {
	case map[string]any:
		for key, nested := range current {
			builder.WriteString(key)
			builder.WriteByte(' ')
			appendEventText(builder, nested)
		}
	case []any:
		for _, nested := range current {
			appendEventText(builder, nested)
		}
	case string:
		builder.WriteString(current)
		builder.WriteByte(' ')
	}
}

func stringValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}
