<p align="center">
  <img src="public/icon.png" width="112" height="112" alt="MYTide 图标" />
</p>

<h1 align="center">MYTide</h1>

<p align="center">让音乐成为自己的潮汐。</p>
<p align="center">原生界面 · 插件式音乐源 · 沉浸播放</p>

MYTide 是一款基于 [MyGo](https://github.com/egoist/mygo) 与
[mygo-music](https://github.com/egoist/mygo-music) 构建的开源音乐客户端。
它保留 mygo-music 的插件生态与播放能力，以新的原生界面呈现音乐、歌词和播放队列。

MYTide **v0.5.0** 已迁移到 MyGo 1.0 beta，并锁定包含 Windows 滚轮修复的上游提交 `df2f2314`；更新内容见 [v0.5.0 发行说明](docs/releases/v0.5.0.md)，构建方法和平台验收边界见 [1.0 迁移记录](docs/mygo-1.0-migration.md)。

**当前提供 Windows 与 Android 开发预览版。** 可从 Releases 下载 Windows x64 安装包与 Android ARM64 实机 APK；Android 正在进行真机兼容性打磨。

[使用与构建](#开始使用) · [界面预览](#界面预览) · [插件开发](docs/plugins.md) · [参与开发](CONTRIBUTING.md) · [反馈问题](https://github.com/WEP-56/MYTide/issues) · [发布页面](https://github.com/WEP-56/MYTide/releases)

## 主要功能

- **原生音乐界面**：使用 Go 与 MyGo UI 绘制，支持浅色、深色和跟随系统主题，以及中英文界面。
- **插件式音乐源**：延续 mygo-music 插件协议，支持社区发现、从 GitHub、ZIP 或本地文件夹安装插件，以及插件设置和更新。
- **本地音乐**：扫描音乐文件夹，读取曲目信息、封面与歌词，支持搜索、收藏和歌单。
- **沉浸播放**：封面、滚动歌词与律动视图，顶部图标栏随操作显隐。律动可在「外观」或播放页切换流光、云阶、倾诉、回环、浮名、商籁、凝彩七种歌词演出（安卓提供流光、云阶、倾诉、凝彩），独立搭配播放页背景。评论等能力按音乐源支持情况显示。
- **自适应播放栏**：根据可用空间在完整、窄版和紧凑布局之间平滑切换。
- **统一播放队列**：浮动菜单提供「待播」与「推荐」分栏；推荐沿用原选歌视图中的曲目集合。
- **日常播放能力**：随机与循环、进度跳转、音量、缓存、会话恢复和 Windows 托盘控制。

MYTide 本身不提供音乐内容。在线内容、账号登录及可用功能由所安装的插件和对应服务决定，部分服务需要自己的账号。

## 界面预览

以下图片展示 MYTide 的界面设计，实际版本可能有所不同。

### Windows

| 浅色界面 | 深色界面 |
| --- | --- |
| ![Windows 浅色界面设计](public/windows-main-light.png) | ![Windows 深色界面设计](public/windows-main-night.png) |

![Windows 沉浸播放设计](public/windows.png)

### Android

Android 原生客户端，抽屉式导航，默认深色。

<p align="center">
  <img src="public/Android-home-night.png" width="24%" alt="Android 发现页" />
  <img src="public/Android-drawer-night.png" width="24%" alt="Android 侧边抽屉" />
  <img src="public/Android-lyrics-night.png" width="24%" alt="Android 歌词页" />
  <img src="public/Android-stage-night.png" width="24%" alt="Android 律动页" />
</p>

实际界面以发布包为准。

## 开始使用

### macOS

macOS 12+ 可从 Releases 下载通用 DMG，包含 Intel 与 Apple 芯片版本；也可按下方步骤自行构建。当前下载包为 ad-hoc 签名、未经 Apple 公证，首次打开可能被 Gatekeeper 拦截。菜单栏图标、Dock 图标设置、刘海播放器与 Windows 共用同一套界面代码。

### Windows

当前主要在 Windows x64 上开发和验证。发布包会在 [Releases](https://github.com/WEP-56/MYTide/releases) 提供；如尚无可用发布包，请按下方步骤从源码构建。

1. 启动 `MYTide.exe`，添加本地音乐文件夹，或选择「探索音乐插件」。
2. 安装并配置音乐源，需要登录的服务请按插件提示完成登录。
3. 左侧导航随音乐源提供的功能变化。账号卡左侧菜单可进入「插件」与「设置」。
4. 点击底部封面进入沉浸播放，点击队列图标打开浮动播放队列。

关闭主窗口后，程序继续驻留托盘；需要完全退出时，使用托盘菜单中的退出项。

Windows 可在「设置 → 通用 → 开机自启」开启登录后自动启动，默认不注册。自启时主窗口隐藏并驻留托盘，不自动恢复播放；点击托盘图标打开主窗口。开关读取系统实际状态，也尊重任务管理器中的禁用操作。便携版请先将程序放到固定位置，再开启此项；移动程序后需要重新开启以更新路径。

设置中的「缓存」可单独管理封面磁盘缓存，默认上限 512 MiB，支持调整容量、关闭或清理，重启后可复用已缓存的封面。遇到插件或播放问题时，可在「开发者」中开启诊断日志，复现后查看、刷新或复制。日志默认关闭、仅保存在内存中，关闭开关会清空记录；分享前请检查是否包含个人信息。

Windows、macOS 和 Android 均可在「设置 → 通用」开启「低开销模式」，关闭律动、装饰背景、音频可视化与相关分析，保留普通歌词和基本播放控制；关闭后恢复原有外观选择。Android 同时停止迷你播放器封面旋转与自动切换动画，仍可滑动切歌和拖动进度。

桌面端标题栏和播放页提供全屏按钮，也可按 `Alt + Enter` 切换。「保持屏幕常亮」默认关闭，开启后在主窗口可见且未最小化时阻止自动息屏，暂停时也生效。

「桌面歌词」默认关闭，可在设置或托盘菜单开启。歌词条支持锁定时点击穿透、解锁拖动和缩放、贴附底部任务栏、单双行、字体与颜色设置；低开销模式下保留普通歌词，停止逐字动画和背景绘制。

Windows 的「设置 → 音乐岛」可开启顶部迷你播放器，默认关闭。开启后默认吸附屏幕顶边，收起时显示封面、当前歌词（无歌词或间奏时回退歌名）及频谱，悬停 100 毫秒展开播放控制，离开 300 毫秒后收起。可设置吸附／悬浮形态、背景、收起内容、频谱、展开宽度、显示器、点击展开、空闲显示与全屏隐藏；悬浮模式还可调顶部间距。岛外区域不拦截鼠标；开启「点击穿透音乐岛」后，岛内也穿透且不再悬停展开，须回到设置关闭后才能操作。低开销模式使用静态音符并减少动画。音乐岛只控制 MYTide 自身播放，不读取其他应用的媒体会话。

岛背景提供深色、浅色、跟随系统和封面取色四种实体配色。音乐岛不启用系统背景材质、不采样桌面，也不主动排除系统截图或录屏。旧配置中的毛玻璃、液态玻璃选项会自动回退为跟随系统。

「网络」提供系统、不使用、自定义三种代理模式，保存后需重启 MYTide。自定义支持无认证的 HTTP、HTTPS、SOCKS5 代理，覆盖应用请求、下载和 Windows WebView2 登录页面，本机播放服务保持直连；插件外部程序会继承代理环境，但是否使用取决于程序自身。Android 也提供这三种模式；macOS 与 Android 的网页登录遵循系统网络设置。

「云同步」支持插件、受支持登录态，以及可选的播放队列、进度和当前音乐源。另可开启默认关闭的「同步搜索历史」，合并最近 20 条记录，清空也会传播至已开启此项的设备。删除插件会同步到其他设备，旧快照不再自动装回；Android 会跳过已知不兼容插件。已有播放不会被云端状态替换，可在暂停后手动恢复。参与同步的设备需要一并更新到支持新版同步文档的构建，详见 [WebDAV 说明](docs/webdav-sync.md)。

Windows 设置中新增「全局快捷键」，默认关闭，可自定义后台播放／暂停、上一首、下一首及显示／隐藏窗口。建议按键为 `Ctrl + Alt + Space/Left/Right/M`，保存后生效；单项留空即禁用，冲突或保存失败时保留原配置。仅在程序运行时可用，不负责退出后的启动。

自动切歌会跳过明确不可用的歌曲，中间失败候选不会逐首刷新标题；最多连续尝试 10 个队列位置。遇到普通网络或来源错误会停留并显示原因，不继续扫过整张歌单，也不进行自动网络重试。

| 快捷键 | 操作 |
| --- | --- |
| `Ctrl + K` | 聚焦搜索 |
| `Space` | 播放 / 暂停（输入框外） |
| `Ctrl + ,` | 打开设置 |
| `Alt + Enter` | 切换全屏 |
| `Esc` | 优先收起弹层/队列，再退出全屏；普通窗口下退出沉浸播放 |

应用主界面使用原生 UI，不依赖 WebView 渲染。**部分插件的网页登录会打开独立的 WebView 登录窗口**，在 Windows 上需要 WebView2 Runtime；具体登录方式取决于插件。

### Android

从 [Releases](https://github.com/WEP-56/MYTide/releases) 下载 `android-arm64.apk`，用于 Android 9 或更新的 ARM64 手机；`android-amd64.apk` 用于 x64 模拟器。安装音乐源插件后可测试歌词／律动首页、搜索、播放队列和媒体通知。左侧账号条的菜单进入设置，在「关于」查看实际版本并反馈问题。

Android 本地文件夹扫描尚未适配，详见 [平台支持说明](docs/android-functionality.md)。发布 APK 使用固定密钥签名，后续可覆盖升级；此前的调试签名包可能需要卸载后安装。

### 从源码构建

准备 Git、PowerShell 和 **Go 1.27.3 或更新版本**（以 [go.mod](go.mod) 为准）。无需安装 Node.js、Bun 或 C 编译器。

```powershell
git clone https://github.com/WEP-56/MYTide.git
cd MYTide
go mod download
./scripts/build-windows.ps1
./build/windows-amd64/MYTide.exe
```

构建脚本调用项目锁定版本的 MyGo 工具，将 `public/icon.png`、版本信息和 Windows DPI 清单写入可执行文件。资源管理器、快捷方式与任务栏会使用应用图标；托盘和应用内标志复用同一 PNG。

开发时可直接运行：

```powershell
go run .
```

`go run` 适合快速调试；要验证可执行文件图标和打包信息，请使用构建脚本。

macOS 需要 macOS 12 或更新版本、Xcode 命令行工具（`xcode-select --install`）与 **Go 1.27.3 或更新版本**，同样不需要 Node.js、Bun 或 C 编译器：

```bash
git clone https://github.com/WEP-56/MYTide.git
cd MYTide
go mod download
./scripts/build-macos.sh            # 本机架构
./scripts/build-macos.sh universal  # Intel 与 Apple 芯片通用
```

产物是 `build/darwin-<arch>/MYTide.app` 和同名磁盘映像 `mytide-<版本>-<arch>.dmg`；MyGo 从 `public/icon.png` 生成 `.icns`，并把 `macos.minimumSystemVersion` 写入 `Info.plist`。许可证与第三方声明复制在 `MYTide.app` 旁，不放进应用包内，以免破坏签名。

未配置 `macos.signingIdentity` 时 MyGo 使用 ad-hoc 签名：它不提供开发者身份认证，下载到其他 Mac 后可能被 Gatekeeper 拦截。免于此类拦截的分发需要 Developer ID 签名与公证，字段见 [配置文档](https://mygo.run/docs/configuration) 的 `macos` 段。

Android 还需要 JDK 17+、Android SDK 36 和 NDK 28.2。`android.mod` 与桌面锁定同一 MyGo 版本，并启用本地原生 helper 模块：

```powershell
./scripts/build-android.ps1 -Architecture arm64
```

Tag 构建与签名配置见 [发布流程](docs/releasing.md)。

## 开发与插件

```powershell
go test ./internal/... -timeout 120s
go vet ./...
```

主要代码位于 `internal/`：

| 目录 | 内容 |
| --- | --- |
| `internal/app` | 原生界面、窗口、设置和应用状态 |
| `internal/player` | 音频播放、解码、队列与缓存接口 |
| `internal/plugin` | 插件运行时、协议、安装与权限 |
| `internal/local` | 本地曲库扫描与元数据 |
| `internal/music` | 音乐源接口与公共数据模型 |
| `internal/lyrics`、`internal/speech` | 歌词处理与可选字幕能力 |
| `internal/i18n` | 界面翻译 |
| `examples/demo-plugin` | 插件示例 |
| `public` | 统一应用图标和界面设计预览 |

插件开发从 [开发指南](docs/plugins.md) 开始，包含 manifest、JS 接口、安装发布与真实基准插件。原生 helper 可随插件 ZIP 发布，Android 接入见 [协议参考](docs/plugin-android-protocol.md) 与 [C/C++/Go 构建指南](docs/android-helper-integration.md)。

当前插件最低版本检查使用继承的 mygo-music **0.1.26** 协议基线，与 MYTide 自身版本独立。v0.4.1 发布包包含 Android helper 扩展，插件应使用 `host.capabilities` 探测能力；已验证范围见开发指南。

欢迎通过 Issue 反馈问题、讨论设计，或提交 Pull Request。开发约定与验证方式见 [CONTRIBUTING.md](CONTRIBUTING.md)，变更记录见 [CHANGELOG.md](CHANGELOG.md)。

## 开发方向

- 持续完善 Windows 的布局、交互、播放稳定性和插件兼容性。
- 补充多 DPI、睡眠唤醒、音频设备切换与长时间播放验证。
- 持续打磨 Android 原生界面、后台播放与系统媒体控制的真机表现。

待评估和实施的事项见 [开发方向](docs/roadmap.md)。

当前仍是开发预览，尚不承诺正式版稳定性。MYTide 的应用自动更新暂未接入；插件更新功能独立保留。

## 致谢

- **[MyGo](https://github.com/egoist/mygo)** — 为项目提供 Go 原生 UI、窗口与桌面平台能力。
- **[mygo-music](https://github.com/egoist/mygo-music)** — 本项目的音乐客户端基础，提供播放逻辑、插件协议和丰富的插件生态。
- 感谢 **[egoist](https://github.com/egoist)**、上游贡献者，以及每一位插件作者、测试者和反馈者。

MYTide 是独立衍生项目，并非上述项目的官方发行版。

## 许可证

本项目采用 **GNU AGPL v3**，完整文本见 [LICENSE](LICENSE)。上游来源、第三方声明及 MyGo 的 MIT 许可证见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
