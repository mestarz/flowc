package cmd

import (
	"fmt"
	"io"
	"sync"
	"time"
)

type screen struct {
	writer io.Writer
	mu     sync.Mutex
}

func newScreen(writer io.Writer) *screen {
	return &screen{writer: writer}
}

func (s *screen) Start() {
	if s.writer == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprint(s.writer, "\x1b[2J\x1b[H")
	fmt.Fprintln(s.writer, "storyc")
	fmt.Fprintln(s.writer, "时间: "+time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintln(s.writer, "模式: 独占执行界面")
	fmt.Fprintln(s.writer, "交互: 仅 ask_user 阶段读取输入")
	fmt.Fprintln(s.writer, "")
}

func (s *screen) Finish() {
	if s.writer == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintln(s.writer, "")
	fmt.Fprintln(s.writer, "storyc 结束")
}

func (s *screen) Write(p []byte) (int, error) {
	if s.writer == nil {
		return len(p), nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writer.Write(p)
}
