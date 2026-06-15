# 调整 Stage 文档目录

| 字段 | 内容 |
| --- | --- |
| 编号 | 018 |
| 类型 | docs |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

Stage 相关设计文档原本放在源码实现目录下，和 Agent 编排文档边界不够清晰。开发者要求统一迁移到 `core/agent/stages/stageX/docs` 目录。

## 目标

- 将每个 Stage 的文档迁移到 `src/core/agent/stages/stageX/docs/`。
- 保持仓库内文档路径引用一致。
- 检查 Stage 1 `DESIGN.md` 是否需要补充说明。

## 实现内容

- 迁移 Stage 1、Stage 2、Stage 3 的 `DESIGN.md`。
- 迁移 Stage 1 的 `OUT_DEFINE.md`。
- 更新历史 issue 文档中的旧路径引用。
- 在 Stage 1 `DESIGN.md` 中补充与 `OUT_DEFINE.md` 的职责边界说明。

## 修改文件清单

- `src/core/agent/stages/stage1/docs/DESIGN.md`
- `src/core/agent/stages/stage1/docs/OUT_DEFINE.md`
- `src/core/agent/stages/stage2/docs/DESIGN.md`
- `src/core/agent/stages/stage3/docs/DESIGN.md`
- `docs/issues/*.md`

## 验证结果

- `rg` 检查旧 Stage 文档路径无残留。
