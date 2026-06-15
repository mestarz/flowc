package stage3

// Config 描述 Stage 3 可配置参数。
type Config struct {
	// GraphDir 控制可浏览剧情图输出目录名。
	//
	// 默认值 `graph` 对应 `.storyc/stage3/graph/`。
	// 浏览器或可视化工具通常会读取该目录下的 `graph_view.json`。
	GraphDir string

	// EventsDir 控制事件草稿根目录名。
	//
	// 默认值 `events` 对应 `.storyc/stage3/events/`。
	// `event_drafts.json` 会写入该目录。
	EventsDir string

	// EventFilesDir 控制单事件 YAML 文件的子目录名。
	//
	// 默认值 `events` 对应 `.storyc/stage3/events/events/`。
	// 修改该值只影响单事件 YAML 文件位置，不影响 `event_drafts.json`。
	EventFilesDir string

	// ReviewDir 控制验证报告输出目录名。
	//
	// 默认值 `review` 对应 `.storyc/stage3/review/`。
	// 分支证据报告和验证报告都会写入该目录。
	ReviewDir string

	// QuestionsDir 控制 grill-to 问题队列输出目录名。
	//
	// 默认值 `questions` 对应 `.storyc/stage3/questions/`。
	// 修改该值后，人工澄清流程需要同步读取新的目录。
	QuestionsDir string

	// DecisionsDir 控制 confirmed decisions 和 decision log 的输出目录名。
	//
	// 默认值 `decisions` 对应 `.storyc/stage3/decisions/`。
	// 后续导出阶段如果依赖该目录，修改前需要同步检查下游读取路径。
	DecisionsDir string
}

// DefaultConfig 是 Stage 3 编译期默认配置。
//
// 本项目不读取外部 config.yaml。开发者如需调整 Stage 3 行为，直接修改该变量并重新编译。
// 不建议在运行过程中修改该变量；它应被视为编译进二进制的默认配置表。
var DefaultConfig = Config{
	GraphDir:      "graph",
	EventsDir:     "events",
	EventFilesDir: "events",
	ReviewDir:     "review",
	QuestionsDir:  "questions",
	DecisionsDir:  "decisions",
}
