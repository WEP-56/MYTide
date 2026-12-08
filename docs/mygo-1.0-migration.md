# MyGo 1.0 迁移记录

验证日期：2026-12-08。迁移分支：`1.0`，基于 `main` 的 `7cdd125`。

## 依赖与范围

本次锁定 MyGo **v1.0.0-beta.6.0.20261208024955-df2f2314ea6b**，对应上游 commit
`df2f2314ea6b991fc85db6022cad1ecb99b770cb`。该提交比 beta.6 tag 多三个已合入修复，
包含 Windows 延迟帧下滚轮反向的修复。截至验证时上游尚无
`v1.0.0` 正式版 tag，因此这是 1.0 预发布版迁移。迁移阶段以 MYTide `0.4.1` 进行本地验收，
合并后将应用全局版本升级为 `0.5.0` 发布。

- `go.mod`、`android.mod` 和 Android helper 模块统一使用可下载的固定版本及校验和。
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

### Windows 人工验收后的滚动与布局修复

- 鼠标滚轮吞输入、反向甚至回到顶部来自 beta.6 的延迟帧时间处理，采用已合入的
  [上游 #3043](https://github.com/egoist/mygo/pull/3043)。用该 PR 的最小测试在原版 beta.6
  复现向下滚动却从 70.37 回退到 56.97，固定提交通过同一测试；三个模块统一升级，未修改模块缓存或添加本地框架替换。
- 卡片行和歌曲列表页头按实际可用宽度测量，避免方形封面、长标题及未满末排覆盖下一行。
  上游已有 [#3015](https://github.com/egoist/mygo/pull/3015) 处理相同的列表测量问题；这里采用 `RowStyle(Width(Fill))` 兼容处理。
- 桌面搜索框不再继承手机搜索页的底部间距，恢复标题栏垂直居中。
- 桌面评论区使用虚拟列表，保留可变行高、自动分页、重试、点赞和输入框。回归检查连续滚动、分页及点赞更新后的评论位置和未发送草稿。
- 同一 2,000 条评论 fixture 的初始 UI 节点从 24,226 降为 376；80 条也为 376。
  固定范围滚动基准从约 430µs/op 降到 43µs/op，分配从约 334B/op 增至 3.1KB/op（虚拟行进出视口）。
  这些是控件测试数据，不等同于整机 CPU/内存或相对 0.9 的性能改善比例。
- 本轮完整 Go 测试通过 618 个测试及子测试，Go vet、MyGo UI vet 和选定手机 UI 回归通过。
  Windows 正常用户配置（低开销模式开启）下实测评论区首次滚轮、快速正反向滚动、滚动条拖动及追加分页，
  并复查网易云首页、排行榜与设置页；静止后帧日志停止增长。默认模式由控件测试覆盖。
  本轮重新构建 Windows amd64 与 Android amd64；Android 安装包未覆盖用户此前已验收的模拟器版本。
  日志、旧版本复现及基准位于本地 `artifacts/mygo-migration/scroll-fix/`。

2026-12-08，用户完成 Windows 各页面和交互的细致点击验收，未发现其它问题，确认本轮修复可合并到 `main`。
Android 此前也已由用户手动验收通过。保留 `1.0` 分支用于追溯；验收后的改动随 `v0.5.0` 发布。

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

迁移阶段的本地验证产物（`0.4.1`，不作为 `v0.5.0` 发布包）：

- `build/windows-amd64/MYTide.exe`
- `build/android-amd64/MYTide-0.4.1-android-amd64.apk`
- `build/android-arm64/MYTide-0.4.1-android-arm64.apk`

本地 APK 使用调试签名，未发布 Release。日志及截图在忽略的 `artifacts/mygo-migration/` 下。

## 验证边界

帧预算回归确认播放及律动状态变化不重建根 view，空闲页面不持续请求绘制；FFT 数值回归通过。本次未做统一条件下的 0.9/1.0 CPU、内存基准，因此不声称具体性能提升百分比。

Android SAF 目录扫描是迁移前已记录的未完成功能，目录选择器本身可打开，本次没有实现目录扫描。播放测试使用仓库的离线演示插件。ARM64 APK 仅构建验证；实体手机、蓝牙、厂商电池策略和真实账号/远程 WebDAV 验收不在本次模拟器结果内。已有 WebDAV 自动测试使用本地测试服务器。
