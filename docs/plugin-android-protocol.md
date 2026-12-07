# Android 插件协议 v1

[插件开发指南](plugins.md) · [helper 构建指南](android-helper-integration.md)

本协议在 mygo-music 0.1.26 的数据源协议上增加 Android 支持声明、能力查询和原生 helper 运行方式，保留原导出、数据模型与权限语义。不实现其他分支的 background、discovery、host.nowPlaying 等扩展。

本文对应当前源码；旧版 v0.4.1 APK 不含本扩展。`minAppVersion` 仍指上游协议版本，使用 `host.capabilities` 探测扩展支持。

## 支持声明

```json
{
  "permissions": {"process": ["bin/helper"]},
  "android": {"version": 1, "supported": true}
}
```

| 字段 | 语义 |
| --- | --- |
| android 省略或 null | 未声明 Android 支持；仍允许加载旧 JS，不授权原生执行 |
| version | 扩展版本，当前为 1；Android 拒绝未知版本 |
| supported | 应显式填写；false 拒绝 Android，true 表示作者声明已适配 |
| programs | 可选的命令到库路径映射 |

桌面不使用 android 字段作平台拒绝判定。现有顶层 `platforms` 如存在仍构成约束：排除 android 的列表会拒绝 Android，不能由 supported=true 覆盖。建议只在确实需要限制全部平台时填写 platforms。

`permissions.process` 表示请求的能力，不代表插件每项功能都必须启动外部程序。旧 JS 的非 helper 功能继续运行，实际调用不满足要求的 helper 时才返回错误。

## host.spawn 与文件约定

```js
const child = host.spawn("bin/helper", ["--mode", "stdio"]);
child.write(JSON.stringify(request) + "\n");
const line = await child.readLine();
child.closeStdin();
const code = await child.wait();
```

Android 插件提供 `bin/helper.so` 即可，宿主自动为未以 .so 结尾的命令添加后缀。绝对命令路径也必须位于当前插件内，并先满足原 process 权限。桌面仍按原版方式启动程序。

现有按平台命名的代码可继续使用：`bin/helper-${host.platform}-${host.arch}` 对应 `bin/helper-android-arm64.so` 或 `bin/helper-android-amd64.so`。

多 ABI 通用包可提供映射：

```json
{
  "android": {
    "version": 1,
    "supported": true,
    "programs": {"bin/helper": "native/{abi}/libhelper.so"}
  }
}
```

| host.arch | {abi} | 用途 |
| --- | --- | --- |
| arm64 | arm64-v8a | ARM64 设备 |
| amd64 | x86_64 | x64 模拟器/设备 |
| arm | armeabi-v7a | 32 位 ARM 构建目标，需单独验证 |

`{arch}` 展开为 Go 架构名。映射键是 JS 传入的原始命令；值必须为插件内 `.so` 相对路径，不得通过符号链接逃逸。permissions.process 仍针对原命令检查，不因映射自动扩大授权。

不以 `.so` 结尾的短 ID 是宿主内置 helper 的保留映射形式，普通插件应使用自动后缀或路径映射，无需修改宿主打包清单。

## 进程对象

| 成员 | 语义 |
| --- | --- |
| pid | 独立 runner 进程的 PID |
| write(text) | 同步写入 stdin，不自动加换行；大量写入会阻塞，应按请求/响应协议控制 |
| closeStdin() | 关闭 stdin；是否等待 EOF 后退出由 helper 决定 |
| readLine() | Promise，返回下一行文本，正常 EOF 为 null；读取错误会拒绝 |
| wait() | Promise，退出码；重复调用保留同一结果，非正常终止可能为 -1，宿主等待失败会拒绝 |
| kill() | 终止直接子进程 |
| errorOutput() | stderr 尾部文本，用于诊断 |

readLine 按换行分隔，返回值不含换行符；stdout 用于协议，诊断日志写 stderr。输出缓冲有界，应持续调用 readLine；大量输出时不能只 wait 而不读取。关闭插件或撤销授权会终止所属直接子进程，runner 在宿主死亡时跟随终止。不保证递归清理 helper 自行派生的孙进程，插件必须管理其生命周期。

进程隔离不等于权限沙箱：原生代码具有应用身份，不能把 permissions.network 理解为原生网络防火墙。

## 能力查询

```js
const command = `bin/helper-${host.platform}-${host.arch}`;
const caps = typeof host.capabilities === "function"
  ? host.capabilities(command)
  : null;
```

Android 示例：

```json
{
  "androidProtocol": 1,
  "platform": "android",
  "arch": "arm64",
  "androidSdk": 35,
  "process": {
    "mode": "plugin-library",
    "granted": false,
    "programs": {"bin/helper-android-arm64": true}
  }
}
```

programs 包含显式映射、无通配符的 process 声明及可选参数指定的命令。true 表示主库、ABI、runner 与命令权限可解析，不保证所有动态依赖、导出入口和业务接口可用；granted 独立表示用户授权。查询不启动 helper。

桌面 process.mode 为 native、programs 为空表、androidSdk 为 0；androidProtocol 表示宿主理解的扩展版本，不是“当前正在 Android”的布尔值。没有此函数的原版宿主需继续走原有逻辑。

## 执行与授权

业务库随插件 ZIP 安装、更新；MYTide 只提供通用 runner。每次 spawn 创建独立进程，在该进程内加载插件库。库必须是正确 Android ABI 的 ET_DYN 共享库，不含可执行文件解释器，满足 16 KB 段对齐并导出约定入口。

主库与同目录普通 `.so` 依赖在运行前去掉写权限；升级应替换文件，不原地修改正在加载的代码。运行目录、环境变量、依赖及构建要求见 [helper 指南](android-helper-integration.md)。

Android 授权绑定安装来源 repo、process 权限和完整 android 声明。改变这些内容后需重新授权；同样声明下更新业务代码或 helper 内容可保留授权，不要求宿主发版。桌面历史布尔授权不自动授予 Android 权限；同步也不能绕过该绑定。

## 发布包

推荐命名：

```text
plugin-android-arm64.zip
plugin-android-amd64.zip
plugin-android.zip       # 包含所声明支持的 Android ABI
plugin-universal.zip    # 包含所声明支持的全部平台/ABI
```

选择优先级：同平台同架构 > 同平台无架构 > 无平台同架构 > 通用包；同优先级保持 Release 中的顺序。支持 arm64-v8a/aarch64、x86_64/x64、armeabi-v7a、macos/osx、win/win32/win64 等别名。文件名只是发行约定，不会替作者验证包内依赖。

ZIP 根目录建议直接放 plugin.json 和可运行入口；源码归档若缺少编译好的 helper，不能作为原生插件安装包。没有可匹配 ZIP 而存在其他 ZIP 时会报告目标不匹配；无 ZIP 时可能使用源码归档。为避免歧义，请提供规范的目标安装资产，不把辅助素材命名成同优先级的插件包。

安装、更新和同步最终检查实际解包内容。不要把 GitHub topic、默认分支声明、能力查询或编译成功当作完整运行认证。发布验收建议与真实 helper 参考见 [插件开发指南](plugins.md#验收与参考插件)。
