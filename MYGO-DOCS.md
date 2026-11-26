# MyGo 文档索引（uscreen 参考）

官方文档只在这里找，不要在框架源码里猜 API。

- **中文文档**：https://mygo.run/zh/docs
- **English**：https://mygo.run/docs
- **文档源（Markdown）**：https://github.com/egoist/mygo/tree/main/docs-zh
- **Go API**：`go doc -all github.com/egoist/mygo`
- 本机 checkout 的文档：`/Users/huangke/source2027/mygo/docs-zh`

## 常用页面

| 主题 | 链接 |
|---|---|
| 快速开始、模板与目录结构 | https://mygo.run/zh/docs/getting-started |
| 窗口（FullScreen、Frameless、Panel、页面选项） | https://mygo.run/zh/docs/windows |
| 应用生命周期、单实例、开机自启 | https://mygo.run/zh/docs/app |
| 菜单与托盘 | https://mygo.run/zh/docs/menus |
| 前端（devUrl、资源、自定义标题栏） | https://mygo.run/zh/docs/frontend |
| 前端调用 Go（Bind/Event/Channel/TS 客户端） | https://mygo.run/zh/docs/bindings |
| 构建、签名、公证、安装包 | https://mygo.run/zh/docs/distribution |
| 自动更新（`mygo keygen`、增量更新） | https://mygo.run/zh/docs/updates |
| CLI 命令与参数 | https://mygo.run/zh/docs/cli |
| `mygo.config.ts` / `mygo.json` | https://mygo.run/zh/docs/configuration |
| 插件与官方插件 | https://mygo.run/zh/docs/plugins |
| 原生 UI（`ui` 包） | https://mygo.run/zh/docs/ui |
| 原生模块（Swift/Kotlin/Rust/Zig） | https://mygo.run/zh/docs/native-modules |
| 架构（平台实现差异） | https://mygo.run/zh/docs/architecture |
| iOS / Android | https://mygo.run/zh/docs/mobile |

## 本项目踩过的坑

1. **`WindowOptions.URL` 必须设置**（例如 `URL: "/"`）。漏掉时窗口只显示 `BackgroundColor`，`Page().URL()` 为空。
2. **Vite 必须监听 IPv4**：`server.host: "127.0.0.1"`，`mygo.config.ts` 的 `devUrl` 用 `http://127.0.0.1:5173`。WKWebView 把 `localhost` 解析为 `127.0.0.1`，而 Vite 8 可能只监听 `::1`，应用会一直白屏/黑屏。
3. macOS 上 `Frameless: true` + `FullScreen: true` 得到的是铺满工作区的窗口（菜单栏仍可见），不是带独立 Space 的原生全屏。真正的 kiosk 裸屏要在部署机隐藏菜单栏/Dock，或改用 `Frameless: false` 走原生全屏。
4. 调试页面：开发构建里右键页面可选 **Inspect Element**，或代码里 `win.Page().OpenDevTools()`。
5. `mygo.App.IsPackaged()` 在 macOS 的 `.app` 里恒为 true，不能用来判断开发环境；用 `mygo.IsDev()`。
6. 应用始终是独立 Go module；需要改框架时用 `go.mod` 的 `replace` 指向 fork，不要把应用建在框架仓库里。

## 分发与授权

- 平台签名 / 公证 / 安装包：`bun run build`，见「构建与分发」。
- 自动更新：`mygo keygen` 生成 Ed25519 密钥，配置 `updates.publicKey` 与发布位置，见「自动更新」。
- 应用级 License（按设备授权）框架不提供：在自己的 Go 代码里实现（Ed25519 签名的 license 文件 + 机器码绑定 + 启动校验）。
