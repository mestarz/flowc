方向：ask_user 人工澄清交互文案。
范围：Loop Decision、Evaluation 与 CLI 展示中的 QUESTION / RECOMMENDED_ANSWER。
目的：让开发者看到完整但精炼的问题视图，并避免内部流程术语造成误解。

# ask_user 问题视图

- QUESTION 必须控制在 500 字以内。
- QUESTION 必须包含当前场景、卡住原因和需要开发者确认的唯一决策点。
- QUESTION 不得使用“沿用 Stage X”“进入 Stage X”这类只有内部流程才懂的表述。
- RECOMMENDED_ANSWER 必须给出可直接采用的建议，并说明主要优点和代价。
- RECOMMENDED_ANSWER 不得依赖内部阶段编号或流水线术语。
