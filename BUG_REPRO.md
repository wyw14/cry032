# Bug 是什么

并发录入配送需求时，幂等结果会早于业务记录对外可见，使竞争请求读取到不存在的需求。

# 如何触发

在 `env` 目录运行：

`go test -race ./tests -run '^TestConcurrentDemandIdempotencyDoesNotExposeMissingRecord009$' -count=1 -timeout=30s`

# 错误信息

测试稳定报告 `concurrent idempotent request observed partial state: not found`。
