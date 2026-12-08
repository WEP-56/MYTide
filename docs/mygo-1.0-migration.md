# MyGo 1.0 迁移记录

验证日期：2026-12-08。迁移分支：`1.0`，基于 `main` 的 `7cdd125`。

## 依赖与范围

本次锁定 MyGo **v1.0.0-beta.6**，对应上游 tag 的 commit
`5762a626949accfbaa42a811c9313c00acd76139`。截至验证时上游尚无
`v1.0.0` 正式版 tag，因此这是 1.0 预发布版迁移，MYTide 的应用版本仍为 `0.4.1`。

- `go.mod`、`android.mod` 和 Android helper 模块统一使用发布模块及校验和。
- Android 不再依赖本地 `upstream/mygo` 检出；CI 检查三个模块的版本一致性。
- 将 UI、样式、事件、列表、动画和绘图接口迁到 retained UI；播放、队列、歌词、页面加载及设置更新通过 signal 通知对应界面。
- 保留 MYTide 的桌面和手机布局、律动样式、背景、桌面歌词、音乐岛、WebDAV、代理、插件和 Android 原生 helper。
- 播放时钟和歌词调度局部更新，暂停后停止相关动画定时器；FFT 复用预计算旋转因子和索引。

参考：[迁移指南](https://mygo.run/zh/docs/ui/migration)、
[1.0 公告](https://mygo.run/zh/blog/introducing-mygo-1-0-beta)。
移植来源及版权信息见 [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)。

## 回归修复

- 队列原地重排、删除、来源及电台变化会更新已挂载列表；普通进度变化不重建队列。
- 表单保留输入草稿和光标；WebDAV 编辑/验证状态、快捷键启用/重置/保存反馈即时更新。
- Toast 容器不拦截下方播放控件；封面滑动、播放器尺寸变化和手机手势保持原交互。
- 深色设置卡片使用主题颜色；手机无封面歌曲的背景保持白色文字可读。
- 桌面歌词颜色选择器先解析主题色，再提供实际 RGB 值；默认颜色随系统主题切换，避免显示成黑色。
- 手机空库欢迎页采用纵向布局，避免窄屏标题重叠及卡片内容溢出。
- 辅助窗口按状态更新；音乐岛隐藏后重置展开几何，macOS 小播放器保留低开销模式行为。
- 修复 Android 协议测试脚本在全新安装、尚无 `files/` 目录时的初始化步骤。

## 自动检查与构建

以下命令通过；移动 UI 测试在 Windows 上使用 `mytide_mobile` 构建标签。

```powershell
go test . ./internal/... -count=1 -timeout 180s
go vet . ./internal/...
go tool mygo vet ./internal/app
go test -tags mytide_mobile ./internal/app -run '^TestMobile|^TestQueue|^TestWebDAVRetained' -count=1 -timeout 120s
go tool mygo native check ./internal/androidhelpers
./scripts/build-windows.ps1
./scripts/build-android.ps1 -Architecture amd64
./scripts/build-android.ps1 -Architecture arm64
./scripts/test-android-protocol.ps1 -Architecture amd64 -Device 127.0.0.1:5555
```

另启用 `MM_FRAMES` 运行了桌面截图测试并检查关键页面，修正了旧截图 fixture 的页面、标签和语言刷新方式。
手机截图覆盖 320、360、393dp，包含中英文欢迎页。辅助窗口沿用 `MM_SHOTS` 原生截图入口，新增音乐岛及桌面歌词截图。

macOS `darwin/arm64`、`darwin/amd64` 的 `CGO_ENABLED=0 go build` 交叉编译通过；没有运行 macOS 应用或验证 DMG。

本地 `artifacts/` 含历史工具源码，因此本地 vet 明确限定产品包。干净 CI 检出仍可使用原有的 `go vet ./...`。

## 实际运行

Windows amd64 使用隔离的 `APPDATA` 和生成的 WAV/LRC 文件验证：启动、播放/暂停、歌词跟随、点击歌词定位、队列选曲、设置搜索、主题切换及低开销模式。音乐岛收起/展开、桌面歌词通过运行中窗口的 `CapturePage` 检查渲染。没有更改日常使用的数据目录。

Android 在 `127.0.0.1:5555` 的 API 35 / x86_64 模拟器上验证：安装升级、离线演示插件 ZIP 导入、源切换、播放及歌词、竖向切歌、队列标签、系统返回键、后台播放和系统媒体键暂停。升级后保留插件和暂停的播放会话，修复后的空库页面已在最终 APK 复测。

独立协议测试应用验证了 C/C++/Go helper、SDK 动态库及子进程、环境传递、错误退出码、未授权/撤销后拒绝和关闭进程。测试报告位于本地 `artifacts/android-process-result.json`。

构建产物：

- `build/windows-amd64/MYTide.exe`
- `build/android-amd64/MYTide-0.4.1-android-amd64.apk`
- `build/android-arm64/MYTide-0.4.1-android-arm64.apk`

本地 APK 使用调试签名，未发布 Release。日志及截图在忽略的 `artifacts/mygo-migration/` 下。

## 验证边界

帧预算回归确认播放及律动状态变化不重建根 view，空闲页面不持续请求绘制；FFT 数值回归通过。本次未做统一条件下的 0.9/1.0 CPU、内存基准，因此不声称具体性能提升百分比。

Android SAF 目录扫描是迁移前已记录的未完成功能，目录选择器本身可打开，本次没有实现目录扫描。播放测试使用仓库的离线演示插件。ARM64 APK 仅构建验证；实体手机、蓝牙、厂商电池策略和真实账号/远程 WebDAV 验收不在本次模拟器结果内。已有 WebDAV 自动测试使用本地测试服务器。
