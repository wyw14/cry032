# Bug 是什么

方案生成请求被取消后，目录读取、规则求解和方案保存仍继续执行，最终留下可见草稿。

# 如何触发

在 `env` 目录运行：

`go test ./tests -run '^TestCancelledPlanGenerationDoesNotPersist006$' -count=1`

# 错误信息

测试返回 `expected cancellation, got <nil>`，并能读取到取消后仍保存的方案。
