# 项目决策记录

## 2026-12-01 · 详情页视频支持带声音自动播放

- **决策**：窗口创建时在 `mygo.NewWindow` 中配置 `Page: mygo.PageOptions{Autoplay: mygo.AutoplayAllow}`，页面内 `<video>` 不加 `muted`。详情页视频循环播放且带声音自动播放，无需用户先点播放。
- **背景**：uscreen Issue #1 要求视频自动循环播放。浏览器/WebView 默认自动播放策略会拦截带声音的自动播放；曾尝试给 `<video>` 加 `muted` 规避，但演示视频会被默认静音，经 Pi 审查指出为规格偏离后移除。
- **结论**：kiosk 全屏展厅场景下允许有声自动播放是预期行为，由窗口级 Autoplay 策略放行，前端保持标准 `<video>` 标签。
- **来源**：本人拍板（交付拍板卡片备注），2026-12-01。

## 2026-11-26 · 采用独立 fork 的 Seatkey 作为授权底座

- **决策**：不引入外部第三方授权 SaaS，本地客户端基于 Ed25519 信封实现校验（见 `internal/deviceid`、`internal/license`）。
- **来源**：`docs/seatkey-research.md`，提交 `1a536fd`。
