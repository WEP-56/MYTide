# 参与 MYTide 开发

欢迎提交问题、设计建议、翻译改进和代码。

## 本地开发

1. 安装 Git、PowerShell 与 go.mod 指定版本或更新的 Go。
2. 克隆仓库并执行 `go mod download`。
3. 使用 `go run .` 调试，或执行 `./scripts/build-windows.ps1` 生成带图标和版本资源的 Windows 程序。

构建输出为 `build/windows-amd64/MYTide.exe`。可传入 `-Architecture arm64` 进行交叉构建；Windows ARM64 尚未做真机验证。

在 macOS 上执行 `./scripts/build-macos.sh`（可传 `amd64`、`arm64` 或 `universal`），输出 `build/darwin-<架构>/MYTide.app` 与同名磁盘映像；未配置 `macos.signingIdentity` 时是 ad-hoc 签名，下载到其他 Mac 时可能被 Gatekeeper 拦截，当前发布包未经公证。

应用界面使用 Go / MyGo UI；React 设计工程不是构建依赖。音乐源功能通过插件扩展；修改协议前，请考虑现有 mygo-music 插件的兼容性。应用主界面保持原生绘制，插件的独立网页登录窗口是单独的认证流程。

## 插件开发

从 [插件开发指南](docs/plugins.md) 开始。Android 扩展保持原版导出、数据模型和进程通信方式，支持声明与安装包约定见 [协议参考](docs/plugin-android-protocol.md)，原生组件构建见 [helper 指南](docs/android-helper-integration.md)。Go helper 的构建适配目前固定使用 Go 1.27.3，不能直接套用应用开发的“更新版本”要求。

插件协议改动请同步更新上述文档及 [helper 示例](examples/android-process-probe/)，并记录宿主提交、插件版本、ABI、系统和实际测试范围。使用本地夹具、模拟器、真实服务与 ARM64 实机的验证应分别说明。待办集中在 [开发方向](docs/roadmap.md)，使用说明与协议文档不记录会话交接过程。

## 提交改动

- 尽量围绕一个问题提交改动，说明触发条件、修改后的行为和验证结果。
- UI 改动请检查浅色 / 深色主题和窄窗口；涉及动画时也请检查减少动态效果选项。
- 播放、队列、插件协议等行为变化应覆盖对应回归用例。纯视觉调整可提供实际界面截图。
- 使用 `gofmt` 格式化修改过的 Go 文件，然后运行：

```powershell
go test ./internal/... -timeout 120s
go vet ./...
./scripts/build-windows.ps1
```

原生 UI 的截图测试使用 MyGo Tester，无需启动浏览器。需要生成预览时：

```powershell
$env:MM_FRAMES = Join-Path $PWD 'artifacts'
go test ./internal/app -run 'Test(TideFrames|ImmersiveControlsFrames)$' -count=1
Remove-Item Env:MM_FRAMES
```

## 图标与文档

`public/icon.png` 是 1024×1024 应用图标的唯一源文件，Go 嵌入资源和 MyGo 打包配置直接引用它。修改图标后重新构建即可，不需要另存一份托盘图标。Android 适配时也从此文件生成平台资源。

README 中的 `public/windows*.png`、`public/Android*.png` 是界面设计预览；更新图片时请区分设计稿与实际运行截图。

## 报告问题

请附上系统版本、MYTide 版本或提交号、复现步骤、预期与实际行为。涉及插件时注明插件名称和版本。日志与截图请先去除 Cookie、令牌、账号信息和个人文件路径。

请勿提交构建产物、个人曲库、账号缓存、密钥或本地调试日志。保留已有版权声明；提交代码前请阅读仓库的 [LICENSE](LICENSE) 和 [第三方声明](THIRD_PARTY_NOTICES.md)。
