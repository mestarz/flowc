package main

import (
	"context"
	"fmt"
	"os"

	"storyc/core/agent"
	"storyc/core/agent/codex"
	"storyc/core/stages/stage1"
	"storyc/core/stages/stage2"
	"storyc/core/stages/stage3"
)

type cliConfig struct {
	AgentName string
	Command   string
	Args      []string
}

func main() {
	config, ok := parseArgs(os.Args[1:])
	if !ok {
		printUsage()
		return
	}

	switch config.Command {
	case "stage1":
		runStage1(config)
	case "stage2":
		runStage2(config)
	case "stage3":
		runStage3(config)
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println("usage: storyc [--agent local|codex] stage1 <source...> | stage2 <主线目标> | stage3")
}

func parseArgs(args []string) (cliConfig, bool) {
	config := cliConfig{AgentName: "local"}
	for len(args) > 0 {
		if args[0] != "--agent" {
			break
		}
		if len(args) < 2 {
			return cliConfig{}, false
		}
		config.AgentName = args[1]
		args = args[2:]
	}
	if len(args) == 0 {
		return cliConfig{}, false
	}
	config.Command = args[0]
	config.Args = args[1:]
	return config, true
}

func runStage1(config cliConfig) {
	sources := config.Args
	if len(sources) == 0 {
		fmt.Println("usage: storyc stage1 <source...>")
		os.Exit(1)
	}
	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	result, err := stage1.Run(context.Background(), stage1.Request{
		WorkDir: workDir,
		Sources: sources,
		Agent:   stage1Agent(config.AgentName),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.MaterialPackPath)
}

func runStage2(config cliConfig) {
	if len(config.Args) == 0 {
		fmt.Println("usage: storyc stage2 <主线目标>")
		os.Exit(1)
	}
	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	result, err := stage2.Run(context.Background(), stage2.Request{
		WorkDir: workDir,
		Goal:    config.Args[0],
		Agent:   stage2Agent(config.AgentName),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.MainlineBlueprintPath)
}

func runStage3(config cliConfig) {
	workDir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	result, err := stage3.Run(context.Background(), stage3.Request{
		WorkDir: workDir,
		Agent:   stage3Agent(config.AgentName),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.EventDraftsPath)
}

func stage1Agent(agentName string) agent.Agent {
	if agentName == "codex" {
		return newStatusAgent("stage1", agentName, codex.NewClient())
	}
	if agentName == "local" {
		return newStatusAgent("stage1", agentName, stage1.NewLocalAgent())
	}
	panic("unknown agent: " + agentName)
}

func stage2Agent(agentName string) agent.Agent {
	if agentName == "codex" {
		return newStatusAgent("stage2", agentName, codex.NewClient())
	}
	if agentName == "local" {
		return newStatusAgent("stage2", agentName, stage2.NewLocalAgent())
	}
	panic("unknown agent: " + agentName)
}

func stage3Agent(agentName string) agent.Agent {
	if agentName == "codex" {
		return newStatusAgent("stage3", agentName, codex.NewClient())
	}
	if agentName == "local" {
		return newStatusAgent("stage3", agentName, stage3.NewLocalAgent())
	}
	panic("unknown agent: " + agentName)
}
