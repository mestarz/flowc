package stage1

// Config 描述 Stage 1 可配置参数。
type Config struct {
	// ChunkTargetTokens 控制常规 chunk 的目标 token 上限。
	//
	// 默认值 12000 表示 Orchestrator 会尽量把多个小文件合并到接近 12k token 的 chunk。
	// token 使用近似估算：中文等非 ASCII 字符按 1 token，ASCII 按约 4 字符 1 token。
	// 该值是“填充目标”，不是单文件硬切线；单个文件超过该值但未超过 MaxSingleFileTokens 时保持完整。
	ChunkTargetTokens int

	// ChunkTargetLines 控制常规 chunk 的目标行数上限。
	//
	// 默认值 1000 表示多个小文件合并时，chunk 总行数尽量不超过 1000 行。
	// 该值同样只用于多文件打包；单个文件超过 1000 行但未超过 MaxSingleFileTokens 时不会被拆开。
	ChunkTargetLines int

	// MaxSingleFileTokens 控制单文件保持完整的最大 token 上限。
	//
	// 默认值 64000 表示单文件超过常规目标后，仍会整体送入拆分 Agent，直到近似 token 超过 64k。
	// 只有单文件超过该值时，Orchestrator 才会按行切分该文件，避免超过 Agent 可处理上限。
	MaxSingleFileTokens int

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
	ChunkTargetTokens:   12000,
	ChunkTargetLines:    1000,
	MaxSingleFileTokens: 64000,
	SkipDirs:            []string{".storyc"},
}
