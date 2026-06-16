package stage1

func storyMaterialPackSchemaPrompt() string {
	return `StoryMaterialPack JSON 结构要求：
- 顶层只能使用这些业务字段：project, sources, characters, factions, locations, worldRules, themes, characterGoals, taboos, canonFacts, inferredFacts, legacyFacts, conflicts, openQuestions, confirmedDecisions, metadata。
- 不要输出 facts、relationships、artifacts、schema、stage 等未定义顶层字段。
- project 必须是字符串，例如 "storyc"，不允许写成 {"name":"...","summary":"..."} 对象。project 可写空字符串，程序会覆盖。
- sources 元素格式：{"id":"src_001","path":"story/xxx.md"}。
- characters/factions/locations/worldRules/themes/characterGoals/taboos 元素格式：{"name":"名称","summary":"摘要","evidence":[Evidence],"confidence":"high|medium|low"}。
- canonFacts/inferredFacts/legacyFacts 元素格式：{"id":"fact_001","text":"事实文本","kind":"canon|inferred|legacy","evidence":[Evidence],"confidence":"high|medium|low"}。
- conflicts 元素格式：{"id":"conflict_001","summary":"冲突摘要","status":"open|resolved","options":[{"text":"方案","priority":"high|medium|low","evidence":[Evidence]}],"resolution":"处理结论","evidence":[Evidence]}。
- openQuestions 元素格式：{"id":"q_001","question":"问题","recommendation":"建议","reason":"原因","impact":["影响"],"evidence":[Evidence],"blockedFields":["受阻字段"]}。
- confirmedDecisions 元素格式：{"id":"decision_001","text":"决策","reason":"原因","evidence":[Evidence]}。
- metadata 格式：{"generatedAt":"","sourceCount":0}，generatedAt 和 sourceCount 可留空或 0，程序会覆盖。
- Evidence 必须是对象，不允许写成字符串 ID 数组。格式：{"text":"证据原文或摘要","source":"src_001","lines":[1,2],"confidence":"high|medium|low"}。
- 所有 evidence.source 必须引用 sources 中存在的 id。
`
}
