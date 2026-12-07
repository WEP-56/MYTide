# Android helper 构建指南

[插件开发指南](plugins.md) · [Android 协议参考](plugin-android-protocol.md)

保留 JS 的 host.spawn、既有文本协议和常规程序入口，将业务 helper 编译为 Android 共享库后放入插件 ZIP。无需把业务 helper 提交到 MYTide，也无需随宿主 APK 发版。

## 前提

- helper 及所有原生依赖能构建为 Android 目标；只有 Windows DLL、macOS dylib 或不可移植桌面组件的项目需要先替换/移植依赖。
- 使用含 Android v1 扩展的 MYTide 构建；v0.4.1 发布包已包含该能力，插件仍应进行能力探测。
- 本仓库构建脚本面向 Windows/PowerShell，默认使用 Android NDK 28.2.13676358，可用 `-NDK` 指定目录。
- Go helper 使用 **Go 1.27.3**，脚本对其他版本明确报错；C/C++ helper 不需要 Go 环境适配。

## 构建

在 MYTide 仓库目录执行，下列输入/输出路径替换成自己的项目路径：

```powershell
# C：保留 int main(int argc, char **argv)
./scripts/build-android-helper.ps1 -Architecture arm64 -Language C -Source ./helper.c -Output ./plugin/bin/helper.so

# C++：自动生成 C ABI 包装，默认静态链接 C++ 运行库
./scripts/build-android-helper.ps1 -Architecture arm64 -Language 'C++' -Source ./helper.cpp -Output ./plugin/bin/helper.so

# Go：ProjectPath 为 package main 目录，工具自动注入并清理导出包装
./scripts/build-android-helper.ps1 -Architecture arm64 -Language Go -ProjectPath ./helper -Output ./plugin/bin/helper.so
```

使用 `-Architecture amd64` 生成 x86_64 模拟器目标；`arm` 对应 armeabi-v7a。C/C++ 可传多个 Source 和 CompilerArguments。多文件项目使用自己的 CMake/构建系统时，遵循下方 ABI。不要同时对同一个 Go helper 目录运行多个构建，临时包装会参与该目录的编译。

目录最小示例：

```text
plugin/
  plugin.json
  index.js
  bin/helper.so
  bin/libdependency.so
```

对应 `permissions.process: ["bin/helper"]`、`android: {"version":1,"supported":true}`，JS 仍调用 `host.spawn("bin/helper", args)`。同目录依赖自动进入库搜索路径，多 ABI 目录布局见 [协议参考](plugin-android-protocol.md#hostspawn-与文件约定)。

## 共享库 ABI 与依赖

底层入口：

```c
__attribute__((visibility("default")))
int mytide_helper_main_v1(int argc, char **argv);
```

返回值是退出码。stdout/stdin 保持原 IPC 协议，日志写 stderr。每次运行在一个新的 runner 进程中；主库在进程退出前保持加载。

自行构建应设置：

```text
-shared -fPIC
-Wl,-z,max-page-size=16384
-Wl,-z,global
-Wl,-rpath,$ORIGIN
```

使用 Android 工具链和目标 ABI，不能把普通 Linux ELF、Windows EXE 或 Mach-O 重命名为 .so。主库及依赖均应符合目标系统页大小要求。适配库向 SDK 提供的回调必须导出为可见符号；跨语言 ABI 使用 extern "C"。

runner 以 RTLD_GLOBAL 加载主库，主库的 DF_1_GLOBAL 允许后续 SDK 解析它的公开回调；这个作用域只在当前 helper 进程内。宿主不内置通用 Node/N-API、JVM/JNI 或服务专用 SDK，相关适配与依赖由插件提供。依赖需与主库一起打包，不能假定系统上已有桌面运行库。

## Go 初始化约定

Go 构建使用 c-shared 和 cgo，脚本临时生成入口包装，完成后恢复环境并清理临时文件。

工具通过 [构建局部 overlay](../scripts/go-android-environment.ps1) 处理 Go 1.27.3 Android c-shared 的初始环境表：在 runtime 启动阶段读取 libc environ，因此依赖包/主包的变量初始化、init 和 main 均能读取继承环境，无需逐变量调用 C getenv。不会修改全局 GOROOT。

- 此适配固定到 go1.27.3；升级工具链要验证 runtime 启动代码后更新工具，不能绕过版本检查。
- 保留未设置变量与空字符串的差别，Go Setenv/Unsetenv 同步 C 环境。
- 不保证初始化后任意 C 线程直接更改 environ 会自动刷新 Go 缓存。
- **os.Args 在导出入口调用 main 前设置，init 中不能依赖 helper 命令行参数。** 将参数解析放在 main。
- 不要从 os.Executable 推算插件资源目录：实际可执行文件是 runner。

## 工作目录和环境

| 变量 | 内容 |
| --- | --- |
| MYTIDE_PLUGIN_DIR | 当前插件代码/资源目录，也是工作目录 |
| MYTIDE_DATA_DIR | 当前插件持久数据目录 |
| MYTIDE_HELPER_DIR | 宿主安装的通用 runner 目录 |
| MYTIDE_LIBRARY_DIR | 本次主库所在目录 |
| TMPDIR | 数据目录下的 native-tmp，宿主确保存在 |
| LD_LIBRARY_PATH | 本次主库目录与宿主原生目录 |

临时文件由 helper 清理。依赖相对文件时显式使用上述目录；Android content:// 和 SAF 权限不会自动转为普通文件读写能力。

Go helper 可用 os.Environ 构造子进程环境。二级原生组件也应作为插件库交给 runner：

```go
runner := filepath.Join(os.Getenv("MYTIDE_HELPER_DIR"), "libmytide_helper_runner_v1.so")
library := filepath.Join(os.Getenv("MYTIDE_PLUGIN_DIR"), "native", "libsecondary.so")
cmd := exec.CommandContext(ctx, runner, library, "secondary", "--mode", "stdio")
cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+filepath.Dir(library)+":"+os.Getenv("MYTIDE_HELPER_DIR"))
```

示例省略导入及错误处理。实际代码需校验路径归属、为加载代码设置只读权限、管理超时/输出上限和子进程退出。顶层 host.spawn 不会拦截 helper 内部任意 exec；不能直接执行下载目录里的普通 ELF。需要 JVM、GUI 或桌面系统接口的组件仍需自行移植。

## 排错

| 现象 | 检查 |
| --- | --- |
| helper 不存在 | `.so` 后缀、命令映射、{abi}/{arch}、ZIP 是否携带产物 |
| wrong ABI / ELF type | NDK 目标、设备 ABI、是否误打包桌面或普通可执行文件 |
| dlopen library not found | DT_NEEDED 依赖是否齐全、依赖 ABI、LD_LIBRARY_PATH/$ORIGIN |
| cannot locate symbol | 导出名/C ABI、可见性、主库 -z global、宿主 runner 是否为更新版本 |
| entry missing | 是否导出 mytide_helper_main_v1，而非只有普通 main |
| Go getenv 为空 | 是否用完整脚本及其 Go overlay 重编；依赖或构建缓存是否指向旧产物 |
| init 中参数不正确 | 改为在 main 解析 os.Args |
| 程序写输出后一直 wait | 必须持续 readLine 消费有界输出，并按协议关闭 stdin |
| 写文件失败 | 使用可写数据/TMPDIR；确认实际文件访问权限，不把 content:// 当文件路径 |

能力查询只能检查可解析性，不能预先证明 SDK 能加载或服务端接受签名。原生代码获得应用身份，业务组件应自行控制允许的操作和输出。

## 测试与交付

通用设备验证（需 Android SDK/JDK、匹配 ABI 的设备及本仓库 Android 构建依赖）：

```powershell
./scripts/test-android-protocol.ps1 -Architecture amd64 -Device 127.0.0.1:5555
```

脚本从当前工作区制作隔离应用 `app.mytide.protocolprobe`，APK 仅带通用 runner，安装后再放入插件动态库。覆盖 C/C++/Go IPC、环境初始化、SDK 多级依赖及回调、二级 runner、缺库失败、退出码与授权清理。不会覆盖主应用；会更新同包名的协议测试应用。报告保存在 `artifacts/android-process-result.json`，该目录不纳入发布源码。

真实 helper 基准及其验证范围见 [插件开发指南](plugins.md#验收与参考插件)。发布前应在自己的插件上完成：

1. 目标 ABI 构建、导出符号、动态依赖及页对齐检查。
2. 从 ZIP 安装、未授权/授权/撤销、正常/异常退出、升级后重新加载。
3. 真实业务输入、返回值、文件保护及网络失败处理。
4. ARM64 实机验证，并与模拟器结果分开记录。

交付 ZIP、版本/源码提交、各 ABI 的 helper 和依赖、许可证、构建命令与摘要。普通插件无需编辑宿主 `android-helpers.json`；该文件只管理可选的宿主内置组件，通用 runner 由宿主构建流程提供。
