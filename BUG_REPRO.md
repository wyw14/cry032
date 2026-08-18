# Bug 是什么

异常告警批量重算中途失败后，已经写入的前半批告警不会回滚，且整批审计缺失。

# 如何触发

在 `env` 目录运行：

`go test ./tests -run '^TestAlertRecalculationFailureLeavesNoPartialBatch010$' -count=1`

# 错误信息

测试报告 `failed recalculation leaked partial alert`，失败批次仍出现在异常队列。
