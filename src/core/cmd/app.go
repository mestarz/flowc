package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"storyc/core/agent"
	"storyc/core/agent/codex"
	"storyc/core/loop"
	"storyc/core/stages/stage1"
	"storyc/core/stages/stage2"
	"storyc/core/stages/stage3"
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
	input        *bufio.Reader
}

// Execute 运行 storyc 命令入口。
func Execute(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) error {
	screen := newScreen(stderr)
	screen.Start()
	defer screen.Finish()

	app := App{
		Stdin:        stdin,
		Stdout:       stdout,
		Stderr:       screen,
		NewAgent:     defaultAgent,
		MaxLoopTurns: 3,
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

	switch config.Command {
	case "stage1":
		return a.runStage1(config)
	case "stage2":
		return a.runStage2(config)
	case "stage3":
		return a.runStage3(config)
	default:
		a.printUsage()
		return nil
	}
}

func (a *App) printUsage() {
	fmt.Fprintln(a.stdout(), "usage: storyc [--agent codex] [--model <模型>] stage1 <source...> | stage2 <主线目标> | stage3")
	fmt.Fprintln(a.stdout(), "       storyc [--agent codex] [--model <模型>] --goal <目标> --validation <验证目标>")
}

func (a *App) runStage1(config cliConfig) error {
	if len(config.Args) == 0 {
		fmt.Fprintln(a.stdout(), "usage: storyc stage1 <source...>")
		return nil
	}
	workDir, err := a.workDir()
	if err != nil {
		return err
	}
	result, err := stage1.Run(context.Background(), stage1.Request{
		WorkDir:      workDir,
		Sources:      config.Args,
		Agent:        a.agent("stage1", config.AgentName),
		Model:        config.Model,
		MaxIteration: a.maxLoopTurns(),
		UserInput:    a.askUser,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(a.stdout(), result.MaterialPackPath)
	return nil
}

func (a *App) runStage2(config cliConfig) error {
	if len(config.Args) == 0 {
		fmt.Fprintln(a.stdout(), "usage: storyc stage2 <主线目标>")
		return nil
	}
	workDir, err := a.workDir()
	if err != nil {
		return err
	}
	result, err := stage2.Run(context.Background(), stage2.Request{
		WorkDir:      workDir,
		Goal:         config.Args[0],
		Agent:        a.agent("stage2", config.AgentName),
		Model:        config.Model,
		MaxIteration: a.maxLoopTurns(),
		UserInput:    a.askUser,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(a.stdout(), result.MainlineBlueprintPath)
	return nil
}

func (a *App) runStage3(config cliConfig) error {
	workDir, err := a.workDir()
	if err != nil {
		return err
	}
	result, err := stage3.Run(context.Background(), stage3.Request{
		WorkDir:      workDir,
		Agent:        a.agent("stage3", config.AgentName),
		Model:        config.Model,
		MaxIteration: a.maxLoopTurns(),
		UserInput:    a.askUser,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(a.stdout(), result.EventDraftsPath)
	return nil
}

func (a *App) runCustomLoop(config cliConfig) error {
	workDir, err := a.workDir()
	if err != nil {
		return err
	}
	outputDir := filepath.Join(workDir, ".storyc", "custom_loop")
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
	}.Run(context.Background(), loop.RunRequest{
		Goal:       customGoal{Text: config.Goal},
		Evaluation: customEvaluation{Text: config.Validation},
		WorkflowID: customWorkflowID,
		Context: loop.GoalContext{
			ProjectDir: workDir,
			WorkDir:    workDir,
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
	_ = ctx
	fmt.Fprintln(a.stdout(), "ASK_USER")
	if req.Reason != "" {
		fmt.Fprintln(a.stdout(), req.Reason)
	}
	if req.Question != "" {
		fmt.Fprintln(a.stdout(), req.Question)
	}
	if req.RecommendedAnswer != "" {
		fmt.Fprintln(a.stdout(), "建议："+req.RecommendedAnswer)
	}
	fmt.Fprint(a.stdout(), "> ")

	answer, err := a.inputReader().ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	answer = strings.TrimRight(answer, "\r\n")
	if answer == "" && err != nil {
		return "", err
	}
	return answer, nil
}

func (a *App) agent(stage string, agentName string) agent.Agent {
	factory := a.NewAgent
	if factory == nil {
		factory = defaultAgent
	}
	return factory(stage, agentName, a.stderr())
}

func defaultAgent(stage string, agentName string, writer io.Writer) agent.Agent {
	if agentName == "codex" {
		client := codex.NewClient()
		client.EventWriter = writer
		return &statusAgent{
			stage:     stage,
			agentName: agentName,
			inner:     client,
			writer:    writer,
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
