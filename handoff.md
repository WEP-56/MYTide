# MYTide 交接：WebDAV 插件与登录态同步

## 2026-12-05 验收通过，已推送

用户在 Windows 与安卓两端用真实 Cloudreve 服务验收通过，"终于搞定了"。

- **Windows "invalid WebDAV server address" 根因**：Ctrl+V 的按键码 `0x16` 被当作文本塞进了地址开头，输入框里不可见。`parseAddress` 原先只去空白不去控制字符。这是 MyGo Windows 后端的粘贴处理问题，未改框架。
- 修复三层：`davsync.CleanAddress` 去首尾控制字符；`saveWebDAV` 用它清理后再保存；`initWebDAV` 启动时自动修复老版本存的脏配置并回写。回归测试 `TestWebDAVClipboardKeyCode`。
- 工作区有 8 个只有换行符差异的文件（`community.go`、`console_*.go`、`headers*.go`、三个 `*_test.go`），未纳入提交。

## 2026-12-05 结构重构与兼容性

用户反馈"能用但担心是屎山"。本轮**行为零改变**的结构重构，不是重写：

- `internal/app/webdav.go`：150 行的 `syncWebDAV` 拆成 `syncPlan` + 六步（`readRemote / buildLocal / merge / publish / installMissing / restoreAuth`），每步一个短函数，`installRecorded` 和 `verifiedAccount` 独立出来。
- `internal/plugin/auth_sync.go`：`ExportAuth` 上方补了完整的锁与代际模型注释（`authSession / authGate / storageEpoch` 三者如何配合，以及 `ExportAuth` 为什么"读时可能写"）。签名未改。
- `internal/davsync/model.go`：包注释说明发布顺序（`.part` → 回读 → MOVE）和合并语义（退出优先于刷新）的缘由。`snapshots.go` 的 `list` / `ReadSnapshots` 注释列出服务端可变化的点（href 绝对/相对、propstat 分块、MKCOL 405）。
- **新增限流处理**：`davsync.StatusError`（含 `RetryAfter`，支持秒数和 HTTP 日期两种格式，上限 2 分钟）。`runWebDAV` 遇到 429 或带 `Retry-After` 的 503 时等待一次后重试，页面显示等待时长。坚果云免费版 600 次/30 分钟的额度与所有第三方应用共用，这是最常见的撞限场景。
- 兼容性调研结论（服务端源码级）已写入 `docs/webdav-sync.md` 的「服务端兼容性」表。关键发现：坚果云必须用**应用密码**；TeraCloud 必须用 `/dav/` 而非 OAuth 的 `/v2/dav/`；Alist 原版和 KodBox 忽略 `Overwrite: F`，但因目标名随机，实际可跑通。
- 验证：`go test ./internal/...`、`go vet ./...`、安卓 `TestMobile|TestWebDAV|TestCloudSync` 全过。新增测试 `TestStatusErrorRetryAfter`、`TestWebDAVStatusErrorSurfacesRetryAfter`。
- 构建：`build/windows-amd64/MYTide.exe` 已重建；安卓包安装到 `127.0.0.1:5555`。用户自行测试真实账号。

## 2026-12-05 WebDAV 流程修复

保存配置后立即同步，先列目录，缺失时才创建。改用设备独立快照，上传后回读校验并改名发布。下载支持存储端重定向，跨源时剥离凭据。验证采用本地测试服务，具体协议见 `docs/webdav-sync.md`。

## 2026-12-05 落地更新

- 安卓返回修复已构建并保留数据覆盖安装到 `127.0.0.1:5555`，用户明确验证「返回行为正常，此修复完成」。此项关闭。
- WebDAV 已实现。用户修正入口要求：账号区上拉菜单新增「☁ 云同步」，独立 WebDAV 页面，不放入设置。桌面和安卓均按此实现。
- 用户进一步明确：只填写地址、用户名、密码，不接受额外同步口令；自部署服务使用 HTTP，必须支持 HTTP 和 HTTPS。当前实现已按此调整，文件密钥自动由 WebDAV 密码派生，首次保存默认自动同步，保存即同步。
- 同步范围、协议、配置与限制见 `docs/webdav-sync.md`。未保存配置前不连接；尚未接入用户真实 WebDAV 服务或读取/上传真实登录凭据。
- 验证完成：`go test ./internal/... -timeout 120s`、`go vet ./...`、安卓 `TestMobile|TestWebDAV|TestCloudSync`、`git diff --check`。截图检查产物在 `artifacts/webdav-ui/`。
- 新安卓包 `build/android/mytide-0.2.1.apk` 已覆盖安装到模拟器并启动，保留用户数据；Windows `build/windows-amd64/MYTide.exe` 已构建。版本仍为 0.2.1，没有发布新版本。
- 以下内容是实施前调研记录，不能再将「尚未实现」视为当前进度。

更新时间：2026-12-04。用户要求今天先记录，明天再落地。**目前只完成调研，没有实现或启用 WebDAV，也没有读取、上传或修改真实登录凭据。**

## 用户要求

- WebDAV 自动同步仅包含插件清单和登录态。
- 缺失插件静默安装补全，随后恢复可迁移登录态。
- 不同步播放记录、歌单、收藏、队列、设置、缓存或其它应用数据。
- 不要把整个 `plugin-data`、`storage.json` 或插件设置打包上传。
- 不需要现在发布新版本；用户会继续打磨安卓设计。

## 已确认的代码路径

- `internal/plugin/plugin.go`：Manifest、Load、Plugin.storage、writeJSON、Close、callWithin。存储值是 `map[string]json.RawMessage`，由 `mu` 保护。`starting` 锁负责运行时启动/关闭。
- `internal/plugin/host.go`：host.storage.get/set/remove，持久化 `storage.json`。这是通用存储，没有现成的认证字段声明。
- `internal/plugin/source.go`：SignIn、SignOut、Account；登录状态由插件自行管理。
- `internal/plugin/install.go`：Origin 记录 Repo/Version，Fetch/Latest/FetchRelease/Pending.Install。已有编译、路径、归档大小与插件 ID 校验。
- `internal/app/plugin_install.go`：pluginInstalled 将新插件注册到当前 app，可复用但不得触发 showInstalled 或切换用户当前页面。现有安装/更新/移除可能与后台同步并发，需要协调。
- `internal/app/ui_account.go`：登录成功后 afterAccount 清理个人数据视图；退出登录异步调用 SignOut。同步后要刷新账号和个人视图，但不能导航、打断播放。
- `internal/app/sources.go`：boot/startLibrary，可作为启动同步入口。
- `internal/app/ui_settings.go`：桌面设置分区；`ui_mobile_sheets.go` 的 mobileSettings 是安卓设置入口。两端共用同步状态与配置逻辑，界面延续现有设计。
- `internal/app/ui_main.go`：mobileHomeReturn 才是安卓「歌词／律动」首页；pageHome 是插件探索内容。

## 现有插件认证字段（只检查了源码与来源文件，未读取凭据值）

Windows 安装位置：`C:/Users/14844/AppData/Roaming/MYTide/plugins`。

| 插件 ID | 已安装来源 / 版本 | 认证相关 storage 键 | 必须排除 |
| --- | --- | --- | --- |
| netease | sogud/mygo-music-netease / v0.1.14 | session（cookies、profile）；deviceId 是请求用安装标识，是否需要随认证迁移需验证 | 播放/个人内容缓存与其它设置 |
| qishui-app-login | lane128/mygo-music-qishui / v1.0.17 | session，含 version、deviceID、installID、cookies、account | FEED_FIRST_USE_KEY 等非认证数据 |
| bilibili | GentleM4dman/mygo-music-bilibili / v0.5.0 | cookie、account、refreshToken | lastPlayed；visitor 为匿名访客信息，默认不迁移 |

注意：网易云 session 有内存缓存，直接替换磁盘文件不会生效。汽水 session 包含认证配套设备标识。Bilibili SignOut 删除 cookie/account，但 refreshToken 清理语义还需核对。白名单适配应绑定 **来源仓库 + 插件 ID**，不可只凭 ID 向同名其它插件注入凭据。

认证信息可以搬运，但服务端可能使其过期或限制跨设备使用。恢复后调用 Account 验证；失败应显示需重新登录，不能伪造登录成功。未知插件默认只同步清单，后续通过显式认证键声明（例如 Manifest 中新增 authSync）接入，不能猜字段名后复制全部存储。具体协议尚未定稿。

## 本地密钥存储已有能力

已检查本地 MyGo 源码，安卓 **已有** Secrets 实现，不必先写 Kotlin 插件：

- `upstream/mygo/secrets.go`：mygo.Secrets.Set/Get/Delete；MaxSecretSize = 2560 字节。
- `upstream/mygo/internal/mobile/services.go`：移动端 Secrets 桥接。
- `upstream/mygo/internal/mobile/android/mygo/src/main/java/dev/mygo/Secrets.kt`：AndroidKeyStore AES 密钥。
- Windows 对应系统 Credential Manager；其他系统失败时不要悄悄退回明文凭据文件。

建议 WebDAV 密码与独立同步口令存系统凭据库；普通连接配置只保存在本地，不纳入同步。

## 明天实现建议（尚未实施，需边实现边核对）

1. 定义窄范围版本化同步协议：插件 ID、可信来源、版本、认证载荷、每项修订信息；认证载荷有明确白名单。
2. 认证传输使用经验证的标准加密方案（例如 PBKDF2 + AES-GCM），每次随机盐/nonce，独立同步口令；限制文件大小、KDF 参数与条目数量，错误口令/损坏文件不能覆盖云端。
3. WebDAV GET/PUT、必要的 MKCOL；HTTP 超时与取消、HTTPS、凭据不得跟随跨站重定向。使用强 ETag 的 If-Match / If-None-Match 避免两端覆盖；不支持安全条件写入时显式报错，不盲写。
4. 插件清单按缺失补全，默认不自动卸载另一端已有插件。退出登录需要独立修订/清除记录，避免旧设备把已退出账号重新上传恢复。首次空设备也不能覆盖云端登录态。自动刷新令牌与用户切换账号的冲突要区分处理。
5. 安装前核对来源与插件 ID；不要用最新不明版本接收旧认证载荷。复用现有安装器，下载临时文件无论成功失败均清理。对本地 ZIP / 无 Origin 插件明确标注不能自动补全，不猜仓库。平台专属插件也应能重试/跳过并呈现原因。
6. 导入认证需与插件运行时串行协调，清理内存会话且保留非认证存储；避免关闭/写入期间旧请求把旧 token 写回来。只刷新对应账号视图，不切换页面/音乐源，不改播放器。
7. 设置提供 WebDAV 地址、用户名、密码、同步口令、启用/停用、手动同步、上次结果。自动同步采用启动 + 安装/登录/退出事件防抖 + 有界轮询，离线失败可重试，后台静默。
8. httptest 覆盖加密、错误口令、ETag 冲突、首次空设备、双端合并、退出记录、来源不符、字段越权与安装失败。插件导入测试验证非认证键不变。UI 在两种构建下验证。

## 验证与环境

- Windows：`go test ./internal/... -timeout 120s`，`go vet ./...`。
- 安卓 UI：`go test '-modfile=android.mod' -tags mytide_mobile ./internal/app -run '^TestMobile' -count=1`。
- `go.mod` 使用 MyGo v0.9.0；`android.mod` 使用本地 upstream/mygo。不要为安卓改动误升级桌面依赖。
- 本轮 `adb devices` 列表为空；原测试设备地址 `127.0.0.1:5555` 未连接，明天先确认模拟器。
- Python PATH shim 不可用时用 `C:/Users/14844/miniconda3/python.exe`。
- 英文 UI 字符串经 T/Tf 翻译，在 `internal/i18n/zh_cn.go` 补中文；已有测试禁止业务 Go 文件硬写中文。
- 用户要求下载测试完删除二进制。上轮 release 下载文件已清理，报告留在 `artifacts/release-verification-v0.2.1.txt`。

## 本轮另一个独立修复：安卓返回

用户要求：非首页返回到「歌词／律动」，首页返回保持不变。
发现 mobileView 只在非首页注册 Escape/Back，MyGo 在首页会把系统返回交还 Android；mobileBack 又会沿桌面 history 回退。
本轮修改为始终注册返回处理；分页返回直接 mobileHomeReturn；无覆盖层的首页消费返回但不改状态。抽屉/侧栏/对话框仍优先关闭最上层，再返回首页。

修改文件：`internal/app/ui_mobile.go`、`internal/app/mobile_test.go`。新增用例覆盖嵌套历史下的 Escape、Back、工具栏返回，以及歌词/律动首页连续返回后歌曲和模式不变。

### 返回适配待验证（明天）

用户已关闭模拟器，要求停止追加验证。**本轮未构建、安装或在安卓设备验证此修改。**

- 启动模拟器并重新连接 adb，再构建安装调试 APK；保留现有用户数据，不卸载应用。
- 三键导航的系统返回：设置 → 搜索等多层分页只需一次返回即到「歌词／律动」，不能回到上一分页或插件探索页。
- 手势导航的边缘返回：提交手势与系统返回键一致；取消手势保持当前页。
- 歌词首页和律动首页连续返回：应用留在前台，歌曲、播放进度、播放状态与模式不变。
- 首页/分页上的侧栏、底部抽屉、队列、登录与退出确认弹层：先关闭最上层，分页再返回首页；不触发误操作。
- 搜索输入法展开时先检查系统收起键盘的行为，再检查返回首页；清空搜索按钮与左上角返回仍正常。
- 验证返回过程的页面过渡动画和迷你播放器形态，无闪屏或桌面探索页露出。

已执行的桌面定向测试通过：`go test ./internal/app -run 'TestHistory|TestClearSearch|TestAbout' -count=1 -timeout 120s`；`git diff --check` 通过。用户要求停止追加验证之前已启动的安卓 UI 测试也通过：`go test '-modfile=android.mod' -tags mytide_mobile ./internal/app -run '^TestMobile' -count=1 -timeout 120s`（10.635 秒）。这些是自动化测试，设备验证仍以上述清单为准。
