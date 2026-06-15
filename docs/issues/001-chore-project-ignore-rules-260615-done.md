# 补充项目忽略规则与阶段规则

| 字段 | 内容 |
| --- | --- |
| 编号 | 001 |
| 类型 | chore |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

Stage 运行会生成 `.storyz/` 中间产物，项目也需要将长期阶段约束沉淀到 `rules/`。

## 目标

- 忽略本地运行产物和 Go 构建产物。
- 记录 Stage 1/2/3 的长期执行约束。

## 实现内容

- 新增 `.gitignore`。
- 新增 Stage 1、Stage 2、Stage 3 规则文件。

## 修改文件清单

- `.gitignore`
- `rules/stage1-material-pack.md`
- `rules/stage2-blueprint.md`
- `rules/stage3-event-draft.md`

## 验证结果

- `git status` 检查通过。
