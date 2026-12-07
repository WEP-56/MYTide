# 插件开发指南

MYTide 兼容 mygo-music 0.1.26 的音乐数据源协议，并提供可选的 Android 扩展。插件由 `plugin.json`、JavaScript/TypeScript 入口和资源组成；需要原生能力时，可附带 helper。

- [Android 协议参考](plugin-android-protocol.md)：支持声明、能力查询、进程接口与发布包。
- [Android helper 构建指南](android-helper-integration.md)：C/C++/Go 构建、依赖、运行目录和排错。
- [完整 JS 示例](../examples/demo-plugin/)：歌曲、歌单、账号、播客、电台、评论和自定义页面。
- [原生 helper 示例](../examples/android-process-probe/)：进程通信、Go 环境和原生 SDK 依赖。

v0.4.1 发布包包含 Android 原生 helper 扩展；开发和验收应记录宿主提交号，并使用 `host.capabilities` 探测支持情况。插件的 `minAppVersion` 表示上游协议版本，不是 MYTide 产品版本；不能填写 MYTide 版本来判断 Android 扩展是否存在。

## 创建插件

目录示例：

```text
my-plugin/
  plugin.json
  index.js
  icon.png
  locales/zh-CN.json
```

`plugin.json`：

```json
{
  "id": "example-source",
  "name": "Example Source",
  "version": "1.0.0",
  "minAppVersion": "0.1.26",
  "main": "index.js",
  "playback": "stream",
  "permissions": {"network": ["api.example.com"]},
  "android": {"version": 1, "supported": true}
}
```

`index.js`：

```js
export async function search({query, kind, offset}) {
  if (kind !== "tracks") return {tracks: [], more: false};
  const response = await fetch(
    `https://api.example.com/search?q=${encodeURIComponent(query)}&offset=${offset}`
  );
  if (!response.ok) throw new Error(`Search failed: ${response.status}`);
  const data = await response.json();
  return {
    tracks: data.items.map(item => ({id: String(item.id), name: item.title})),
    more: Boolean(data.more)
  };
}

export function stream({id, quality}) {
  return {url: `https://api.example.com/audio/${encodeURIComponent(id)}.mp3`, type: "mp3"};
}
```

示例域名是占位符，需要替换为自己的服务接口。通过插件页导入文件夹或 ZIP；ZIP 根目录放置 manifest 和入口文件。`main` 省略时为 `index.js`，使用 `.ts` 入口时由宿主编译 TypeScript。不要依赖 Node.js、DOM 或浏览器全局对象；第三方 JS 依赖应构建到可由宿主加载的入口中。

`id` 是安装和数据目录的标识，发布后应保持稳定。不同仓库使用相同 id 会产生安装冲突；宿主不会自动让一个仓库接管另一个仓库的插件及凭据。

## 原版协议

需要参数的导出函数接收一个参数对象，返回 JSON 可序列化结果或 Promise。未导出即未提供相应能力；宿主的 `Can` 检查表示导出存在，不保证服务端或当前账号一定能执行。普通调用超时为 30 秒，signIn 为 5 分钟；不要在一次调用中等待无限期任务。

| 能力 | 导出示例 |
| --- | --- |
| 账号 | signIn、signOut、account |
| 发现与搜索 | home、browse、search、suggest |
| 内容与收藏 | playlist、album、artist、liked、like、playlists |
| 歌单编辑 | createPlaylist、renamePlaylist、addToPlaylist、removeFromPlaylist |
| 播客、电台、评论 | shows、show、stations、stationNext、comments |
| 播放与歌词 | stream、lyrics、played |
| 远程播放 | remotePlay、remotePause、remoteState 等 |

精确的数据字段以 [音乐模型和 Source 接口](../internal/music/music.go)、[调用参数适配](../internal/plugin/source.go) 为准；完整用法见 [demo-plugin](../examples/demo-plugin/)。

时间统一使用毫秒。曲目不必填写 `source`，宿主按插件 id 补充。`home` 和 `browse` 返回 Browse，其 sections 可包含 tracks、albums、artists、playlists、shows、stations、links 及 morePage；`navigation` 可组合内置页面与插件自定义 browse 页面。

`playback: "stream"` 返回音频地址及类型，由宿主播放；常见类型为 mp3/flac/ogg/wav/m4a/aac，实际编码仍须在目标平台验证。`playback: "remote"` 由插件控制播放并返回状态；数据模型有设备查询接口，但当前界面未提供通用设备选择入口。

业务失败可抛出带 code 的 Error：`signIn`、`setup`、`unavailable`、`unsupported`。普通异常显示错误消息，不要把 Cookie、令牌或带凭据的完整 URL 放进错误文本。

## 宿主 API、设置与权限

- `host.platform` / `host.arch` 使用 Go 名称，如 android/arm64、android/amd64、windows/amd64、darwin/arm64。
- `host.dir` 是插件资源目录，`host.dataDir` 是插件持久数据目录；升级时应把需要保留的数据放在后者。
- `host.setting(key)` 读取字符串设置值；插件可导出 `setSetting({key,value})` 接收运行期间的变更通知。设置支持 text、password、boolean、select；boolean 保存 `"true"` / `"false"`，select 保存选项 value。
- `host.storage.get/set/remove` 保存该插件的 JSON 数据；不要将它当作通用跨设备同步目录。
- `host.language()` / `host.t(text)` 使用插件 locales。
- `host.crypto.md5`、`aesEcbEncrypt` 提供现有通用操作；服务特定签名算法及 SDK 由插件实现。
- `host.openURL`、`signInPrompt`、`waitForRedirect`、`webSignIn` 用于登录。`webSignIn` 维持原版 URL、cookiesOf、until、userAgent 合同，不提供自定义 HTML、预加载脚本或任意页面求值接口。
- `permissions.network` 限定 JS fetch 可访问的域名；`requestHeaders` 可给宿主获取的图片/音频附加请求头，规则见 [实现](../internal/plugin/headers.go)。
- `permissions.process` 指定允许的程序名称或相对路径模式，仍需用户授权。原生进程具有应用权限，不受 JS fetch 域名规则约束；它应自行处理网络、输入和文件边界。

普通 JS 插件可复用同一套代码。增加 Android helper 时遵循 [Android 协议](plugin-android-protocol.md)，无需另写 JS 到原生的通信桥接。

## 发布与更新

仓库根目录保留 plugin.json，在 GitHub 仓库设置 `mygo-music-plugin` topic 以便发现。Release 上传含可运行入口及对应 helper 的 ZIP；不要只上传缺少原生组件的源码压缩包。建议按平台拆包，并同时提供版本、源码/构建方法、许可和 SHA-256 摘要。

平台命名与选择规则见 [Android 协议参考](plugin-android-protocol.md#发布包)。业务 helper 随插件安装更新，无需跟随宿主 APK 发版。进程权限或 Android 映射变更后需要重新授权。

MYTide 安装链接使用 `mytide://install-plugin?repo=owner/repo`；原版 mygo-music 的 URL scheme 不会自动打开 MYTide。开发构建使用 `mytide-dev://`。

## 验收与参考插件

先用本地 ZIP 验证安装、设置、未授权/授权/撤销、异常退出和更新，再验证真实业务。文件路径需是应用可访问的路径；Android `content://` / SAF URI 不等于普通文件路径，也不会因提供 helper 自动获得目录访问权限。

真实 helper 参考为 [WEP-56/mygo-local-lyrics-wep56](https://github.com/WEP-56/mygo-local-lyrics-wep56)（基于 AdkinsHan/mygo-local-lyrics，适配版本 1.1.2，核查提交 `59ff5522884bec6b563a8803d5fff97b2f7e8dfe`）。Go helper 使用标准库完成索引和文件操作，插件提供歌词查询、缓存与 .lrc 写入，并保留已有文件。

2026-12-07 的基准记录确认：API 35/x86_64 上真实 JS → host.spawn → Go helper 的首页、搜索、file:// 音频地址、歌词缓存、写入保护及权限撤销通过。测试使用生成的 WAV 和本地模拟歌词 HTTP 服务；这不是公共服务可用性或真人听感证明。ARM64 已编译，记录尚未包含 ARM64 实机运行结果。[基准结果](https://github.com/WEP-56/mygo-local-lyrics-wep56/blob/59ff5522884bec6b563a8803d5fff97b2f7e8dfe/docs/android-validation.json)提供详细范围，正式 Release 状态请以该仓库为准。

每次发布请记录宿主版本/提交、插件版本、设备 ABI/系统、测试输入与结果。模拟器、ARM64 实机和公共服务验证分别记录，不能互相替代。
