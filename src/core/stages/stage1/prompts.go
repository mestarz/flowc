package stage1

import (
	"encoding/json"
	"fmt"
)

func splitPrompt(chunk Chunk, outputDir string) string {
	payload := mustJSON(chunk)
	return fmt.Sprintf(`你是 Stage 1 拆分 Agent，只做设定理解、证据抽取、冲突线索识别，不生成剧情蓝图、节点或代码。

输入 chunk:
%s

输出目录:
%s

请把 JSON 结果写入输出目录，文件数量和文件名由你决定，但每个 JSON 文件都必须符合：
{
  "chunkId": "string",
  "characters": [{
    "name": "string",
    "summary": "string",
    "evidence": [{
      "text": "string",
      "source": "string",
      "lines": [1, 1],
      "confidence": "high"
    }],
    "confidence": "high"
  }],
  "factions": [],
  "locations": [],
  "worldRules": [],
  "themes": [],
  "characterGoals": [],
  "taboos": [],
  "candidateFacts": [],
  "inferredFacts": [],
  "legacyFacts": [],
  "questionClues": []
}

要求：
- 每条材料必须有 evidence，包含 text/source/lines/confidence；evidence 必须使用数组，即使只有一条证据。
- lines 必须使用 [startLine, endLine]，即使只有单行也写成 [12, 12]。
- chunk.parts 记录了 chunk 内每个原始文件片段；textStartLine/textEndLine 是该片段在 chunk.text 内的位置，startLine/endLine 是原始文件行号。
- evidence.source 和 evidence.lines 必须指向 parts 中的原始 source 与原始行号，不要使用 "multiple" 作为 source。
- 旧草稿、旧 Lua、聊天记录只能进入 legacyFacts 或带 legacy 语义的条目，不得覆盖 canon。
- 无证据的结论不要输出。
- 推断内容必须进入 inferredFacts。
`, payload, outputDir)
}

func reviewPrompt(splits []SplitOutput, outputDir string) string {
	payload := mustJSON(splits)
	return fmt.Sprintf(`你是 Stage 1 审查 Agent，负责审查拆分 Agent 输出。

拆分结果:
%s

输出目录:
%s

请把 JSON 结果写入输出目录，文件数量和文件名由你决定，但每个 JSON 文件都必须符合：
{
  "findings": [{
    "id": "string",
    "targetId": "string",
    "summary": "string",
    "action": "string",
    "reason": "string",
    "evidence": [{
      "text": "string",
      "source": "string",
      "lines": [1, 1],
      "confidence": "high"
    }],
    "blockedFields": []
  }],
  "conflicts": [],
  "questions": []
}

审查重点：
- evidence 是否支持结论。
- 是否存在过度推断。
- 是否缺少来源。
- 是否和其他材料冲突。
- 是否需要降级为 inferred 或 legacy。

无法确定的问题放入 questions，每个问题必须包含 question/recommendation/reason/impact/evidence/blockedFields。evidence 必须使用数组，lines 必须使用 [startLine, endLine]。
`, payload, outputDir)
}

func conflictPrompt(splits []SplitOutput, review *ReviewOutput, outputDir string) string {
	payload := mustJSON(map[string]any{
		"splits": splits,
		"review": review,
	})
	return fmt.Sprintf(`你是 Stage 1 冲突解决 Agent，负责尝试解决审查阶段发现的冲突。

材料与审查结果:
%s

输出目录:
%s

请把 JSON 结果写入输出目录，文件数量和文件名由你决定，但每个 JSON 文件都必须符合：
{
  "resolvedDecisions": [{
    "id": "string",
    "text": "string",
    "reason": "string",
    "evidence": [{
      "text": "string",
      "source": "string",
      "lines": [1, 1],
      "confidence": "high"
    }]
  }],
  "conflicts": [],
  "questions": []
}

处理规则：
- canon 文档优先于 legacy。
- 用户最新回答优先于旧材料。
- 无法确定时不强行解决，保留 unresolved conflict，并生成 grill-to question。
- 每个 question 必须包含 question/recommendation/reason/impact/evidence/blockedFields。evidence 必须使用数组，lines 必须使用 [startLine, endLine]。
`, payload, outputDir)
}

func mustJSON(value any) string {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data)
}
