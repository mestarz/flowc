package stage1

func storyMaterialPackSchemaPrompt() string {
	return `StoryMaterialPack JSON 结构要求：
- 顶层只能使用这些业务字段：project, sources, documents, openQuestions, confirmedDecisions, metadata。
- 不要输出 characters、world、events、facts、relationships、artifacts、schema、stage 等未定义顶层字段。
- project 必须是字符串，例如 "storyc"，不允许写成 {"name":"...","summary":"..."} 对象。project 可写空字符串，程序会覆盖。
- sources 元素格式：{"id":"src_001","path":"story/xxx.md"}。
- documents 元素格式：{"category":"characters|world|events","name":"名称","fileName":"名称.md","content":"Markdown 正文","evidence":[Evidence]}。
- documents 只允许 characters、world 和 events 三类；原始输入不限制文件类型，但最终材料文档只整理为 Markdown。
- characters 文档应参考原始人物文件写法，保留人物目标、人生来路、当前矛盾、后续方向等适合该角色的章节。
- world 文档应参考原始世界设定文件写法，保留核心定位、规则说明、剧情作用等适合该设定的章节。
- events 文档应收集具体故事、剧情片段、关键经历和已发生冲突，保留事件经过、参与者、结果影响和后续可引用线索。
- 当存在两个以上事件时，documents 中必须包含 category="events"、fileName="event_timeline.md" 的时间线文档，记录大致时间顺序、必然先后、可并行/可错开事件和顺序待确认项。
- fileName 必须是最终 Markdown 文件名，例如 "艾伦.md"、"冬末镇.md"。
- content 必须是完整 Markdown 文本，以 "# 名称" 开头，不要只写摘要。
- openQuestions 元素格式：{"id":"q_001","question":"问题","recommendation":"建议","reason":"原因","impact":["影响"],"evidence":[Evidence],"blockedFields":["受阻字段"]}。
- confirmedDecisions 元素格式：{"id":"decision_001","text":"决策","reason":"原因","evidence":[Evidence]}。
- metadata 格式：{"generatedAt":"","sourceCount":0}，generatedAt 和 sourceCount 可留空或 0，程序会覆盖。
- Evidence 必须是对象，不允许写成字符串 ID 数组。格式：{"text":"证据原文或摘要","source":"src_001","lines":[1,2],"confidence":"high|medium|low"}。
- 所有 evidence.source 必须引用 sources 中存在的 id。
`
}
