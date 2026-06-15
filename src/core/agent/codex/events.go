package codex

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const (
	inlineLimit  = 96
	wrapWidth    = 88
	detailIndent = "        "
)

const (
	colorCyan    = "\x1b[36m"
	colorYellow  = "\x1b[33m"
	colorGreen   = "\x1b[32m"
	colorMagenta = "\x1b[35m"
	colorGray    = "\x1b[90m"
	colorReset   = "\x1b[0m"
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
		return eventTag("DONE", colorGreen) + " Codex 本轮任务结束"
	case state == "tool_calling":
		if toolName != "" {
			return blockLine("TOOL", colorCyan, toolName)
		}
		return eventTag("TOOL", colorCyan) + " 调用中"
	case state == "replying":
		if text := displayText(event); text != "" {
			return eventTag("PROC", colorMagenta) + " " + text
		}
		return eventTag("PROC", colorMagenta) + " 生成中"
	case state == "thinking":
		if text := displayText(event); text != "" {
			return eventTag("PROC", colorMagenta) + " " + text
		}
		return eventTag("PROC", colorMagenta) + " 推理中"
	case eventType == "session.created":
		if sessionID := stringValue(event["session_id"]); sessionID != "" {
			return eventTag("SESS", colorGray) + " " + sessionID
		}
	}
	return ""
}

func itemEventLine(eventType string, item map[string]any) string {
	itemType := strings.ToLower(stringValue(item["type"]))
	switch itemType {
	case "command_execution":
		command := stringValue(item["command"])
		if eventType == "item.started" {
			if command == "" {
				return eventTag("TOOL", colorCyan) + " shell"
			}
			return blockLine("TOOL", colorCyan, command)
		}
		if eventType == "item.completed" {
			exitCode := exitCodeText(item["exit_code"])
			output := stringValue(item["aggregated_output"])
			if output != "" {
				return blockLine("OUT", colorYellow, "exit="+exitCode+" "+output)
			}
			return eventTag("OUT", colorYellow) + " exit=" + exitCode
		}
	case "agent_message":
		if eventType == "item.completed" {
			text := stringValue(item["text"])
			if summary := summaryText(text); summary != "" {
				return eventTag("PROC", colorMagenta) + " " + summary
			}
			if text != "" {
				return eventTag("PROC", colorMagenta) + " " + truncateDisplayText(stripSummary(text))
			}
		}
	}
	return ""
}

func eventTag(label string, color string) string {
	return "  " + color + "[" + label + "]" + colorReset
}

func blockLine(label string, color string, text string) string {
	text = normalizeDisplayText(text)
	runes := []rune(text)
	if len(runes) <= inlineLimit && !strings.Contains(text, "\n") {
		return eventTag(label, color) + " " + text
	}
	lines := wrapDisplayText(text, wrapWidth, 6)
	return eventTag(label, color) + "\n" + detailIndent + strings.Join(lines, "\n"+detailIndent)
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
	text = normalizeDisplayText(text)
	runes := []rune(text)
	if len(runes) <= 180 {
		return text
	}
	return string(runes[:180]) + "..."
}

func normalizeDisplayText(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for index, line := range lines {
		lines[index] = strings.Join(strings.Fields(line), " ")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func wrapDisplayText(text string, width int, maxLines int) []string {
	var lines []string
	rawLines := strings.Split(text, "\n")
	for rawIndex, rawLine := range rawLines {
		if rawLine == "" {
			continue
		}
		runes := []rune(rawLine)
		for len(runes) > width {
			lines = append(lines, string(runes[:width]))
			runes = runes[width:]
			if len(lines) == maxLines {
				lines[maxLines-1] += "..."
				return lines
			}
		}
		lines = append(lines, string(runes))
		if len(lines) == maxLines {
			if rawIndex < len(rawLines)-1 {
				lines[maxLines-1] += "..."
			}
			return lines
		}
	}
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}
