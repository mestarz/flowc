package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	screen.Start()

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
	} else {
		t.Fatal("scoped writer does not support codex events")
	}

	text := output.String()
	if !strings.Contains(text, "stage1:chunk_001") || !strings.Contains(text, "session-1") {
		t.Fatalf("screen missing panel or session:\n%s", text)
	}
	lastClear := strings.LastIndex(text, "\x1b[2J\x1b[H")
	if lastClear == -1 {
		t.Fatalf("screen did not redraw:\n%s", text)
	}
	current := text[lastClear:]
	if strings.Contains(current, "正在分析第一段") {
		t.Fatalf("current screen should not keep old proc:\n%s", current)
	}
	if !strings.Contains(current, "正在分析第二段") {
		t.Fatalf("current screen missing latest proc:\n%s", current)
	}

	logData, err := os.ReadFile(filepath.FromSlash(uiLogPath))
	if err != nil {
		t.Fatal(err)
	}
	logText := string(logData)
	for _, want := range []string{"正在分析第一段", "正在分析第二段", "session=session-1"} {
		if !strings.Contains(logText, want) {
			t.Fatalf("log missing %q:\n%s", want, logText)
		}
	}
}

func TestStripANSI(t *testing.T) {
	got := stripANSI(color("[EXEC]", ansiCyan) + " stage1")
	if got != "[EXEC] stage1" {
		t.Fatalf("stripANSI = %q", got)
	}
}
