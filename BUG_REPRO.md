# Bug 是什么

人工拆趟在仓储提交失败时，会通过嵌套切片别名污染已经保存的原方案。

# 如何触发

在 `env` 目录运行：

`go test ./tests -run '^TestFailedSplitDoesNotMutateStoredPlan007$' -count=1`

# 错误信息

测试报告 `failed adjustment polluted stored plan`，原趟次的需求列表出现重复项。
