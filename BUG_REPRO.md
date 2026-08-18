# Bug 是什么

非法执行事件在状态校验前占用幂等键，随后携带同一键的合法重试被当作成功但没有写入事件。

# 如何触发

在 `env` 目录运行：

`go test ./tests -run '^TestRejectedExecutionDoesNotPoisonRetry008$' -count=1`

# 错误信息

测试报告 `idempotency reservation swallowed valid retry`，执行事件列表为空。
