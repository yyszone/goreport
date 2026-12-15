# goreport

纯 Go 的 Allure 2 结果报告生成器。无需 Java/JDK、Allure CLI、Node.js 或服务端；输出静态 HTML，可离线打开。

## 编译

```bash
make test
make build       # 当前系统：bin/goreport（Windows 下为 goreport.exe）
make build-all   # Linux / Windows / macOS；Linux 额外支持 ARM 32 位
```

每次 `make` 构建都会把版本写成当天日期（`YYYY.MM.DD`），同时嵌入 Git 短 commit（当前目录是 Git 仓库且存在提交时）。首页底部显示版本；将鼠标悬浮在构建说明上可查看 commit。

### Linux ARM 设备

`make build-all` 还会生成以下 32 位 ARM 版本：

- `dist/goreport-linux-arm32`：ARMv7，`GOARM=7`，适用于常见 32 位 ARM Linux 系统。
- `dist/goreport-linux-armv6`：ARMv6，`GOARM=6`，用于较老的 ARMv6 设备。

在 ARM 设备上按实际 CPU 架构选择对应文件。例如 ARMv7：

```bash
sudo install -m 755 goreport-linux-arm32 /usr/local/bin/goreport
goreport -version
```

注意：`goreport-linux-arm32` 是 Linux ARM 32 位程序，不能用于 ARM64 系统；ARM64 请使用 `goreport-linux-arm64`。

## 使用

```bash
./bin/goreport -in ./allure-results -out ./allure-report
./bin/goreport -version
```

打开 `allure-report/index.html` 即可。输入是 Allure 2 的 `*-result.json` 和同目录附件文件。

## 支持的附件

- PNG/JPG/GIF/WebP 等图片：报告用例详情中直接预览，点击图片可打开原文件。
- `text/html`：折叠展开 HTML 预览，也可新窗口打开，适合 `Device.SaveXML()` 生成的布局调试页和 Go XPath 模板。
- `text/plain`、`text/*`、JSON、XML：详情页内折叠查看；Console Log 在当前用例详情中直接展开并可复制，不需要跳转。
- 用例附件及步骤/嵌套步骤附件均支持。文本/HTML 附件小于等于 64 KB 时内嵌预览内容，较大的文件仍保留原附件链接。完整用例数据只内嵌在 `index.html` 中；`report.json` 仅保留 Gouia 导航页所需的统计和时间摘要，不再重复保存用例、步骤和附件数据。CSS 会在输出时去除注释并压缩空白，减少报告目录体积。

## 安装到 PATH

### Linux

```bash
sudo install -m 755 dist/goreport-linux-amd64 /usr/local/bin/goreport
command -v goreport
goreport -version
```

如果不想使用 sudo：

```bash
mkdir -p "$HOME/.local/bin"
install -m 755 bin/goreport "$HOME/.local/bin/goreport"
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

### Windows PowerShell

`make build-all` 会同时生成通用名 `dist/goreport.exe`，将该文件放到固定目录（将路径替换成实际目录）：

```powershell
$dir = 'C:\tools\goreport'
New-Item -ItemType Directory -Force $dir | Out-Null
Copy-Item .\dist\goreport.exe $dir\goreport.exe
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($userPath -split ';') -notcontains $dir) {
  [Environment]::SetEnvironmentVariable('Path', (($userPath.TrimEnd(';') + ';' + $dir).Trim(';')), 'User')
}
```

关闭并重新打开 PowerShell，再验证：

```powershell
where.exe goreport
goreport.exe -version
```

也可以不配置 PATH，在 Gouia 的环境变量 `GOUIA_ALLURE_PATH` 中填写 `C:\tools\goreport\goreport.exe`。

## Gouia 调用

Gouia 的 `runner/allure.go` 会通过 `GOUIA_ALLURE_PATH` 指定程序；未设置时自动查找当前 Gouia 可执行文件旁边的 `goreport` / `goreport.exe`，再查找系统 PATH。调用参数统一为：

```text
goreport -in <allure-results> -out <allure-report>
```

Linux 可用 `export GOUIA_ALLURE_PATH=/path/to/goreport`；Windows PowerShell 可用：

```powershell
[Environment]::SetEnvironmentVariable('GOUIA_ALLURE_PATH', 'C:\tools\goreport\goreport.exe', 'User')
```

不设置该变量时，优先把 `goreport` 与 Gouia 主程序放在同一目录，最方便部署。

## 关闭报告

`GOUIA_ALLURE_ENABLED=0`（也支持 `false`、`no`、`off`）可关闭报告生成。原始 Allure JSON 仍由 Gouia 负责产生。
