package stage1

// Config 描述 Stage 1 可配置参数。
type Config struct {
	// MaxChunkLines 控制原始输入切分粒度。
	//
	// 默认值 500 表示每个 chunk 最多包含 500 行。值越小，拆分 Agent 的单次输入越短，
	// 但会增加 chunk 数量和 Agent 调用次数；值越大，单次输入上下文更完整，但更容易超出模型上下文。
	// 修改该值会影响 `.storyc/stage1/chunks/` 的文件数量、chunk 编号和后续 source map。
	MaxChunkLines int

	// SkipDirs 控制目录输入时需要跳过的目录名。
	//
	// 默认跳过 `.storyc`，避免 Stage 1 把自身运行产物重新读取为故事材料。
	// 如果加入更多目录名，只会按目录名精确匹配，不做通配符匹配。
	SkipDirs []string
}

// DefaultConfig 是 Stage 1 编译期默认配置。
//
// 本项目不读取外部 config.yaml。开发者如需调整 Stage 1 行为，直接修改该变量并重新编译。
// 不建议在运行过程中修改该变量；它应被视为编译进二进制的默认配置表。
var DefaultConfig = Config{
	MaxChunkLines: 500,
	SkipDirs:      []string{".storyc"},
}
