package stage3

import (
	"encoding/json"
	"fmt"
)

func eventPrompt(blueprints []Blueprint, graph BlueprintGraph, outputDir string) string {
	return fmt.Sprintf(`你是 Stage 3 核心分支拆分 Agent，只能基于 Stage 2 产物生成事件节点草稿。

输入:
%s

输出目录:
%s

请把 JSON 结果写入输出目录，文件数量和文件名由你决定，但每个 JSON 文件都必须符合：
{
  "events": [],
  "questions": []
}

要求：
- 不重新读取 Stage 1 材料或原始文档。
- 不改变蓝图阶段目标、出口含义或核心结论。
- 每个蓝图至少生成一组事件节点。
- 每个蓝图出口都必须有对应结果节点，并继承 meaning 和 to。
- 额外事件必须 optional=true, impact=flavor, affectsMainBranch=false。
`, mustJSON(map[string]any{
		"blueprints": blueprints,
		"graph":      graph,
	}), outputDir)
}

func reviewPrompt(blueprints []Blueprint, graph BlueprintGraph, events []EventDraft, outputDir string) string {
	return fmt.Sprintf(`你是 Stage 3 验证 Agent，负责验证事件节点是否忠实于 Stage 2 蓝图。

输入:
%s

输出目录:
%s

请把 JSON 结果写入输出目录，文件数量和文件名由你决定，但每个 JSON 文件都必须符合：
{
  "findings": [],
  "questions": []
}

检查：
- 是否保留蓝图阶段目标。
- 是否保留每个出口含义。
- 是否存在缺失出口。
- 是否新增影响主分支的剧情。
- 是否提前揭露 forbidden 信息。
- 节点之间因果是否连续。
`, mustJSON(map[string]any{
		"blueprints": blueprints,
		"graph":      graph,
		"events":     events,
	}), outputDir)
}

func mustJSON(value any) string {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data)
}
