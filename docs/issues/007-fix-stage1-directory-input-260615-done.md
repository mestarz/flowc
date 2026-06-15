# 支持 Stage 1 目录输入

| 字段 | 内容 |
| --- | --- |
| 编号 | 007 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-15 |

## 背景

执行 `storyc stage1 story/` 时，Stage 1 将目录当作文件读取，导致 `read ... is a directory` panic。

## 目标

- Stage 1 支持文件和目录两类输入。
- 目录输入递归展开为普通文件。
- 跳过 `.storyc/` 运行产物目录，避免重复读取自身输出。

## 实现内容

- 新增输入路径展开逻辑。
- `splitSources` 在切 chunk 前先递归收集目录文件并排序。
- 更新 Stage 1 设计文档说明目录输入行为。
- 新增单元测试覆盖目录输入和 `.storyc/` 跳过逻辑。

## 修改文件清单

- `src/core/agent/stages/stage1/docs/DESIGN.md`
- `src/core/stages/stage1/orchestrator.go`
- `src/core/stages/stage1/orchestrator_test.go`

## 验证结果

- `GOCACHE=/tmp/storyc/go-cache go test ./...` 通过。
- `storyc stage1 story/` 目录输入样例通过。
