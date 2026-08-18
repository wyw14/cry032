# Bug 是什么

回单上传只在开始前检查 context，客户端取消后仍会读完输入并发布正式文件。

# 如何触发

在 `env` 目录运行：

`go test ./internal/service/files -run '^TestCancelledSaveLeavesNoPublishedOrTemporaryFile011$' -count=1`

# 错误信息

测试返回 `expected context cancellation, got <nil>`，取消请求仍可能留下正式文件或 `.upload` 临时文件。
