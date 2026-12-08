# 发布

`mygo.json` 是应用版本的唯一来源。MyGo 将它写入运行时、Windows 资源与 Android versionName；设置「关于」读取 `mygo.App.Version()`。未打包的 `go run` 显示「开发构建」。插件兼容基线版本独立，不随 MYTide 版本修改。

## 自动发布

1. 更新 `mygo.json` 的版本，并在 `docs/releases/v<版本>.md` 写发布说明。
2. 提交代码后推送同名 tag，例如 `git tag v0.3.0`、`git push origin v0.3.0`。
3. `.github/workflows/release.yml` 校验 tag 与配置一致，构建 Windows x64 Setup、Android ARM64 和 x64 APK、macOS 通用 DMG，验证 APK 签名及 16KB 对齐，全部成功后发布 Release 和 SHA256SUMS。

新建的 0.x 和含后缀的版本标记为预发布；重发时保留已有 Release 的预发布状态并刷新发行说明。单个构建失败不会发布缺少平台的 Release；修复构建后可重跑工作流。手动触发可使用 main 上修正后的工作流，在 tag 输入框填写已存在的版本 tag；各构建仍检出该 tag 的源码并校验版本，避免为了修复 CI 改写 tag。

Windows 和 macOS 使用 `go.mod`，Android 使用 `android.mod`，两者锁定同一已发布 MyGo 模块版本；CI 会检查版本一致。`android.mod` 仅额外启用本地原生 helper 模块，不再依赖 `upstream/mygo` 源码检出。更新框架时应同时更新两份模块清单及校验文件，保证同一 tag 的依赖可重建。

## Android 签名

仓库 Actions Secrets：

- `ANDROID_KEYSTORE_BASE64`：PKCS12 发布密钥库的 Base64。
- `ANDROID_KEYSTORE_PASSWORD`：密钥库和私钥密码。

别名固定为 `mytide-release`。工作流将密钥写入 runner 临时目录，注入 MyGo 的签名配置；缺少密钥时直接失败，不生成调试签名的 Release。密钥文件和密码不提交到 Git，也不上传为构建产物。维护者需独立安全备份发布密钥，丢失或更换将阻止老用户覆盖升级。

Android 最低 API 28，以满足独立 WebView 登录数据目录需求。ARM64 APK 面向实机；amd64 APK 面向 x64 模拟器。没有 Windows 代码签名证书时 Setup 仍可构建，但系统可能提示未知发布者。

本地用 `scripts/build-android.ps1 -Architecture arm64` 或 `-Architecture amd64` 分别构建，输出为 `build/android-<架构>/MYTide-<版本>-android-<架构>.apk`。两种架构可以并存；`-Install` 只会安装本次生成的 APK。

macOS CI 使用 `macos-15`，运行测试（600 秒超时），再构建 `darwin/universal` 并校验 arm64/x86_64、Info.plist 版本、ad-hoc 签名完整性和 DMG。当前不配置 Developer ID 或公证；发行说明必须明确这一点。
