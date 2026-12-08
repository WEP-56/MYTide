# Android 平台支持

MYTide Android 最低要求 Android 9 / API 28。v0.4.1 发布包包含原生 helper 扩展；插件应使用 `host.capabilities` 探测宿主能力。

## 构建与安装

桌面使用 `go.mod`；Android 使用 `android.mod`，两者锁定同一已发布 MyGo 模块版本。Android 额外通过本地 replace 启用原生 helper 模块，无需检出 MyGo 源码。准备 Go、JDK、Android SDK/NDK 后，按 [README](../README.md#从源码构建) 构建。

```powershell
./scripts/build-android.ps1 -Architecture arm64
./scripts/build-android.ps1 -Architecture amd64 -Install -Device 127.0.0.1:5555
```

arm64 用于 ARM64 手机，amd64 用于 x64 模拟器。脚本默认调试签名；Release 使用固定发布密钥，签名不同不能直接覆盖安装。发布流程见 [releasing.md](releasing.md)。

## 能力

| 项目 | 支持与边界 |
| --- | --- |
| 插件 JS/TS | 复用原版数据源协议；界面按插件导出和 navigation 显示 |
| 插件原生 helper | Android 库随 ZIP 发布，通用 runner 独立执行；详见 [插件开发指南](plugins.md) |
| 低开销模式 | 在设置的通用分组开启；暂停律动、背景、可视化分析、封面旋转和装饰动画，保留歌词、切歌、进度和队列，关闭后恢复外观选择 |
| 网页登录 | 隔离 Activity、进程及 WebView 存储；按原版 URL/Cookie 合同返回，不提供脚本化浏览器扩展 |
| 媒体控制 | 前台媒体服务、MediaSession、通知、播放进度、音频焦点和 WakeLock；临时焦点丢失暂停，耳机拔出暂停 |
| 播放会话 | 队列、顺序、位置、随机/循环和来源可保存；恢复为暂停，退后台时保存 |
| 代理与缓存 | 系统/不使用/自定义代理及封面缓存设置；代理保存后重启生效。系统模式读取 Android ProxySelector，VPN 由系统路由处理，网页登录遵循 Android 网络设置 |
| 文件导出 | 使用系统 SaveCopy 选择导出位置，取消不报成功 |
| 本地目录 | SAF 目录扫描尚未完成；插件 helper 只能读应用实际有权访问的路径 |
| 云同步 | 插件清单、受支持登录态及可选播放/搜索状态，见 [WebDAV 说明](webdav-sync.md) |

## 验证范围

纯 JS 插件已有实际使用验证。原生 helper 通用测试及真实 `mygo-local-lyrics-wep56` 基准已在 Android API 35/x86_64 通过；ARM64 helper 和宿主构建通过，基准记录尚无 ARM64 实机运行结果。详细范围见 [插件开发指南](plugins.md#验收与参考插件)。

持续需要按设备验收的项目包括厂商电池策略、蓝牙按键、焦点抢占与恢复、大文件导出，以及登录取消/重复打开/超时/旋转和断网。以上属于设备和业务验收，不应由模拟器或协议测试结果替代。
