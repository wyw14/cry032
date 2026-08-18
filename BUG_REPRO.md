# Bug 是什么

车辆配置与道路限行并发更新时执行完整目录覆盖，两个成功请求中总有一个修改丢失。

# 如何触发

在 `env` 目录运行：

`go test -race ./tests -run '^TestConcurrentCatalogChangesAreBothRetained012$' -count=1 -timeout=30s`

# 错误信息

测试稳定报告 `lost concurrent catalog update`，并指出车辆或道路规则其中一项未保留。
