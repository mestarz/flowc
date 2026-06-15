package stage3

// Config 描述 Stage 3 可配置参数。
type Config struct {
	GraphDir      string
	EventsDir     string
	EventFilesDir string
	ReviewDir     string
	QuestionsDir  string
	DecisionsDir  string
}

// DefaultConfig 返回 Stage 3 默认配置。
func DefaultConfig() Config {
	return Config{
		GraphDir:      "graph",
		EventsDir:     "events",
		EventFilesDir: "events",
		ReviewDir:     "review",
		QuestionsDir:  "questions",
		DecisionsDir:  "decisions",
	}
}

func (c Config) withDefaults() Config {
	defaultConfig := DefaultConfig()
	if c.GraphDir == "" {
		c.GraphDir = defaultConfig.GraphDir
	}
	if c.EventsDir == "" {
		c.EventsDir = defaultConfig.EventsDir
	}
	if c.EventFilesDir == "" {
		c.EventFilesDir = defaultConfig.EventFilesDir
	}
	if c.ReviewDir == "" {
		c.ReviewDir = defaultConfig.ReviewDir
	}
	if c.QuestionsDir == "" {
		c.QuestionsDir = defaultConfig.QuestionsDir
	}
	if c.DecisionsDir == "" {
		c.DecisionsDir = defaultConfig.DecisionsDir
	}
	return c
}
