package stage2

import (
	"strings"

	"flowc/core/loop"
)

// StoryStructureGoal 定义 Stage 2 的唯一生成目标。
type StoryStructureGoal struct{}

func (g StoryStructureGoal) Name() string {
	return "Stage 2 Story Structure"
}

func (g StoryStructureGoal) BuildPrompt(ctx loop.GoalContext) string {
	var builder strings.Builder
	builder.WriteString("你是 Stage 2 故事结构规划 Agent。请基于 Stage 1 Story Material Pack 生成 Story Structure Plan 文档。\n\n")
	builder.WriteString("阶段边界：\n")
	builder.WriteString("- 本阶段只决定故事如何被组织，不生成 Narrative Blueprint 事件文档，不生成 Stage 4 事件节点或代码。\n")
	builder.WriteString("- 输出是 Markdown，不是 JSON，不要输出 JSON 对象或数组。\n")
	builder.WriteString("- 只向输出目录写入 story_structure_plan.md。\n")
	builder.WriteString("- 证据不足或需要开发者确认的问题集中写入“开放问题”。\n\n")
	builder.WriteString("结构规划目标：\n")
	builder.WriteString("- 判断当前素材最适合的主结构：三幕式、起承转合、英雄之旅、女性英雄之旅、救猫咪节拍表、三个世界等。\n")
	builder.WriteString("- 选择 1 个主结构，并选择 1 到 2 个辅助结构镜头；辅助结构只用于校准主题、冲突、张力或信息揭示，不要把所有理论混用。\n")
	builder.WriteString("- 把 Stage 1 中已有事件、角色动机和世界规则映射到结构阶段。\n")
	builder.WriteString("- 找出结构缺口，例如缺少开端诱因、过渡承压、核心冲突升级、危机代价、高潮选择、结局余波。\n")
	builder.WriteString("- 规划张力曲线、信息揭示顺序、主角关系变化和失败代价。\n")
	builder.WriteString("- 给后续蓝图阶段提供可执行约束，但不直接拆蓝图事件。\n\n")
	builder.WriteString("story_structure_plan.md 必须包含以下章节：\n")
	builder.WriteString("1. 结构选择：写清主结构、辅助结构镜头、选择理由和弃用结构理由。\n")
	builder.WriteString("2. 核心前提：写清主题、故事前提、主角欲望、核心对抗、道德或价值冲突。\n")
	builder.WriteString("3. 主结构映射：按主结构阶段列出已知材料、应承担的剧情功能、缺口和证据。\n")
	builder.WriteString("4. 扩展结构镜头：用辅助结构补充冲突升级、道德前提、三个世界、救猫咪节拍或叙事弧线等观察。\n")
	builder.WriteString("5. 张力曲线：说明铺垫、升级、反转、危机、高潮、释放和余波如何排列。\n")
	builder.WriteString("6. 信息揭示计划：写清每个阶段必须揭示、必须隐藏和可以延后揭示的内容。\n")
	builder.WriteString("7. 结构缺口与开放问题：只列真正影响蓝图生成的缺口，不要泛泛提问。\n")
	builder.WriteString("8. 给蓝图阶段的约束：写清后续生成大事件蓝图时必须遵守的结构功能、禁区和扩展方向。\n\n")
	builder.WriteString("结构手法参考：\n")
	builder.WriteString("- 三幕式适合清晰的建立、对抗、解决。\n")
	builder.WriteString("- 起承转合适合章节感强、转折清晰的主线。\n")
	builder.WriteString("- 英雄之旅适合外部冒险和身份转变。\n")
	builder.WriteString("- 女性英雄之旅适合身份撕裂、内在整合和关系重建。\n")
	builder.WriteString("- 救猫咪节拍表适合节奏强、商业化转折明确的剧情。\n")
	builder.WriteString("- 埃格里前提和道德前提适合校准主题、人物选择和冲突必然性。\n")
	builder.WriteString("- 杰克·哈特叙事弧线适合检查张力递进和释放。\n\n")
	builder.WriteString("读取要求：\n")
	builder.WriteString("- 先列出实际存在的材料文件，再读取文件内容。\n")
	builder.WriteString("- 如果 events/event_timeline.md 存在，必须先读取它，再读取其他 events 文档。\n")
	builder.WriteString("- 优先从 events/ 抽象事实先后和已发生冲突；用 characters/ 校准人物欲望、弱点和关系变化；用 world/ 校准世界规则和冲突边界。\n")
	builder.WriteString("- events/ 目录可能为空；为空时基于 characters/world 中的相关剧情、关键经历和冲突苗头规划结构。\n")
	builder.WriteString("- 不要根据结构理论虚构 Stage 1 材料中不存在的事实；缺失处写成结构缺口或开放问题。\n\n")
	builder.WriteString("不要读取 Stage 1 的审计或过程产物：\n")
	builder.WriteString("- .storyc/stage1/decisions/\n")
	builder.WriteString("- .storyc/runs/\n\n")
	builder.WriteString("输出目录：")
	builder.WriteString(ctx.OutputDir)
	builder.WriteString("\n产物路径：")
	builder.WriteString(ctx.Artifact.Path)
	builder.WriteString("\n项目目录：")
	builder.WriteString(ctx.WorkDir)
	return builder.String()
}
