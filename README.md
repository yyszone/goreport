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

## 历史趋势、稳定性与 Android 设备健康度

报告会在输出目录保存精简的 `history.json`，默认保留最近 10 次运行。再次使用相同 `-out` 目录生成报告，即可显示历史趋势、上次/本次对比和 Flaky Test。相同结果重复生成会按指纹去重。

如果 CI 每次都会清空报告输出目录，建议将历史目录放在持久化位置：

```bash
./bin/goreport -in ./allure-results -out ./allure-report -history ./goreport-history
```

历史目录只保存每次运行的统计和用例名称/状态等轻量元数据；`index.html` 仅嵌入最多 10 次运行的统计摘要以及计算后的 Flaky 列表，不嵌入历史用例明细。Flaky 检测最近最多 10 次运行，至少出现 3 次，且同时有通过与失败/异常状态时才标记为“疑似偶发失败”。

### Android 设备数据

可在 `allure-results` 目录放置 `goreport-devices.json`，设备信息会显示在报告的“设备健康”页。示例：

```json
{
  "devices": [
    {
      "id": "phone-01",
      "name": "测试主手机",
      "ip": "192.168.31.120",
      "model": "Redmi 8",
      "androidVersion": "11",
      "batteryPercent": 76,
      "temperatureC": 33.5,
      "adbConnected": true,
      "offlineCount": 1,
      "updatedAt": "2026-12-23 12:00:00"
    }
  ]
}
```

字段说明：`batteryPercent` 为百分比整数，`temperatureC` 为摄氏度，`adbConnected` 为布尔值，`offlineCount` 为采集方统计的离线次数。Goreport 只展示采集数据，不会自行连接 ADB 或探测手机。

也可以给 Allure 用例添加以下标签，Goreport 会自动按设备汇总用例数、通过数和失败/异常数：

- `device` / `deviceName`
- `deviceIp`
- `deviceModel`
- `androidVersion`

### 自动测试总结

首页会根据本次通过率、失败/异常数量、历史通过率变化、Flaky 用例和 ADB 未连接设备生成规则化总结。该功能完全本地运行，不调用 AI 服务，也不会产生网络请求。


## 手机与平板自适应

报告页面已补齐移动端布局：手机端使用抽屉式导航、单列内容、紧凑统计卡片和可换行的长字段；历史对比、Flaky Test、设备健康卡片会在窄屏下自动重排。针对超长路径、设备标识、错误日志和附件内容增加了溢出保护，并适配窄屏触控区域与系统减少动态效果设置。桌面端布局和报告数据结构保持不变。

## Gouia 组件发布（B2 / R2）

Goreport 可以通过 Gouia 的组件上传工具，将各平台二进制程序发布到统一对象存储。

### 1. 版本号

版本号精确到秒：

```text
20261227-130521
```

每次执行构建或上传时自动生成，避免同一天多次发布出现版本号重复。

### 2. 上传配置

默认使用 Gouia 项目的对象存储配置：

```text
~/gouia/.env.storage
```

配置查找优先级：

1. 手动指定 `ENV_FILE`
2. `$(GOUIA_DIR)/.env.storage`
3. 当前 Goreport 项目目录下的 `.env.storage`

Makefile 顶部统一设置：

```makefile
GOUIA_DIR ?= $(HOME)/gouia
COMPONENT_UPLOADER ?= $(GOUIA_DIR)/bin/component-upload
```

迁移 Gouia 项目目录时，只需要调整 `GOUIA_DIR`。

### 3. 编译上传工具

首次使用：

```bash
cd ~/gouia
make
```

确认上传器存在：

```bash
ls -lh ~/gouia/bin/component-upload
```

### 4. 上传指定平台

AMD64：

```bash
cd ~/goreport
make upload PLATFORM=linux-amd64
```

ARM64：

```bash
make upload PLATFORM=linux-arm64
```

ARM32：

```bash
make upload PLATFORM=linux-arm32
```

Windows AMD64：

```bash
make upload PLATFORM=windows-amd64
```

### 5. ARM32 平台标识特别说明

Goreport 的 ARM32 构建文件可以继续命名为：

```text
dist/goreport-linux-arm32
```

但 Gouia 运行时的 `runtime.GOARCH` 是 `arm`，因此组件 Manifest 的平台字段必须是：

```text
linux-arm
```

上传时应将构建平台和发布平台分开处理：

```makefile
ifeq ($(PLATFORM),linux-arm32)
UPLOAD_PLATFORM := linux-arm
else
UPLOAD_PLATFORM := $(PLATFORM)
endif
```

上传参数使用：

```makefile
--platform "$(UPLOAD_PLATFORM)"
```

不要将 `linux-arm32` 直接写入 ARM32 组件 Manifest，否则 Gouia 按 `linux-arm` 查询时无法匹配。

### 6. 自定义对象存储配置

如果不使用默认配置：

```bash
make upload PLATFORM=linux-amd64 ENV_FILE=/path/to/.env.storage
```

如果 Gouia 目录发生变化：

```bash
make upload PLATFORM=linux-amd64 GOUIA_DIR=/opt/gouia
```

### 7. 远端目录结构

```text
备份/components/goreport/
├── linux-amd64/
│   ├── goreport-linux-amd64
│   └── manifest.json
├── linux-arm/
│   ├── goreport-linux-arm32
│   └── manifest.json
├── linux-arm64/
│   ├── goreport-linux-arm64
│   └── manifest.json
└── windows-amd64/
    ├── goreport-windows-amd64.exe
    └── manifest.json
```

组件 Manifest 记录版本号、平台、文件大小和 SHA256。

Gouia 更新时根据当前运行平台查找对应组件，下载并校验文件，然后替换本地程序。

### 8. Gouia 更新命令

更新所有组件：

```bash
./gouia -action update
```

只更新 Goreport：

```bash
./gouia -action update -component goreport
```

只更新 OCR：

```bash
./gouia -action update -component gouiaocr
```

Goreport 更新后，替换的是 Gouia 项目 `bin/` 下的对应程序文件。具体安装路径由 Gouia 的 `ComponentUpdateTask` 配置决定。
