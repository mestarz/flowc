# 实现 Stage 2 剧情蓝图生成

| 字段 | 内容 |
| --- | --- |
| 编号 | 003 |
| 类型 | feature |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

Stage 2 需要把 Stage 1 SMP 转换为 Narrative Blueprint，作为 Stage 3 拆分事件节点的输入。

## 目标

- 读取 Stage 1 SMP 和 confirmed decisions。
- 生成主线蓝图、蓝图图谱、证据报告、推理验证报告和问题队列。
- 保持 Stage 2 不生成事件节点或代码。

## 实现内容

- 新增 Stage 2 核心数据结构和编排器。
- 新增本地 Agent 基线实现。
- 新增 SMP YAML 子集解析和 Stage 2 输出写入。
- 新增单元测试覆盖蓝图生成与 evidence 继承。

## 修改文件清单

- `src/core/agent/stages/stage2/docs/DESIGN.md`
- `src/core/stages/stage2/types.go`
- `src/core/stages/stage2/orchestrator.go`
- `src/core/stages/stage2/prompts.go`
- `src/core/stages/stage2/io.go`
- `src/core/stages/stage2/local_agents.go`
- `src/core/stages/stage2/orchestrator_test.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
