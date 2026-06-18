运行目录边界方向。
约束 flowc 公共运行目录、workflow 专属运行目录与历史 storyc workflow 目录的命名关系。
适用于 `core/loop`、`core/cmd`、`core/workflow/*` 和相关设计文档。

- 公共 loop 默认运行目录必须是 `.flowc`。
- 自定义 Loop 产物和运行记录必须写入 `.flowc/`。
- storyc workflow 为兼容既有阶段产物，必须显式使用 `.storyc/`，不得依赖公共默认运行目录。
- waterfall workflow 必须继续显式使用 `.waterfall/`。
- 新增 workflow 时必须显式确认运行目录，不得沿用历史项目名作为默认值。
