# Bug 是什么

仓储返回的 context 取消或超时错误在 HTTP 错误契约中被压平成 500 INTERNAL。

# 如何触发

在 `env` 目录运行：

`go test ./tests -run '^TestExpiredRequestIsReportedAsTimeout014$' -count=1`

# 错误信息

响应状态为 500，响应体错误码为 `INTERNAL`，而不是稳定的请求超时错误。
