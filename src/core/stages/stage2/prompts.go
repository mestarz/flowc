package stage2

import (
	"encoding/json"
	"fmt"
)

func blueprintPrompt(goal string, pack StoryMaterialPack, outputDir string) string {
	return fmt.Sprintf(`你是 Stage 2 Narrative Blueprint Agent，只负责从 SMP 生成大粒度剧情蓝图。

用户目标:
%s

Story Material Pack:
%s

输出目录:
%s

请把 JSON 结果写入输出目录，文件数量和文件名由你决定，但每个 JSON 文件都必须符合：
{
  "blueprints": [],
  "questions": []
}

要求：
- 只生成必要剧情阶段，不生成具体事件节点。
- 每个 blueprint 必须单进多出，包含 entry.from 和 exits。
- 每个 blueprint 必须保留 evidence。
- legacyFacts 不得作为主依据。
- 无证据或证据不足的蓝图必须标记 status 为 needs_confirmation，并生成 question。
`, goal, mustJSON(pack), outputDir)
}

func reviewPrompt(pack StoryMaterialPack, blueprints []Blueprint, graph BlueprintGraph, outputDir string) string {
	return fmt.Sprintf(`你是 Stage 2 推理链条验证 Agent，负责验证蓝图是否忠实于 SMP。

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
- 阶段目标是否有事实依据。
- 角色行为是否符合 SMP。
- 是否使用 legacyFacts 作为主依据。
- 玩家为什么进入下一个阶段。
- 成功、失败、部分成功是否都有后果。
- 是否存在缺失阶段、无意义出口或无法验证的因果链。
`, mustJSON(map[string]any{
		"pack":       pack,
		"blueprints": blueprints,
		"graph":      graph,
	}), outputDir)
}

func mustJSON(value any) string {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data)
}
