# Gouia Go Report Engine

纯 Go 生成 Allure 2 风格静态报告，无 Java、无服务端、无 CDN。

## 生成报告

```bash
go run ./cmd/gouia-report -in ./allure-results -out ./allure-report
```

打开 `allure-report/index.html` 即可。也可：

```bash
make build
./bin/gouia-report -in ./allure-results -out ./allure-report
```

## 编译多平台

```bash
make build-all
```

支持 Linux / Windows / macOS amd64、arm64。

## 输入

读取 Allure 2 的 `*-result.json`，并尽可能读取 `environment.json`、`executor.json`、`categories.json`。附件复制到 `data/attachments/`。

## 集成到现有 Gouia

将 `reportengine/` 目录复制到 Gouia 仓库，保留 Gouia 自己的 go.mod。把原先执行 `allure generate` 的位置替换为：

```go
if err := reportengine.Generate(allureResultsDir, allureReportDir); err != nil {
    log.Printf("生成 Gouia 报告失败: %v", err)
}
```

然后在原来的 `go.mod` 模块路径下调整 import，例如 `gouia/reportengine`。本包只负责报告生成，不改变自动化执行和 Allure result JSON 的产生逻辑。

## 无缝接入现有 Gouia 项目（替代 Allure CLI）

本次已按你上传的 `runner/allure.go` 做了集成版：

1. 将本项目的 `reportengine/` 目录复制到 Gouia 仓库根目录（与 `automator/`、`config/` 同级）。
2. 用 `integration/runner/allure.go.txt` 替换 Gouia 的 `runner/allure.go`（复制时去掉 `.txt` 后缀）。
3. 保留 Gouia 原有 `go.mod`，不需要把本项目的 `go.mod` 复制过去。
4. 在 Gouia 根目录执行 `gofmt -w runner/allure.go reportengine` 和 `go test ./...`。

集成版保留了 `runAllureGenerate(resultDir, reportDir)` 这个旧入口名称，但内部改为调用 `reportengine.Generate`。因此 `GenerateAllureResult`、`FinalizeAllureReport`、`GenerateFinalSummary` 的业务调用方式不变；不再执行 `exec.LookPath("allure")`、`allure generate`，也不需要 JDK 或 Allure CLI。`GOUIA_ALLURE_ENABLED=0/false/no/off` 的关闭开关仍兼容。

报告生成成功后，原 `FinalizeAllureReport` / `GenerateFinalSummary` 的清理逻辑仍会删除原始结果目录；如果 Go 报告生成失败，则原始 JSON 和附件会保留，便于排查。

报告引擎同时读取 Allure 常见的 `environment.properties`，并复制用例、步骤及嵌套步骤附件；步骤的 `statusDetails.message` 会展示为步骤错误信息。

> 说明：当前你只上传了 `runner/allure.go`，没有上传 Gouia 完整仓库。因此我能对照该文件完成接入补丁和独立引擎自测，但不能替你验证 Gouia 全项目的依赖、编译和运行。完整项目 ZIP 上传后，才能做最后的全项目编译和真实结果验证。
