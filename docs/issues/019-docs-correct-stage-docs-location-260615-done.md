# 修正 Stage 文档目录位置

| 字段 | 内容 |
| --- | --- |
| 编号 | 019 |
| 类型 | docs |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

上一轮将 Stage 文档放到了 Agent 模块下，但开发者确认目标目录应为 `src/core/stages/stageX/docs/`，与 Agent 模块无关。

## 目标

- 将 Stage 文档调整到正确的 `src/core/stages/stageX/docs/` 目录。
- 同步修正仓库内文档路径引用。
- 保持 Stage 1 `DESIGN.md` 与 `OUT_DEFINE.md` 的说明关系不变。

## 实现内容

- 迁移 Stage 1、Stage 2、Stage 3 文档到 `src/core/stages/stageX/docs/`。
- 更新历史 issue 文档中的错误文档路径。
- 保留 Stage 1 `DESIGN.md` 中对同目录 `OUT_DEFINE.md` 的说明。

## 修改文件清单

- `src/core/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage1/docs/OUT_DEFINE.md`
- `src/core/stages/stage2/docs/DESIGN.md`
- `src/core/stages/stage3/docs/DESIGN.md`
- `docs/issues/*.md`

## 验证结果

- `rg` 检查错误文档路径无残留。
