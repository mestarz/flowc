package codex

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type eventWriter struct {
	writer  io.Writer
	pending []byte
	last    string
}

func newEventWriter(writer io.Writer) *eventWriter {
	return &eventWriter{writer: writer}
}

func (w *eventWriter) Write(p []byte) (int, error) {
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

func (w *eventWriter) applyLine(line []byte) {
	if len(line) == 0 {
		return
	}
	var event map[string]any
	if err := json.Unmarshal(line, &event); err != nil {
		return
	}
	text := eventLine(event)
	if text == "" || text == w.last {
		return
	}
	w.last = text
	fmt.Fprintln(w.writer, text)
}

func eventLine(event map[string]any) string {
	eventType := strings.ToLower(stringValue(event["type"]))
	if item, ok := event["item"].(map[string]any); ok {
		return itemEventLine(eventType, item)
	}
	state, _, toolName := eventStatus(event)
	switch {
	case isDoneEvent(eventType, strings.ToLower(stringValue(event["status"]))):
		return "完成: Codex 本轮任务结束"
	case state == "tool_calling":
		if toolName != "" {
			return "工具: " + toolName
		}
		return "工具: 调用中"
	case state == "replying":
		if text := displayText(event); text != "" {
			return "回复: " + text
		}
		return "回复: 生成中"
	case state == "thinking":
		if text := displayText(event); text != "" {
			return "分析: " + text
		}
		return "分析: 推理中"
	case eventType == "session.created":
		if sessionID := stringValue(event["session_id"]); sessionID != "" {
			return "会话: " + sessionID
		}
	}
	return ""
}

func itemEventLine(eventType string, item map[string]any) string {
	itemType := strings.ToLower(stringValue(item["type"]))
	switch itemType {
	case "command_execution":
		command := truncateDisplayText(stringValue(item["command"]))
		if eventType == "item.started" {
			if command == "" {
				return "调用: shell"
			}
			return "调用: " + command
		}
		if eventType == "item.completed" {
			exitCode := exitCodeText(item["exit_code"])
			output := truncateDisplayText(stringValue(item["aggregated_output"]))
			if output != "" {
				return "调用完成: exit=" + exitCode + " 输出: " + output
			}
			return "调用完成: exit=" + exitCode
		}
	case "agent_message":
		if eventType == "item.completed" {
			text := stringValue(item["text"])
			if summary := summaryText(text); summary != "" {
				return "处理: " + summary
			}
			if text != "" {
				return "回复: " + truncateDisplayText(stripSummary(text))
			}
		}
	}
	return ""
}

func displayText(event map[string]any) string {
	for _, key := range []string{"summary", "message", "text", "content", "delta"} {
		if text := stringValue(event[key]); text != "" {
			if summary := summaryText(text); summary != "" {
				return summary
			}
			return truncateDisplayText(stripSummary(text))
		}
	}
	return ""
}

func summaryText(text string) string {
	start := strings.Index(text, "<summary>")
	end := strings.Index(text, "</summary>")
	if start == -1 || end == -1 || end <= start {
		return ""
	}
	return truncateDisplayText(text[start+len("<summary>") : end])
}

func stripSummary(text string) string {
	start := strings.Index(text, "<summary>")
	end := strings.Index(text, "</summary>")
	if start == -1 || end == -1 || end <= start {
		return text
	}
	return strings.TrimSpace(text[:start] + text[end+len("</summary>"):])
}

func exitCodeText(value any) string {
	switch current := value.(type) {
	case float64:
		return fmt.Sprintf("%.0f", current)
	case string:
		if current != "" {
			return current
		}
	}
	return "unknown"
}

func truncateDisplayText(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= 180 {
		return text
	}
	return string(runes[:180]) + "..."
}
