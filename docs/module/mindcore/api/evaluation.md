# Evaluation API

MindCore Evaluation 用真实 Agent/Workflow runtime 执行评测集，并将每个用例的运行、断言指标、工具轨迹和 trace 关联到 `evaluation_run`。

## 运行评测集

`POST /v1/evaluation/set/run`

```json
{
  "eval_set_id": 1001,
  "max_cases": 100,
  "fail_fast": false
}
```

目标类型和 ID 默认取评测集绑定值，也可以在本次运行中用 `target_type` / `target_id` 覆盖。当前支持 `agent` 和 `workflow`；Skill 目标需要独立运行时适配。

响应同时返回两套口径：`succeeded_cases` / `failed_cases` 表示 runtime 是否成功，`metric_passed_cases` / `metric_failed_cases` 和 `pass_rate` 表示断言指标是否通过。每个 `runs[]` 对应一个 `evaluation_case`，包含 `case_id`、`metric_results_json`、`result_json`、`tool_trajectory_json`、`trace_id`、`span_id`、`duration_ms` 和错误信息。

当前内置指标：

- `expected_json`：JSON 可解析时做 canonical exact-match，否则按答案字符串比较。
- `rubrics_json`：支持 `{"contains":"文本"}` 或 `{"contains":["文本1", "文本2"]}`。

运行时复用生产 Agent/Workflow usecase 和真实 Integration，不使用模拟模型服务。评测集、用例和运行记录的查询/创建接口见同名 `/v1/evaluation/set/*`、`/v1/evaluation/case/*`、`/v1/evaluation/run/*` 路径。
