package cmd

const defaultModel = "gpt-5.4-mini"

type cliConfig struct {
	AgentName  string
	Model      string
	Ask        bool
	Command    string
	Args       []string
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
			config.Command = args[0]
			config.Args = args[1:]
			args = nil
		}
	}

	customLoop := config.Goal != "" || config.Validation != ""
	if customLoop {
		return config, config.Goal != "" && config.Validation != "" && config.Command == ""
	}
	return config, config.Command != ""
}
