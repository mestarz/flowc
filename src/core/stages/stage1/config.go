package stage1

const (
	defaultMaxChunkLines = 500
)

// Config 描述 Stage 1 可配置参数。
type Config struct {
	MaxChunkLines int
	SkipDirs      []string
}

// DefaultConfig 返回 Stage 1 默认配置。
func DefaultConfig() Config {
	return Config{
		MaxChunkLines: defaultMaxChunkLines,
		SkipDirs:      []string{".storyc"},
	}
}

func (c Config) withDefaults() Config {
	defaultConfig := DefaultConfig()
	if c.MaxChunkLines == 0 {
		c.MaxChunkLines = defaultConfig.MaxChunkLines
	}
	if c.SkipDirs == nil {
		c.SkipDirs = defaultConfig.SkipDirs
	}
	return c
}
