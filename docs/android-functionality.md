# Android 功能适配记录

2026-12-06。记录 Android 功能、平台接口和设计稿适配进度；视觉与交互仍在按实际使用反馈打磨。

## 构建

- Windows 继续使用 go.mod 锁定版本。
- Android 使用 android.mod 和 upstream/mygo 本地源码（本次 CLI 报告 v0.11.1）；upstream 目录不纳入 Git，需要开发者自行准备。
- 模拟器构建：`./scripts/build-android.ps1 -Architecture amd64`。
- ARM64 构建：`./scripts/build-android.ps1 -Architecture arm64`。
- 加 `-Install` 会安装并启动到默认设备 `127.0.0.1:5555`。
- 本地脚本默认使用调试密钥；GitHub Release APK 使用固定发布密钥，仍为开发预览。

## 已处理

- 安卓设置补齐代理模式、自定义代理地址、封面缓存容量及清理入口；代理保存后重启生效，系统模式通过 Android ProxySelector 跟随系统代理/PAC，VPN 由系统路由处理。网页登录仍遵循 Android 网络设置。
- 插件下载遇到 EOF、连接重置或断流时最多尝试 3 次，每次从原始发布地址重新下载并清理残缺文件；连接错误仅显示失败域名及原因，避免长签名 URL 撑满页面。2026-12-06 模拟器对照发现：两个波点 Release 附件在 Go 和 Android 系统 HTTPS 中均出现握手 EOF，同仓库源码归档可正常下载；用户随后确认波点安装已恢复，按 GitHub 下载链路暂时波动记录，不归因于插件或兼容性修复。
- 修正插件兼容性误判：`permissions.process` 表示允许请求的能力，不代表所有功能都必须使用外部程序。Bilibili v0.5.0 的 AAC-LC/FLAC 可直接播放，仅 HE-AAC 分支需要 ffmpeg；现在允许安装和加载这类插件，仅在 Android 实际调用外部程序时拒绝并说明原因。显式 `platforms` 不支持 Android 的插件及只有其他平台安装包的发布仍会被拦截。
- 插件网页登录闪退：桌面的 NewEphemeralSession 在 Android 后端不受支持，NewWindow 触发 panic。Android 改用 internal/androidsignin 的 Kotlin 桥接；登录 Activity 非导出、独立进程、独立 WebView 数据目录，登录前后清理其 Cookie 和网页存储，不改其他 WebView 的 Cookie。插件要求的 Cookie 全部非空后才返回成功。系统返回、超时和加载失败不再创建不支持的桌面会话。用户已确认实际插件登录成功。
- 隔离网页登录需要 Android 9 / API 28；发布配置已将最低系统版本设为 API 28。
- Android 退到后台时立即保存播放会话与音量，不只依赖退出事件和 30 秒定时保存。
- 下载完成后通过 Dialog.SaveCopy 打开 Android 系统文件保存器；不再把内部临时文件当作已下载到用户目录。取消不提示成功，导出结束清理暂存目录。
- Android 登录桥接通过构建标签隔离；Windows 编译不依赖移动 Native API。
- 媒体通知与后台播放：internal/androidmedia 的 Kotlin 前台媒体服务接入 MediaSession、播放状态和进度、封面、播放／暂停／前后切歌／定位；播放前请求音频焦点，播放时持有 WakeLock，暂停释放，通知保留 5 分钟后清理。临时焦点丢失暂停并在焦点恢复后恢复，耳机拔出暂停。模拟器已验证通知信息、退后台持续播放、系统媒体命令、熄屏和 WakeLock 释放；真实蓝牙设备、来电／其他应用抢占焦点尚需实机验证。
- React 手机设计已移植到原生 MyGo：歌词／律动共享播放页、形态切换、纵向切歌、插件导航、全屏分页、迷你播放器、队列／来源／设置选项等底部抽屉。
- 安卓搜索框移除 Ctrl K 提示并扩大清空热区；清空搜索、分页无上一页、删除歌单无历史、路由所属插件失效时回到歌词／律动，插件首页仍作为内容分页保留。状态栏底色随播放页取色／内容页／侧栏和遮罩变化，通过 SystemBars 切换图标明暗；侧栏右侧圆角收至 18dp，并从状态栏下方开始。
- 歌词页右上角提供搜索和队列，顶部只显示正在播放曲目的插件来源。侧栏以紧凑账号条提供登录、个人页、退出确认和应用菜单，保留独立音乐源切换。迷你播放器进度使用连续圆形曲线，固定播放控件尺寸，避免长歌名挤压。

## 已核对的复用逻辑

- 切换音乐源调用 activate 保存 Source、加载源数据，播放队列保存自己的曲目 Source，不随浏览源切换而替换。
- 播放会话包含队列、播放顺序、当前位置、随机／循环和来源；恢复为暂停，校验索引和排列。
- 歌词和律动共用同一个 Player。手机手势测试覆盖模式切换、短拖动忽略、抽屉优先返回。

## 尚未完成，不能当作已支持

1. **媒体实机验证**：需在真机核对不同厂商的电池策略、蓝牙耳机按键、音频焦点抢占及恢复。不能以模拟器验证代替全部设备兼容性。
2. **本地目录扫描**：MyGo 的 ACTION_OPEN_DOCUMENT_TREE 返回目录 URI，但当前 HostImpl.copyToFile 仍按普通文件调用 openInputStream。现有 Go 文件夹扫描不能直接使用它；需要 SAF 树遍历和持久授权，或明确采用导入应用目录的产品流程。
3. **系统文件导出实机验收**：代码已接 SaveCopy；待真实曲目验证取消、存储提供程序失败及大文件导出。
4. **登录完整回归**：用户已确认成功登录；取消／重复打开／超时／旋转和网络中断需继续设备验证。无账号自动化用例不能替代真实服务验证。
5. **插件兼容性**：社区、安装/加载入口及 WebDAV 统一检查显式 `platforms`；Android 禁止外部程序执行，声明 process 权限本身不再导致整插件拒装。确实不兼容的项目在云端保留但本机不安装，支持 Android 的 zip 不再被桌面误当作通用包。无平台声明不等于已经真机验证，OAuth 回调、URL 跳转、HE-AAC 等条件分支及插件内部平台判断仍需逐插件验收。
6. **视觉与交互打磨**：导航已复用 sidebarItems 的插件 Navigation 和能力集合；继续逐项核对 React 设计与真实数据下的长文本、不同屏幕尺寸和触摸反馈。

## 本地依据

- upstream/mygo/docs-zh/mobile/plugins.md
- upstream/mygo/nowplaying_other.go
- upstream/mygo/internal/mobile/android/mygo/src/main/java/dev/mygo/Sound.kt
- upstream/mygo/internal/mobile/android/mygo/src/main/java/dev/mygo/HostImpl.kt
- upstream/mygo/plugins/background/background.go
- upstream/mygo/dialog.go（SaveCopy）
