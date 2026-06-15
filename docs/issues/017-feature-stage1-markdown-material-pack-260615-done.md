# 生成 Stage 1 Markdown 材料包

| 字段 | 内容 |
| --- | --- |
| 编号 | 017 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

Stage 1 需要按照 `OUT_DEFINE.md` 输出以 Markdown 为主的 Story Material Pack，方便开发者审查、修改和版本管理。

## 目标

- 在 `.storyc/stage1/material_pack/` 下生成 Markdown 材料包。
- 保留机器可读 manifest、证据链 JSON 和旧 YAML/JSON 兼容文件。
- 让人物目标、禁忌进入最终 SMP 和 Markdown 输出。
- 同步 Stage 1 设计文档。

## 实现内容

- 新增 `README.md`、`manifest.json` 和中文分类目录输出。
- 生成角色、阵营、地点、世界规则、主题、剧情发展、冲突疑问和证据链 Markdown。
- 新增 `证据链/evidence_index.json` 和 `证据链/source_map.md`。
- 将 `characterGoals`、`taboos` 写入最终 SMP。
- 修正 `OUT_DEFINE.md` 中旧 `.storyz` 目录名为 `.storyc`。

## 修改文件清单

- `src/core/agent/stages/stage1/docs/OUT_DEFINE.md`
- `src/core/agent/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage1/types.go`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/write.go`
- `src/core/stages/stage1/orchestrator_test.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
