package stage2

import "flowc/core/loop"

// StoryStructureEvaluation 定义 Stage 2 的审查规则。
type StoryStructureEvaluation struct{}

func (e StoryStructureEvaluation) Name() string {
	return "Stage 2 Story Structure Evaluation"
}

func (e StoryStructureEvaluation) BuildPrompt(ctx loop.EvaluationContext) string {
	return `请审查 Stage 2 Story Structure Plan 是否满足目标。

检查重点：
- story_structure_plan.md 是否已写入输出目录。
- 输出是否是 Markdown 结构规划，而不是 JSON、蓝图事件文档、Stage 4 事件节点或代码。
- 是否选择了 1 个主结构，并只选择 1 到 2 个辅助结构镜头。
- 主结构选择理由是否来自 Stage 1 稳定材料，而不是套用理论模板。
- 是否写清主题、故事前提、主角欲望、核心对抗、道德或价值冲突。
- 是否把已有材料映射到结构阶段，并标出结构缺口。
- 扩展结构镜头是否服务于主题、冲突、张力或信息揭示，而不是堆砌术语。
- 张力曲线是否有铺垫、升级、反转、危机、高潮、释放和余波。
- 信息揭示计划是否写清必须揭示、必须隐藏和可以延后揭示的内容。
- 给蓝图阶段的约束是否可执行，且没有直接生成蓝图事件正文。
- 关键结论是否能从 Stage 1 稳定材料中找到证据。
- 证据不足或需要开发者确认的内容是否进入开放问题。

请用 Markdown 输出审查结论，并在末尾给出机器可读结果：
RESULT: pass 或 RESULT: needs_revision 或 RESULT: ask_user 或 RESULT: failed
`
}

func (e StoryStructureEvaluation) Metrics() []loop.ValidationMetric {
	return []loop.ValidationMetric{
		{Name: "结构选择", Description: "选择一个主结构和少量辅助结构镜头，理由来自材料"},
		{Name: "结构映射", Description: "已有材料能映射到结构阶段，并标出缺口"},
		{Name: "主题冲突", Description: "主题、前提、欲望、对抗和价值冲突表达清晰"},
		{Name: "张力曲线", Description: "铺垫、升级、反转、危机、高潮和余波递进成立"},
		{Name: "信息揭示", Description: "揭示、隐藏和延后揭示边界清晰"},
		{Name: "蓝图约束", Description: "能指导后续蓝图生成，但没有越界生成蓝图事件"},
	}
}
