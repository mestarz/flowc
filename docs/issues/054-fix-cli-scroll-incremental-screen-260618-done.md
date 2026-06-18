# CLI 状态界面支持滚动与增量绘制

| 字段 | 内容 |
| --- | --- |
| 编号 | 054 |
| 类型 | fix |
| 状态 | done |
| 时间 | 2026-06-18 |

## 背景

CLI 状态界面需要保留完整展示内容，并支持终端上下滚动查看。此前使用 alternate screen 或整屏重绘会影响 scrollback，也容易让历史输出出现重复帧感。

## 目标

- 保留 stage 标题、scope、生成/验证/Loop 分组、PROC 进行中与完成状态。
- 使用普通终端增量绘制，不进入 alternate screen，不清屏整屏覆盖。
- 执行期间只支持两次 `Ctrl+C` 强制退出。
- `ask_user` 等待输入时也能响应第二次 `Ctrl+C` 取消。

## 实现内容

- `screen` 改为普通终端增量输出，启动头部只输出一次。
- 每条 PROC 开始时输出 `[⟳]`，完成时输出 `[✓]`，避免整屏重复帧。
- 移除生产代码中的 alternate screen 和 clear screen 控制序列。
- 增加底部 notice 展示，用于第一次 `Ctrl+C` 提示。
- `Execute` 使用可取消 context 传递到 workflow、custom loop 和 `ask_user` 输入读取。
- 更新 CLI 状态界面设计文档和项目规则。
- 补充单元测试覆盖滚动界面、非清屏绘制、两次 `Ctrl+C` 和 `ask_user` 取消。

## 修改文件清单

- `rules/cli-status-screen.md`
- `src/core/cmd/app.go`
- `src/core/cmd/app_test.go`
- `src/core/cmd/docs/DESIGN.md`
- `src/core/cmd/screen.go`
- `src/core/cmd/screen_test.go`

## 验证结果

- `cd src && env GOCACHE=/tmp/storyc-go-build go test ./...` 通过
- `env GOCACHE=/tmp/storyc-go-build ./build.sh` 通过
