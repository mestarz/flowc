# Loop 运行记录目录统一为 .storyc

| 字段 | 内容 |
| --- | --- |
| 编号 | 024 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

项目稳定产物目录已经统一为 `.storyc/`，但公共 loop 运行记录仍写入旧目录 `.storyz/runs/`，导致执行自定义 loop 或 stage 时出现额外 `.storyz` 目录。

## 目标

- 将公共 loop 运行记录目录统一为 `.storyc/runs/`。
- 清理当前源码和设计文档中的旧 `.storyz` 命名。
- 保持 stage 正式产物目录不变。

## 实现内容

- `loop.Engine` 的 round 目录从 `.storyz/runs/{workflow_id}/round_XXX/` 改为 `.storyc/runs/{workflow_id}/round_XXX/`。
- Stage1 目录输入跳过规则移除旧 `.storyz`。
- 更新 loop、stage1、stage2、stage3 设计文档中的运行记录路径。
- 更新 loop 与 stage 单元测试断言。

## 修改文件清单

- `src/core/loop/engine.go`
- `src/core/loop/engine_test.go`
- `src/core/loop/docs/DESIGN.md`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/orchestrator_test.go`
- `src/core/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage2/orchestrator_test.go`
- `src/core/stages/stage2/docs/DESIGN.md`
- `src/core/stages/stage3/orchestrator_test.go`
- `src/core/stages/stage3/docs/DESIGN.md`
- `docs/issues/023-feature-core-cmd-custom-loop-260615-done.md`

## 验证结果

- `GOCACHE=/tmp/storyc/go-build-cache go test ./...` 通过。
- `GOCACHE=/tmp/storyc/go-build-cache ./build.sh` 通过。
