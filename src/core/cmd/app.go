package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"flowc/core/agent"
	"flowc/core/agent/codex"
	"flowc/core/loop"
	storyworkflow "flowc/core/workflow/storyc"
	waterfallworkflow "flowc/core/workflow/waterfall"
)

const customWorkflowID = "custom_loop"

type agentFactory func(stage string, agentName string, writer io.Writer) agent.Agent

type App struct {
	Stdin        io.Reader
	Stdout       io.Writer
	Stderr       io.Writer
	WorkDir      string
	NewAgent     agentFactory
	MaxLoopTurns int
	Context      context.Context
	input        *bufio.Reader
}

// Execute 运行 flowc 命令入口。
func Execute(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) error {
	screen := newScreen(stderr)
	screen.Start()
	defer screen.Finish()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopInterrupts := installInterruptHandler(screen, cancel)
	defer stopInterrupts()

	app := App{
		Stdin:        stdin,
		Stdout:       stdout,
		Stderr:       screen,
		NewAgent:     defaultAgent,
		MaxLoopTurns: 3,
		Context:      ctx,
	}
	err := app.Run(args)
	if err != nil {
		var reported reportedError
		if !errors.As(err, &reported) {
			fmt.Fprintln(screen, err)
		}
	}
	return err
}

func (a *App) Run(args []string) error {
	config, ok := parseArgs(args)
	if !ok {
		a.printUsage()
		return nil
	}

	if config.Goal != "" {
		return a.runCustomLoop(config)
	}

	if config.Workflow == storyworkflow.WorkflowID {
		return a.runStoryWorkflow(config)
	}

	if config.Workflow == waterfallworkflow.WorkflowID {
		return a.runWaterfallWorkflow(config)
	}

	a.printUsage()
	return nil
}

func (a *App) printUsage() {
	fmt.Fprintf(a.stdout(), "usage: flowc [--agent codex] [--model <模型>] [-ask] --workflow storyc [--start-stage %s] --source <source...>\n", joinStages(storyworkflow.StageIDs()))
	fmt.Fprintf(a.stdout(), "       flowc [--agent codex] [--model <模型>] [-ask] --workflow storyc --start-stage %s\n", joinRestartStages(storyworkflow.StageIDs()))
	fmt.Fprintf(a.stdout(), "       flowc [--agent codex] [--model <模型>] [-ask] --workflow waterfall [--start-stage %s] --source <source...>\n", joinStages(waterfallworkflow.StageIDs()))
	fmt.Fprintf(a.stdout(), "       flowc [--agent codex] [--model <模型>] [-ask] --workflow waterfall --start-stage %s\n", joinRestartStages(waterfallworkflow.StageIDs()))
	fmt.Fprintln(a.stdout(), "       flowc [--agent codex] [--model <模型>] [-ask] --goal <目标> --validation <验证目标>")
}

func joinStages(stages []string) string {
	return strings.Join(stages, "|")
}

func joinRestartStages(stages []string) string {
	if len(stages) <= 1 {
		return ""
	}
	return strings.Join(stages[1:], "|")
}

func (a *App) runStoryWorkflow(config cliConfig) error {
	workDir, err := a.workDir()
	if err != nil {
		return err
	}
	a.setStageNames(storyworkflow.StageDisplayNames())
	result, err := storyworkflow.Run(a.context(), storyworkflow.Request{
		WorkDir:    workDir,
		Sources:    config.Sources,
		StartStage: storyworkflow.StageID(config.StartStage),
		NewAgent: func(stage string) agent.Agent {
			return a.agent(stage, config.AgentName)
		},
		Model:        config.Model,
		MaxIteration: a.maxLoopTurns(),
		UserInput:    a.askUser,
		Ask:          config.Ask,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(a.stdout(), result.FinalArtifact)
	return nil
}

func (a *App) runWaterfallWorkflow(config cliConfig) error {
	workDir, err := a.workDir()
	if err != nil {
		return err
	}
	a.setStageNames(waterfallworkflow.StageDisplayNames())
	result, err := waterfallworkflow.Run(a.context(), waterfallworkflow.Request{
		WorkDir:    workDir,
		Sources:    config.Sources,
		StartStage: waterfallworkflow.StageID(config.StartStage),
		NewAgent: func(stage string) agent.Agent {
			return a.agent(stage, config.AgentName)
		},
		Model:        config.Model,
		MaxIteration: a.maxLoopTurns(),
		UserInput:    a.askUser,
		Ask:          config.Ask,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(a.stdout(), result.FinalArtifact)
	return nil
}

func (a *App) runCustomLoop(config cliConfig) error {
	workDir, err := a.workDir()
	if err != nil {
		return err
	}
	a.setStageNames(map[string]string{
		"custom": "自定义循环",
	})
	outputDir := filepath.Join(workDir, ".flowc", "custom_loop")
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return err
	}
	result, err := loop.Engine{
		Agent:           a.agent("custom", config.AgentName),
		EvaluationAgent: a.agent("custom", config.AgentName),
		DecisionAgent:   a.agent("custom", config.AgentName),
		Model:           config.Model,
		MaxIteration:    a.maxLoopTurns(),
		UserInput:       a.askUser,
		AskUser:         config.Ask,
	}.Run(a.context(), loop.RunRequest{
		Goal:       customGoal{Text: config.Goal},
		Evaluation: customEvaluation{Text: config.Validation},
		WorkflowID: customWorkflowID,
		Context: loop.GoalContext{
			ProjectDir: workDir,
			WorkDir:    workDir,
			RuntimeDir: ".flowc",
			OutputDir:  outputDir,
			Artifact: loop.ArtifactSpec{
				Path:   filepath.Join(outputDir, "custom_result.md"),
				Format: "markdown",
				Name:   "自定义目标产物",
			},
		},
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(a.stdout(), string(result.Action))
	return nil
}

func (a *App) askUser(ctx context.Context, req loop.UserInputRequest) (string, error) {
	summary := askUserSummary(req)
	if summary != "" {
		fmt.Fprintln(a.stdout(), "ASK_USER "+color("[SUMMARY]", ansiCyan)+" "+summary)
	} else {
		fmt.Fprintln(a.stdout(), "ASK_USER")
	}
	if text := cleanAskUserText(req.Reason); text != "" {
		writeAskUserBlock(a.stdout(), "REASON", text)
	}
	if text := cleanAskUserText(req.Question); text != "" {
		writeAskUserBlock(a.stdout(), "QUESTION", text)
	}
	if text := cleanAskUserText(req.RecommendedAnswer); text != "" {
		writeAskUserBlock(a.stdout(), "SUGGEST", text)
	}
	for {
		fmt.Fprint(a.stdout(), color("[INPUT]", ansiGreen)+" > ")
		answer, err := a.readInputLine(ctx)
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		answer = strings.TrimSpace(answer)
		if answer != "" {
			fmt.Fprintln(a.stdout(), "  "+color("[ANSWER]", ansiGreen)+" "+answer)
			return answer, nil
		}
		if err != nil {
			return "", err
		}
		fmt.Fprintln(a.stdout(), "  "+color("[INVALID]", ansiRed)+" 请输入非空回答。")
	}
}

func (a *App) readInputLine(ctx context.Context) (string, error) {
	type inputResult struct {
		text string
		err  error
	}
	result := make(chan inputResult, 1)
	go func() {
		text, err := a.inputReader().ReadString('\n')
		result <- inputResult{text: text, err: err}
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case item := <-result:
		return item.text, item.err
	}
}

func writeAskUserBlock(writer io.Writer, label string, text string) {
	fmt.Fprintln(writer, "  "+color("["+label+"]", ansiBlue))
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fmt.Fprintln(writer, "    "+line)
	}
}

func askUserSummary(req loop.UserInputRequest) string {
	for _, text := range []string{req.Question, req.Reason, req.RecommendedAnswer} {
		summary := taggedValue(text, "summary")
		if summary != "" {
			return summary
		}
	}
	return ""
}

func cleanAskUserText(text string) string {
	text = removeTaggedBlock(text, "summary")
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "DECISION:") || strings.HasPrefix(trimmed, "RESULT:") {
			continue
		}
		lines = append(lines, line)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func taggedValue(text string, tag string) string {
	startMarker := "<" + tag + ">"
	endMarker := "</" + tag + ">"
	start := strings.Index(text, startMarker)
	end := strings.Index(text, endMarker)
	if start < 0 || end < 0 || end <= start {
		return ""
	}
	return strings.TrimSpace(text[start+len(startMarker) : end])
}

func removeTaggedBlock(text string, tag string) string {
	startMarker := "<" + tag + ">"
	endMarker := "</" + tag + ">"
	for {
		start := strings.Index(text, startMarker)
		end := strings.Index(text, endMarker)
		if start < 0 || end < 0 || end <= start {
			return text
		}
		text = text[:start] + text[end+len(endMarker):]
	}
}

func (a *App) agent(stage string, agentName string) agent.Agent {
	factory := a.NewAgent
	if factory == nil {
		factory = defaultAgent
	}
	return factory(stage, agentName, a.stderr())
}

func (a *App) setStageNames(names map[string]string) {
	if titled, ok := a.stderr().(interface{ SetStageNames(map[string]string) }); ok {
		titled.SetStageNames(names)
	}
}

func defaultAgent(stage string, agentName string, writer io.Writer) agent.Agent {
	if agentName == "codex" {
		eventWriter := writer
		if scoped, ok := writer.(interface{ ScopedWriter(string) io.Writer }); ok {
			eventWriter = scoped.ScopedWriter(stage)
		}
		client := codex.NewClient()
		client.EventWriter = eventWriter
		return &statusAgent{
			stage:     stage,
			agentName: agentName,
			inner:     client,
			writer:    eventWriter,
		}
	}
	panic("unknown agent: " + agentName)
}

func (a *App) workDir() (string, error) {
	if a.WorkDir != "" {
		return a.WorkDir, nil
	}
	return os.Getwd()
}

func (a *App) maxLoopTurns() int {
	if a.MaxLoopTurns != 0 {
		return a.MaxLoopTurns
	}
	return 3
}

func (a *App) context() context.Context {
	if a.Context != nil {
		return a.Context
	}
	return context.Background()
}

func (a *App) stdin() io.Reader {
	if a.Stdin != nil {
		return a.Stdin
	}
	return os.Stdin
}

func (a *App) stdout() io.Writer {
	if a.Stdout != nil {
		return a.Stdout
	}
	return os.Stdout
}

func (a *App) stderr() io.Writer {
	if a.Stderr != nil {
		return a.Stderr
	}
	return os.Stderr
}

func (a *App) inputReader() *bufio.Reader {
	if a.input != nil {
		return a.input
	}
	a.input = bufio.NewReader(a.stdin())
	return a.input
}

func installInterruptHandler(screen *screen, cancel context.CancelFunc) func() {
	signals := make(chan os.Signal, 2)
	signal.Notify(signals, os.Interrupt)
	stop := watchInterrupts(signals, screen, cancel)
	return func() {
		signal.Stop(signals)
		stop()
	}
}

func watchInterrupts(signals <-chan os.Signal, screen *screen, cancel context.CancelFunc) func() {
	done := make(chan struct{})
	go func() {
		interrupts := 0
		for {
			select {
			case <-done:
				return
			case <-signals:
				interrupts++
				if interrupts == 1 {
					screen.ShowNotice("已收到 Ctrl+C，再按一次 Ctrl+C 强制退出。")
					continue
				}
				screen.ShowNotice("正在强制退出...")
				cancel()
				return
			}
		}
	}()
	return func() {
		close(done)
	}
}
