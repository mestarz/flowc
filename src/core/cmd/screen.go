package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const uiLogPath = ".flowc/logs/ui_events.log"

type screen struct {
	writer         io.Writer
	mu             sync.Mutex
	started        bool
	startedAt      time.Time
	headerRendered bool
	panels         map[string]*screenPanel
	order          []string
	stageName      map[string]string
	notice         string
	renderedNotice string
}

type screenPanel struct {
	Scope   string
	Session string
	Task    string
	Phase   string
	Status  string
	Label   string
	Text    string
	Procs   []screenProc
	Updated time.Time
}

type screenProc struct {
	Phase           string
	Text            string
	Done            bool
	StartedRendered bool
	DoneRendered    bool
}

type scopedScreenWriter struct {
	screen *screen
	scope  string
}

func newScreen(writer io.Writer) *screen {
	return &screen{writer: writer, panels: map[string]*screenPanel{}, stageName: map[string]string{}}
}

func (s *screen) SetStageNames(names map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stageName = names
}

func (s *screen) Start() {
	if s.writer == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.started = true
	s.startedAt = time.Now()
	s.renderLocked()
}

func (s *screen) Finish() {
	if s.writer == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.started = false
	fmt.Fprintln(s.writer, "flowc 结束")
}

func (s *screen) ShowNotice(text string) {
	if s.writer == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notice = text
	s.renderLocked()
}

func (s *screen) Write(p []byte) (int, error) {
	if s.writer == nil {
		return len(p), nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appendLogLocked("global", "", "TEXT", strings.TrimRight(string(p), "\n"))
	if s.started {
		fmt.Fprint(s.writer, string(p))
	}
	return len(p), nil
}

func (s *screen) ScopedWriter(scope string) io.Writer {
	return scopedScreenWriter{screen: s, scope: scope}
}

func (w scopedScreenWriter) Write(p []byte) (int, error) {
	w.screen.writeScoped(w.scope, string(p))
	return len(p), nil
}

func (w scopedScreenWriter) WriteCodexEvent(sessionID string, label string, text string) error {
	w.screen.writeEvent(w.scope, sessionID, label, text)
	return nil
}

func (s *screen) writeScoped(scope string, text string) {
	if s.writer == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		s.appendLogLocked(scope, "", "TEXT", line)
		if strings.TrimSpace(line) == "" {
			continue
		}
		panel := s.panelLocked(scope)
		switch {
		case strings.Contains(line, "[EXEC]") || strings.Contains(line, "[CHECK]") || strings.Contains(line, "[LOOP]"):
			panel.Task = strings.TrimSpace(stripANSI(line))
			panel.Phase = taskLinePhase(panel.Task)
		case strings.Contains(line, "[DONE]") || strings.Contains(line, "[FAIL]") || strings.Contains(line, "[TIME]"):
			panel.Status = strings.TrimSpace(stripANSI(line))
		default:
			panel.Text = strings.TrimSpace(stripANSI(line))
		}
		panel.Updated = time.Now()
	}
	s.renderLocked()
}

func (s *screen) writeEvent(scope string, sessionID string, label string, text string) {
	if s.writer == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	panel := s.panelLocked(scope)
	if sessionID != "" {
		panel.Session = sessionID
	}
	switch label {
	case "PROC":
		panel.completeActiveProc()
		panel.Procs = append(panel.Procs, screenProc{Phase: panel.procPhase(), Text: text})
		panel.Label = label
		panel.Text = text
	case "DONE":
		panel.completeActiveProc()
	}
	panel.Updated = time.Now()
	s.appendLogLocked(scope, sessionID, label, text)
	s.renderLocked()
}

func (s *screen) panelLocked(scope string) *screenPanel {
	panel := s.panels[scope]
	if panel != nil {
		return panel
	}
	panel = &screenPanel{Scope: scope}
	s.panels[scope] = panel
	s.order = append(s.order, scope)
	return panel
}

func (s *screen) renderLocked() {
	if !s.started || s.writer == nil {
		return
	}
	if !s.headerRendered {
		fmt.Fprintln(s.writer, "flowc")
		fmt.Fprintln(s.writer, "时间: "+s.startedAt.Format("2006-01-02 15:04:05"))
		fmt.Fprintln(s.writer, "模式: 普通终端滚动界面")
		fmt.Fprintln(s.writer, "交互: ask_user 阶段读取输入；两次 Ctrl+C 强制退出")
		fmt.Fprintln(s.writer, "日志: "+uiLogPath)
		fmt.Fprintln(s.writer, "")
		s.headerRendered = true
	}
	for _, scope := range s.order {
		panel := s.panels[scope]
		s.renderPanelIncrementalLocked(panel)
	}
	if s.notice != "" && s.notice != s.renderedNotice {
		fmt.Fprintln(s.writer, s.notice)
		s.renderedNotice = s.notice
	}
}

func (s *screen) renderPanelIncrementalLocked(panel *screenPanel) {
	for index := range panel.Procs {
		proc := &panel.Procs[index]
		if !proc.StartedRendered {
			s.renderProcLocked(panel, proc.Phase, color("[⟳]", ansiBlue), proc.Text)
			proc.StartedRendered = true
		}
		if proc.Done && !proc.DoneRendered {
			s.renderProcLocked(panel, proc.Phase, color("[✓]", ansiGreen), proc.Text)
			proc.DoneRendered = true
		}
	}
}

func (s *screen) renderProcLocked(panel *screenPanel, phase string, prefix string, text string) {
	fmt.Fprintln(s.writer, s.panelTitle(panel.Scope))
	fmt.Fprintln(s.writer, "  "+screenPhaseTitle(phase))
	fmt.Fprintln(s.writer, "    "+prefix+" "+text)
	fmt.Fprintln(s.writer, "")
}

func (s *screen) panelTitle(scope string) string {
	stage, detail := splitScope(scope)
	title := "[" + stage + "]"
	if name := s.stageName[stage]; name != "" {
		title += " " + name
	}
	if detail != "" {
		title += " " + detail
	}
	return title
}

func splitScope(scope string) (string, string) {
	stage, detail, ok := strings.Cut(scope, ":")
	if ok {
		return stage, detail
	}
	return scope, ""
}

func (p *screenPanel) completeActiveProc() {
	for index := range p.Procs {
		p.Procs[index].Done = true
	}
}

func (p *screenPanel) procPhase() string {
	if p.Phase != "" {
		return p.Phase
	}
	return "exec"
}

func (p *screenPanel) phaseProcs(phase string) []screenProc {
	var procs []screenProc
	for _, proc := range p.Procs {
		if proc.Phase == phase || proc.Phase == "" && phase == "exec" {
			procs = append(procs, proc)
		}
	}
	return procs
}

func taskLinePhase(text string) string {
	switch {
	case strings.Contains(text, "[CHECK]"):
		return "check"
	case strings.Contains(text, "[LOOP]"):
		return "loop"
	default:
		return "exec"
	}
}

func screenPhaseOrder() []string {
	return []string{"exec", "check", "loop"}
}

func screenPhaseTitle(phase string) string {
	switch phase {
	case "check":
		return color("[验证]", ansiCyan)
	case "loop":
		return color("[Loop]", ansiBlue)
	default:
		return color("[生成]", ansiGreen)
	}
}

func (s *screen) appendLogLocked(scope string, sessionID string, label string, text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(uiLogPath), 0o755); err != nil {
		return
	}
	line := fmt.Sprintf("%s scope=%s session=%s label=%s text=%s\n", time.Now().Format(time.RFC3339), scope, sessionID, label, strings.ReplaceAll(text, "\n", "\\n"))
	file, err := os.OpenFile(uiLogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer file.Close()
	_, _ = file.WriteString(line)
}

func labelColor(label string) string {
	switch label {
	case "TOOL":
		return ansiCyan
	case "DONE":
		return ansiGreen
	case "SESS":
		return ansiGray
	default:
		return ansiBlue
	}
}

func stripANSI(text string) string {
	var builder strings.Builder
	inEscape := false
	for index := 0; index < len(text); index++ {
		ch := text[index]
		if inEscape {
			if ch == '[' {
				continue
			}
			if ch >= '@' && ch <= '~' {
				inEscape = false
			}
			continue
		}
		if ch == 0x1b {
			inEscape = true
			continue
		}
		builder.WriteByte(ch)
	}
	return builder.String()
}
