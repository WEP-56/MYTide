# Android helper 示例

这个插件演示 JS 使用原版 `host.spawn` 调用随 ZIP 携带的 Android helper。完整约定见 [协议参考](../../docs/plugin-android-protocol.md) 和 [构建指南](../../docs/android-helper-integration.md)。

## 构建和安装

在 MYTide 仓库根目录执行：

```powershell
./scripts/build-android-helper.ps1 -Architecture arm64 -Language C -Source ./examples/android-process-probe/echo.c -Output ./examples/android-process-probe/bin/echo.so
New-Item -ItemType Directory -Force ./artifacts | Out-Null
Compress-Archive -Path ./examples/android-process-probe/plugin.json,./examples/android-process-probe/index.js,./examples/android-process-probe/bin -DestinationPath ./artifacts/android-process-probe-android-arm64.zip -Force
```

x64 模拟器改用 `-Architecture amd64`，安装包名称相应改为 `android-process-probe-android-amd64.zip`。依次构建各 ABI 并分别打包，避免后一次构建覆盖前一次产物。

使用含 Android v1 扩展的 MYTide 导入 ZIP，允许该插件启动外部程序，然后打开插件首页。成功时页面描述为：

```json
{"line":"echo:hello","eof":null,"code":0}
```

尚未授权或主库不可解析时，页面显示能力查询结果。旧宿主会显示缺少扩展的提示。本示例用于 Android IPC，没有桌面可执行文件，也不提供音乐播放。

## 其他语言与依赖

- `echo.cpp`：C++ 常规 main 入口与标准输入输出。
- `go/`：Go main、包初始化环境、临时文件、子进程环境和二级 runner。
- `native-sdk/`：原生 SDK 多级依赖，以及 SDK 对主库公开符号的回调。

这些夹具由 [通用验证脚本](../../scripts/test-android-protocol.ps1) 统一构建和运行；直接更换首页示例的 helper 时，返回文本也会随语言改变。通用验证的环境要求、独立应用包名和输出位置见 [构建指南的测试与交付](../../docs/android-helper-integration.md#测试与交付)。
