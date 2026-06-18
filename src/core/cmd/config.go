package cmd

import (
	storyworkflow "flowc/core/workflow/storyc"
	waterfallworkflow "flowc/core/workflow/waterfall"
)

const defaultModel = "gpt-5.4-mini"

type cliConfig struct {
	AgentName  string
	Model      string
	Ask        bool
	Workflow   string
	StartStage string
	Sources    []string
	Goal       string
	Validation string
}

func parseArgs(args []string) (cliConfig, bool) {
	config := cliConfig{AgentName: "codex", Model: defaultModel}
	for len(args) > 0 {
		switch args[0] {
		case "--agent":
			if len(args) < 2 {
				return cliConfig{}, false
			}
			config.AgentName = args[1]
			args = args[2:]
		case "--model":
			if len(args) < 2 {
				return cliConfig{}, false
			}
			config.Model = args[1]
			args = args[2:]
		case "-ask":
			config.Ask = true
			args = args[1:]
		case "--workflow":
			if len(args) < 2 {
				return cliConfig{}, false
			}
			config.Workflow = args[1]
			args = args[2:]
		case "--start-stage":
			if len(args) < 2 {
				return cliConfig{}, false
			}
			config.StartStage = args[1]
			args = args[2:]
		case "--source":
			if len(args) < 2 || isFlag(args[1]) {
				return cliConfig{}, false
			}
			args = args[1:]
			for len(args) > 0 && !isFlag(args[0]) {
				config.Sources = append(config.Sources, args[0])
				args = args[1:]
			}
		case "--goal":
			if len(args) < 2 {
				return cliConfig{}, false
			}
			config.Goal = args[1]
			args = args[2:]
		case "--validation":
			if len(args) < 2 {
				return cliConfig{}, false
			}
			config.Validation = args[1]
			args = args[2:]
		default:
			return cliConfig{}, false
		}
	}

	customLoop := config.Goal != "" || config.Validation != ""
	if customLoop {
		return config, config.Goal != "" && config.Validation != "" && config.Workflow == "" && config.StartStage == "" && len(config.Sources) == 0
	}
	return config, validWorkflow(config) && validWorkflowStartStage(config) && validWorkflowSources(config)
}

func isFlag(value string) bool {
	return len(value) > 0 && value[0] == '-'
}

func validWorkflow(config cliConfig) bool {
	return config.Workflow == "storyc" || config.Workflow == "waterfall"
}

func validWorkflowStartStage(config cliConfig) bool {
	switch config.Workflow {
	case "storyc":
		return validStartStage(config.StartStage, storyworkflow.StageIDs())
	case "waterfall":
		return validStartStage(config.StartStage, waterfallworkflow.StageIDs())
	}
	return false
}

func validStartStage(stage string, stages []string) bool {
	if stage == "" {
		return true
	}
	for _, candidate := range stages {
		if stage == candidate {
			return true
		}
	}
	return false
}

func validWorkflowSources(config cliConfig) bool {
	if len(config.Sources) > 0 {
		return true
	}
	return config.StartStage != "" && config.StartStage != "stage1"
}
