package stage2

// Config 描述 Stage 2 可配置参数。
type Config struct {
	BlueprintsDir string
	QuestionsDir  string
	DecisionsDir  string
}

// DefaultConfig 返回 Stage 2 默认配置。
func DefaultConfig() Config {
	return Config{
		BlueprintsDir: "blueprints",
		QuestionsDir:  "questions",
		DecisionsDir:  "decisions",
	}
}

func (c Config) withDefaults() Config {
	defaultConfig := DefaultConfig()
	if c.BlueprintsDir == "" {
		c.BlueprintsDir = defaultConfig.BlueprintsDir
	}
	if c.QuestionsDir == "" {
		c.QuestionsDir = defaultConfig.QuestionsDir
	}
	if c.DecisionsDir == "" {
		c.DecisionsDir = defaultConfig.DecisionsDir
	}
	return c
}
