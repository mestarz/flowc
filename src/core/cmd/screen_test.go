package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testEnterAlternateScreen = "\x1b[?1049h"
const testExitAlternateScreen = "\x1b[?1049l"
const testClearScreen = "\x1b[2J\x1b[H"

func TestScreenRendersCurrentPanelAndWritesLog(t *testing.T) {
	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(currentDir); err != nil {
			t.Fatal(err)
		}
	})
	var output bytes.Buffer
	screen := newScreen(&output)
	screen.SetStageNames(map[string]string{"stage1": "材料整理"})
	screen.Start()
	if strings.Contains(output.String(), testEnterAlternateScreen) {
		t.Fatalf("screen should not enter alternate screen:\n%s", output.String())
	}

	writer := screen.ScopedWriter("stage1:chunk_001")
	if sink, ok := writer.(interface {
		WriteCodexEvent(sessionID string, label string, text string) error
	}); ok {
		if err := sink.WriteCodexEvent("session-1", "PROC", "正在分析第一段"); err != nil {
			t.Fatal(err)
		}
		if err := sink.WriteCodexEvent("session-1", "PROC", "正在分析第二段"); err != nil {
			t.Fatal(err)
		}
		if err := sink.WriteCodexEvent("session-1", "TOOL", "pwd"); err != nil {
			t.Fatal(err)
		}
		if err := sink.WriteCodexEvent("session-1", "DONE", "Codex 本轮任务结束"); err != nil {
			t.Fatal(err)
		}
	} else {
		t.Fatal("scoped writer does not support codex events")
	}

	text := output.String()
	if !strings.Contains(text, "[stage1] 材料整理 chunk_001") {
		t.Fatalf("screen missing panel:\n%s", text)
	}
	if strings.Contains(text, testClearScreen) {
		t.Fatalf("screen should not clear and redraw full frames:\n%s", text)
	}
	visible := stripANSI(text)
	for _, want := range []string{"[生成]", "[⟳] 正在分析第一段", "[✓] 正在分析第一段", "[⟳] 正在分析第二段", "[✓] 正在分析第二段"} {
		if !strings.Contains(visible, want) {
			t.Fatalf("screen missing %q:\n%s", want, visible)
		}
	}
	for _, unwanted := range []string{"[SESS]", "session-1", "[TOOL]", "pwd", "[DONE]", "Codex 本轮任务结束", "[AT]"} {
		if strings.Contains(visible, unwanted) {
			t.Fatalf("current screen should not show %q:\n%s", unwanted, visible)
		}
	}

	logData, err := os.ReadFile(filepath.FromSlash(uiLogPath))
	if err != nil {
		t.Fatal(err)
	}
	logText := string(logData)
	for _, want := range []string{"正在分析第一段", "正在分析第二段", "pwd", "Codex 本轮任务结束", "session=session-1"} {
		if !strings.Contains(logText, want) {
			t.Fatalf("log missing %q:\n%s", want, logText)
		}
	}
}

func TestScreenMarksActiveProc(t *testing.T) {
	var output bytes.Buffer
	screen := newScreen(&output)
	screen.Start()

	writer := screen.ScopedWriter("stage1:chunk_001")
	sink := writer.(interface {
		WriteCodexEvent(sessionID string, label string, text string) error
	})
	if err := sink.WriteCodexEvent("session-1", "PROC", "正在分析第一段"); err != nil {
		t.Fatal(err)
	}
	if err := sink.WriteCodexEvent("session-1", "PROC", "正在分析第二段"); err != nil {
		t.Fatal(err)
	}

	text := output.String()
	visible := stripANSI(text)
	for _, want := range []string{"[生成]", "[✓] 正在分析第一段", "[⟳] 正在分析第二段"} {
		if !strings.Contains(visible, want) {
			t.Fatalf("screen missing %q:\n%s", want, visible)
		}
	}
}

func TestScreenGroupsProcByLoopPhase(t *testing.T) {
	var output bytes.Buffer
	screen := newScreen(&output)
	screen.Start()

	writer := screen.ScopedWriter("stage2")
	sink := writer.(interface {
		WriteCodexEvent(sessionID string, label string, text string) error
	})
	_, _ = writer.Write([]byte(color("[EXEC]", ansiCyan) + " stage2 blueprint #1 agent=codex\n"))
	if err := sink.WriteCodexEvent("session-1", "PROC", "正在生成蓝图"); err != nil {
		t.Fatal(err)
	}
	_, _ = writer.Write([]byte(color("[DONE]", ansiGreen) + " 1s session=session-1\n"))
	_, _ = writer.Write([]byte(color("[CHECK]", ansiCyan) + " stage2 evaluation #2 agent=codex\n"))
	if err := sink.WriteCodexEvent("session-2", "PROC", "正在验证蓝图"); err != nil {
		t.Fatal(err)
	}
	_, _ = writer.Write([]byte(color("[LOOP]", ansiCyan) + " stage2 loop-decision #3 agent=codex\n"))
	if err := sink.WriteCodexEvent("session-3", "PROC", "正在判断是否继续"); err != nil {
		t.Fatal(err)
	}

	text := output.String()
	visible := stripANSI(text)
	for _, want := range []string{
		"[生成]",
		"[⟳] 正在生成蓝图",
		"[✓] 正在生成蓝图",
		"[验证]",
		"[⟳] 正在验证蓝图",
		"[✓] 正在验证蓝图",
		"[Loop]",
		"[⟳] 正在判断是否继续",
	} {
		if !strings.Contains(visible, want) {
			t.Fatalf("screen missing %q:\n%s", want, visible)
		}
	}
	if strings.Index(visible, "[生成]") > strings.Index(visible, "[验证]") || strings.Index(visible, "[验证]") > strings.Index(visible, "[Loop]") {
		t.Fatalf("phase order is wrong:\n%s", visible)
	}
}

func TestScreenFinishesInScrollableScreen(t *testing.T) {
	var output bytes.Buffer
	screen := newScreen(&output)
	screen.Start()
	screen.Finish()

	text := output.String()
	if strings.Contains(text, testEnterAlternateScreen) || strings.Contains(text, testExitAlternateScreen) {
		t.Fatalf("screen should not use alternate screen:\n%s", text)
	}
	for _, want := range []string{"flowc", "flowc 结束"} {
		if !strings.Contains(text, want) {
			t.Fatalf("screen output missing %q:\n%s", want, text)
		}
	}
}

func TestScreenShowsNoticeAtBottom(t *testing.T) {
	var output bytes.Buffer
	screen := newScreen(&output)
	screen.Start()
	screen.ShowNotice("已收到 Ctrl+C，再按一次 Ctrl+C 强制退出。")

	visible := stripANSI(output.String())
	if !strings.Contains(visible, "已收到 Ctrl+C，再按一次 Ctrl+C 强制退出。") {
		t.Fatalf("screen missing notice:\n%s", visible)
	}
}

func TestScreenUsesScopeAsTitleWithoutStageName(t *testing.T) {
	var output bytes.Buffer
	screen := newScreen(&output)
	screen.Start()

	writer := screen.ScopedWriter("custom")
	sink := writer.(interface {
		WriteCodexEvent(sessionID string, label string, text string) error
	})
	if err := sink.WriteCodexEvent("session-1", "PROC", "正在处理"); err != nil {
		t.Fatal(err)
	}

	text := stripANSI(output.String())
	if !strings.Contains(text, "[custom]") {
		t.Fatalf("screen missing custom title:\n%s", text)
	}
}

func TestStripANSI(t *testing.T) {
	got := stripANSI(color("[EXEC]", ansiCyan) + " stage1")
	if got != "[EXEC] stage1" {
		t.Fatalf("stripANSI = %q", got)
	}
}
