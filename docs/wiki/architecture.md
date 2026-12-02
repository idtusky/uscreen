# uscreen 架构与 MyGo 框架约束

- **形态**：企业信息数字展厅 / 信息发布大屏桌面端（全屏、无边框、深色科技风），前端 Vite 8 + TypeScript，后端 Go 1.27+（MyGo 0.10）。[来源: README.md, package.json]
- **默认分支**：**`main`**。[来源: git origin/HEAD]
- **验证命令**：`bun run typecheck`（`tsc --noEmit`）、`bun run build:web`（`tsc --noEmit && vite build`）、`go test ./...`。[来源: package.json]

## 模块概览
- `main.go`：桌面窗口、生命周期与事件推送入口（后端每秒推送 `Pulse` 事件）。[来源: README.md]
- `src/` 与 `index.html`：大屏交互视图（粒子背景、五大领域光球、详情页图片/视频切换、底部滚动新闻条）。[来源: README.md]
- `internal/deviceid`、`cmd/deviceid`：跨平台设备指纹模块（输出 `seatkey` 的 `device_id`）。[来源: git log f7b8082]
- `internal/license`、`cmd/license`：客户端许可证校验与离线签发 CLI。[来源: git log 1a536fd]

## MyGo 0.10 已知踩坑（修改前端/窗口必看）
1. **`WindowOptions.URL` 必须显式设置**（如 `"/"`），否则窗口只显示背景色。[来源: MYGO-DOCS.md]
2. **Vite 必须监听 IPv4**：`vite.config.ts` 用 `127.0.0.1`，`mygo.config.ts` 的 `devUrl` 用 `http://127.0.0.1:5173`；WKWebView 会把 `localhost` 解析到 IPv4，而 Vite 8 默认可能监听 `::1` 导致黑屏。[来源: MYGO-DOCS.md]
3. **macOS `Frameless + FullScreen`**：得到的是铺满工作区窗口（菜单栏仍可见），非独立 Space 原生全屏。[来源: MYGO-DOCS.md]
4. **打包环境判断**：在 macOS `.app` 中 `App.IsPackaged()` 恒为 true，区分开发/生产环境必须用 `mygo.IsDev()`。[来源: MYGO-DOCS.md]
5. **文档查询**：MyGo API 不要在框架源码里乱猜，查 `MYGO-DOCS.md` 索引或本机 `/Users/huangke/source2027/mygo/docs-zh`。[来源: MYGO-DOCS.md]
