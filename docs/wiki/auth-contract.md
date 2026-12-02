# uscreen ↔ seatkey 授权对接契约

- **对接模式**：`seatkey`（服务端，默认分支 `master`）负责签发 Ed25519 签名信封与席位管理；`uscreen` 通过 `internal/deviceid` 生成稳定设备指纹，由 `internal/license` 做客户端验签与校验。[来源: git log f7b8082, 1a536fd]
- **信封验签规则**：必须对信封中的原始 `payload` 字节（base64 解码后）做 Ed25519 验签，不可重新序列化结构体后再验签。[来源: seatkey/AGENTS.md, docs/seatkey-research.md]
- **设备指纹绑定**：`uscreen` 验签时除了校验签名与过期时间，还必须比对令牌里的 `device_id` 是否匹配本机 `deviceid`，防止授权缓存文件被直接拷到另一台机器使用。[来源: docs/seatkey-research.md]
- **[冲突记录]**：`docs/seatkey-research.md`（2026-11-26，基于 `seatkey` v0.1.0 `c08ce91`）记载当时离线激活不可吊销且并发放号超卖；而 `seatkey` 仓库已演进至 v0.2.0（`cb27d26`），`seatkey/AGENTS.md` 已引入有限期离线令牌与 `GET /v1/revocations` 吊销列表。改动授权相关功能前，**务必只读核对 `/Users/huangke/source2027/seatkey` 的最新实现**。[来源: docs/seatkey-research.md vs seatkey/AGENTS.md]
