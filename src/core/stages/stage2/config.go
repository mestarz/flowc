package stage2

// Config 描述 Stage 2 可配置参数。
type Config struct {
	// BlueprintsDir 控制单个蓝图 YAML 文件的输出目录名。
	//
	// 默认值 `blueprints` 对应 `.storyc/stage2/blueprints/`。
	// 修改该值会影响 Stage 3 或外部工具查找蓝图文件的位置。
	BlueprintsDir string

	// QuestionsDir 控制 grill-to 问题队列输出目录名。
	//
	// 默认值 `questions` 对应 `.storyc/stage2/questions/`。
	// 修改该值后，人工澄清流程需要同步读取新的目录。
	QuestionsDir string

	// DecisionsDir 控制 confirmed decisions 和 decision log 的输出目录名。
	//
	// 默认值 `decisions` 对应 `.storyc/stage2/decisions/`。
	// Stage 3 默认从该目录读取 Stage 2 决策，修改前需要同步检查下游读取路径。
	DecisionsDir string
}

// DefaultConfig 是 Stage 2 编译期默认配置。
//
// 本项目不读取外部 config.yaml。开发者如需调整 Stage 2 行为，直接修改该变量并重新编译。
// 不建议在运行过程中修改该变量；它应被视为编译进二进制的默认配置表。
var DefaultConfig = Config{
	BlueprintsDir: "blueprints",
	QuestionsDir:  "questions",
	DecisionsDir:  "decisions",
}
