# Bug 是什么

回调适配器直接保存和返回 Payload map，写入方或查询方都能在锁外篡改历史事件。

# 如何触发

在 `env` 目录运行：

`go test ./internal/service/callbacks -run '^TestPublishedEventPayloadCannotBeMutatedThroughAliases013$' -count=1`

# 错误信息

测试报告 `caller mutated stored callback`，已发布状态从 `confirmed` 变为 `cancelled`。
