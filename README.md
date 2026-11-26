# uscreen

> 企业信息数字展厅 / 信息发布大屏。全屏、无边框、深色科技风，触摸交互展示业务领域，支持图片与视频。

[![CI](https://github.com/idtusky/uscreen/actions/workflows/ci.yml/badge.svg)](https://github.com/idtusky/uscreen/actions/workflows/ci.yml)
[![Release](https://github.com/idtusky/uscreen/actions/workflows/release.yml/badge.svg)](https://github.com/idtusky/uscreen/actions/workflows/release.yml)

![preview](docs/preview.jpg)

## 功能

- **大屏形态**：全屏 + Frameless 窗口，深蓝科技风，Canvas 粒子网络 + 极光 + 扫描线背景
- **五大领域光球**：沿椭圆光环排列，悬停发光、自动 attract 轮播提示，点击打开详情
- **详情页**：图片切换（缩略图 / 左右箭头）+ HTML5 视频播放，图片与视频标签页切换
- **实时数据**：Go 后端每秒推送 `Pulse` 事件，驱动时钟、在线终端、累计访问、同步率
- **滚动新闻条**：底部最新动态跑马灯
- **退出**：连按两次 `Esc`（防误触），或 `Cmd+Q` / 关闭窗口

## 技术栈

- [MyGo](https://mygo.run/zh/docs) 0.10——Go 桌面应用框架，窗口使用系统 WebView（WKWebView / WebView2 / WebKitGTK）
- Go 1.27+，前端 Vite 8 + TypeScript
- 前端通过 MyGo 生成的类型化 TypeScript 客户端调用 Go（`src/mygo.ts`）

## 开发

```sh
bun install
bun run dev        # 热重载开发（会打开桌面窗口）
```

> 注意：Vite 必须监听 IPv4（`vite.config.ts` 里的 `server.host: "127.0.0.1"`），
> 且 `mygo.config.ts` 的 `devUrl` 使用 `http://127.0.0.1:5173`。
> WKWebView 会把 `localhost` 解析为 `127.0.0.1`，而 Vite 默认可能只监听 `::1`。

## 构建

```sh
bun run build                                   # 当前平台
bun run build -- -platform darwin/arm64         # macOS（Apple Silicon，.dmg）
bun run build -- -platform windows/amd64        # Windows 安装器（.exe）
bun run build -- -platform linux/amd64          # Linux 归档、deb、rpm
bun run build -- -platform android              # Android APK/AAB（需要 SDK + NDK）
```

产物在 `build/<os>-<arch>/`。

## 发布

推送标签即可触发 [Release 工作流](.github/workflows/release.yml)：

```sh
git tag v0.1.0
git push origin v0.1.0
```

工作流会：

1. 创建一个草稿 Release；
2. 在 macOS runner 上构建 **macOS Apple Silicon 版 .dmg**；
3. 在 Ubuntu runner 上构建 **Windows amd64/arm64 安装器**（需 NSIS）；
4. 在 Ubuntu runner 上构建 **Linux amd64/arm64** 归档与安装包；
5. 在 Ubuntu runner 上用 **Android SDK + NDK** 构建 **Android APK/AAB**（未配置 `android.keystore`，使用调试签名）；
6. 把所有产物上传到草稿 Release，检查后手动发布。

### 签名（正式分发前）

没有证书时构建仍然可用，但：

- **macOS**：应用是 ad hoc 签名，其他 Mac 上会被 Gatekeeper 拦截。需要 Apple Developer ID 证书 + 公证（见[文档](https://mygo.run/zh/docs/github-actions)）。
- **Windows**：未签名，SmartScreen 会警告。需要代码签名证书（`osslsigncode` / `.pfx`）。

签名证书和密钥**不要**提交到仓库，放在 GitHub Actions secrets 里。
`mygo.config.ts` 里预留了 `updates` 配置的位置，配置自动更新后需要 `MYGO_UPDATER_PRIVATE_KEY`。

### Android

技术上可以构建 Android 应用：`mygo build -platform android` 会产出
`dist/android/uscreen-<version>.apk` 和 `.aab`，沿用同一套 Go + Web 前端代码。

需要 Android SDK、NDK 和 JDK 17+，Release 工作流已经包含 Android 构建（产物是 `build/android/` 下的 `uscreen-<version>.apk` 和 `.aab`）。
没有配置 `android.keystore` 时使用调试签名（Google Play 不接受调试签名），正式上架前在 `mygo.config.ts` 配置签名密钥。

## 目录

```
main.go                 窗口、五大领域数据、Pulse 实时事件
src/main.ts             光球、详情弹层、图片/视频、键盘交互
src/background.ts       Canvas 粒子背景
src/style.css           全部视觉样式
public/media/           演示图片（SVG）与视频（showcase.mp4）
mygo.config.ts          应用名、标识符、版本、构建配置
MYGO-DOCS.md            MyGo 官方文档索引与踩坑记录
```

## 替换素材

- 图片：替换 `public/media/d1-1.svg` … `d5-2.svg`（或改成 PNG/JPG 并同步修改 `main.go` 中的路径）
- 视频：替换 `public/media/showcase.mp4`
- 文案与领域：修改 `main.go` 里的 `Showcase.Domains`
