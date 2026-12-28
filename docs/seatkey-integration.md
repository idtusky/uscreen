# seatkey 本地测试与 uscreen 接入指南

> 面向 uscreen（以及任何想接入 seatkey 的桌面/移动应用）的实操文档：
> 本地跑起来、验证全流程、接入客户端、取设备 ID、跨平台兼容性。
> seatkey fork 位于 `https://github.com/idtusky/seatkey`，加固分支 `hardening`
>（防超卖事务、限流、登录失败锁定、CSRF、签名吊销清单、离线有效期可配）尚未推送。

---

## 1. 角色与拓扑

```
                        ┌────────────────────────────┐
                        │  seatkeyd（授权服务器）        │
  管理员浏览器 ────────▶ │  :8080 管理台 /v1 API        │
                        │  SQLite 单文件 + Ed25519 密钥  │
                        └────────────┬───────────────┘
                                     │ HTTPS（反代可选）
                    ┌────────────────┴────────────────┐
                    │                                 │
        ┌───────────▼──────────┐          ┌───────────▼──────────┐
        │ kiosk（uscreen 等）    │          │ 售后维护/离线机器       │
        │ 启动: /v1/activate    │          │ 手工拷贝:              │
        │ 周期: /v1/validate    │          │ 激活文件 + 吊销清单      │
        │ 缓存: 签名信封 7 天宽限 │          │ 全程无网络              │
        └──────────────────────┘          └──────────────────────┘
```

- **seatkeyd** = 授权发证机构：签发 Ed25519 签名的激活令牌（`Envelope{payload, signature}`）、
  管理产品/许可/设备、发布签名吊销清单。一个实例可服务任意多台终端。
- **客户端（uscreen）** = 只用服务器公钥验签 + 缓存信封 + 按需联网刷新。离线也能跑。

---

## 2. seatkey 本地运行与验证

### 2.1 运行方式（任选其一）

```bash
# 方式 A：源码直接跑（本仓库）
cd /Users/huangke/source2027/seatkey
go run ./cmd/seatkeyd              # 监听 :8080，数据写 ./seatkey.db

# 方式 B：装到 PATH
go install github.com/Laaaaksh/seatkey/cmd/seatkeyd@latest
seatkeyd

# 方式 C：Docker（数据卷 /data）
docker run -d --name seatkey -p 8080:8080 -v seatkey-data:/data ghcr.io/laaaaksh/seatkey:latest

# 方式 D：交叉编译产物（Release 里已含 linux/darwin/windows × amd64/arm64）
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o seatkeyd ./cmd/seatkeyd
```

环境变量（都可不设）：

| 变量 | 默认 | 说明 |
|---|---|---|
| `SEATKEY_DB_PATH` | `seatkey.db` | SQLite 数据库路径 |
| `SEATKEY_ADDR` | `:8080` | 监听地址 |
| `SEATKEY_COOKIE_SECURE` | `false` | 直接 TLS 时设 `true`；走明文反代保持 `false` |

参考客户端 `democli` 同样可 `go install .../cmd/democli`；其状态目录
`$SEATKEY_DEMO_HOME`（默认 `~/.seatkey-demo`），含 `license.json`、`pubkey.txt`、
`revocations.json`。

### 2.2 手动验证清单

```bash
curl -s http://127.0.0.1:8080/healthz                # 期望: ok
curl -s http://127.0.0.1:8080/v1/pubkey              # 期望: {"public_key":...,"algorithm":"ed25519"}
```

1. 浏览器打开 `http://127.0.0.1:8080` → 首次访问进入 `/setup` 设置管理员密码（无默认口令）。
2. 管理台依次：Products → 新建产品 → 打入许可证（`max_devices` 席位上限）。
3. API 激活：
   ```bash
   curl -s -X POST http://127.0.0.1:8080/v1/activate \
     -H 'Content-Type: application/json' \
     -d '{"license_key":"SEAT-XXXX-...","device_id":"kiosk-001","device_name":"展厅1号"}'
   # 返回 {payload, signature} 签名信封；用 /v1/pubkey 的公钥验签
   ```
4. 占满席位后再激活新设备 → 409 `device_limit_reached`（加固后为事务内计数，并发也不超卖）。
5. 离线激活闭环：`democli offline-request` → 管理台「离线激活」粘贴 → 得签名文件 →
   `democli offline-activate --file activation.json --pubkey <公钥>` → `run`。
   默认有效期 365 天（Settings → Offline activations 可改）。
6. 吊销闭环：释放座位/吊销许可 → `democli pull-revocations` → `run` 被拒
   （`refusing to run: license revoked`）。
7. 登录失败锁定：连续输错 5 次密码 → 该 IP 锁 15 分钟（429），正确密码也进不来。
8. 改密码 → 所有会话立即失效，回到登录页。

### 2.3 一键端到端脚本（本机实测通过）

以下脚本覆盖「建产品 → 发许可 → 激活 → 释放座位 → 拉吊销 → run 被拒 → 重激活 → run 恢复」，
已在本机跑通，可直接复用：

```bash
#!/bin/bash
set -e
cd /Users/huangke/source2027/seatkey
D=$(mktemp -d)
go build -o "$D/seatkeyd" ./cmd/seatkeyd && go build -o "$D/democli" ./cmd/democli
SEATKEY_DB_PATH="$D/sk.db" SEATKEY_ADDR=127.0.0.1:18099 "$D/seatkeyd" > "$D/server.log" 2>&1 &
SRV=$!; trap 'kill $SRV 2>/dev/null || true' EXIT; sleep 1

export SEATKEY_DEMO_HOME="$D/home"; mkdir -p "$SEATKEY_DEMO_HOME"
B=http://127.0.0.1:18099; C="$D/cookies"
csrf() { curl -s -b "$C" "$B$1" | grep -o 'name="csrf_token" value="[a-f0-9]\{32\}"' | grep -o '[a-f0-9]\{32\}' | head -1; }

curl -s -c "$C" -X POST "$B/setup" -d 'password=correct-horse-battery&confirm=correct-horse-battery' -o /dev/null
T=$(csrf /products); curl -s -b "$C" -X POST "$B/products" -d "name=Acme Display&csrf_token=$T" -o /dev/null
PID=$(curl -s -b "$C" "$B/products" | grep -o '/products/[a-f0-9-]*' | head -1 | cut -d/ -f3)
T=$(csrf "/products/$PID")
curl -s -b "$C" -X POST "$B/products/$PID/licenses" -d "customer_name=Showroom&max_devices=2&csrf_token=$T" -o /dev/null
LICID=$(curl -s -b "$C" "$B/products/$PID" | grep -o '/licenses/[a-f0-9-]*' | head -1 | cut -d/ -f3)
KEY=$(curl -s -b "$C" "$B/licenses/$LICID" | grep -o 'SEAT-[0-9A-Z-]*' | head -1)
echo "license: $KEY"

"$D/democli" activate --server "$B" --key "$KEY" --device device-1 --name "Kiosk 1" > /dev/null
"$D/democli" run && echo "run after activate: OK"
T=$(csrf "/licenses/$LICID")
curl -s -b "$C" -X POST "$B/licenses/$LICID/devices/device-1/deactivate" -d "csrf_token=$T" -o /dev/null
"$D/democli" pull-revocations --server "$B"
"$D/democli" run && echo "E2E-FAIL: should be revoked" || echo "run after revoke: refused (correct)"
"$D/democli" activate --server "$B" --key "$KEY" --device device-1 --name "Kiosk 1" > /dev/null
"$D/democli" run && echo "run after re-activate: OK (fresh token survives)"
echo "E2E-PASS"
```

> 管理台表单带 CSRF token，脚本里 `csrf()` 从页面提取；`/v1/*` API 不需要。

---

## 3. uscreen 接入 seatkey（已落地）

### 3.1 已实现的组件

| 组件 | 作用 |
|---|---|
| `internal/license` | 验证核心：Envelope/Token、`EnsureValid`、吊销清单 `CheckRevocations`、在线激活/续期、缓存与回滚保护 |
| `cmd/license` | 离线签发 CLI：`keygen` / `request` / `issue` / `verify` / `revoke` |
| `cmd/deviceid` | 打印本机 `device_id`（第 4 节） |
| `main.go` | 启动校验接入、`Licensing.Status()` 绑定、`LicenseStatus` 事件 |
| `docs/seatkey-integration.md` | 本文档 |

格式与 seatkey **字节级互通**：`Envelope{payload, signature}`，Ed25519 签名覆盖 payload
原始字节（无 JSON canonicalization）。验证端只依赖 `crypto/ed25519` + base64，不依赖
seatkey 仓库或任何第三方包。

### 3.2 配置（环境变量）

| 变量 | 必填 | 说明 |
|---|---|---|
| `USCREEN_LICENSE_PUBKEY` | 否* | 服务端/签发方公钥（base64，`keys/public.pub` 的内容）；配置后才启用授权校验 |
| `USCREEN_LICENSE_KEY` | 否 | 许可证号；设置后与令牌内的 license_key 对账 |
| `USCREEN_LICENSE_SERVER` | 否 | seatkeyd 地址（在线模式）；与 `ACTIVATION` 二选一 |
| `USCREEN_LICENSE_ACTIVATION` | 否 | 预置离线激活文件路径（离线模式） |
| `USCREEN_LICENSE_DIR` | 否 | 缓存目录（默认 exe 同目录 `.uscreen-license`） |

*未配置公钥时：不校验授权、直接运行（打包产物同样如此，启动日志打印 `license: no public key configured; running unlicensed`）。配置公钥后，缺少可用激活源或任一校验失败都会拒绝启动。

启动校验顺序（`internal/license.EnsureValid`，与 seatkey 语义一致）：

```
1. 有预置激活文件且无缓存 → 先载入并缓存
2. 在线（配置了 SERVER）→ validate，失败再 activate；成功则刷新吊销清单
   两者都失败 → 静默降级用本地缓存（缓存也没有才报错）
3. 验签（公钥）
4. license_key / device_id 与配置对账
5. valid_until 过期检查（在线 7 天宽限 / 离线 365 天窗口）
6. 吊销清单校验：本地文件（在线成功时已刷新）→ revoked_at > issued_at 命中则拒绝
```

### 3.3 离线激活：对接 seatkey 管理台的「Offline activation」面板

管理台的流程（截图中的界面）是：

1. 客户机生成请求 JSON：

   ```bash
   cd /path/to/uscreen
   go run ./cmd/license request --key SEAT-XXXX-XXXX-XXXX-XXXX --name "展厅1号"
   # {"device_id":"<本机指纹>","device_name":"展厅1号","license_key":"SEAT-..."}
   ```

2. 管理员打开 seatkey 管理台 → 许可证详情页 → **Offline activation** 面板 →
   粘贴上面的 JSON → 「Generate signed activation file」。
3. 把生成的文件拷到 kiosk（如 `activation.json`），然后：

   ```bash
   USCREEN_LICENSE_PUBKEY=<管理台 Settings 里的公钥> \
   USCREEN_LICENSE_KEY=SEAT-XXXX-XXXX-XXXX-XXXX \
   USCREEN_LICENSE_ACTIVATION=/path/to/activation.json \
     ./uscreen
   ```

   或把文件放到可执行文件旁的 `resources/activation.json`，启动时自动发现。

> 注意：管理台文案里的 "use forever" 是旧文案。离线令牌现在的有效期由签发时的
> `valid_until` 决定（seatkey 默认 365 天，Settings 可配；uscreen 自签 CLI 用 `--days`），
> 到期后需换发新文件。吊销通过签名的吊销清单生效（见 3.4）。

### 3.4 吊销清单

- 在线模式：启动时自动 `GET /v1/revocations`，验签后缓存（拒绝回滚到更旧的清单）。
- 离线模式：管理员把管理台导出的 `revocations.json` 放到缓存目录
  （`USCREEN_LICENSE_DIR`，默认 exe 旁 `.uscreen-license/revocations.json`）。
- 判定：`revoked_at > token.issued_at` 且命中 license（`*`）或 device → 拒绝启动；
  释放席位后重新激活的新令牌（issued_at 更晚）不受旧吊销影响。

### 3.5 纯离线自签（不部署 seatkey 服务器）

```bash
cd /Users/huangke/source2027/uscreen
go run ./cmd/license keygen                        # keys/private.seed（已 gitignore）+ keys/public.pub
go run ./cmd/license issue \
  --key SEAT-DEMO-0000-0001 --customer "Acme" --days 365 --out activation.json
go run ./cmd/license verify --file activation.json # 自检
go run ./cmd/license revoke --key SEAT-DEMO-0000-0001 --device <id> \
  --out revocations.json                            # 需要时吊销
```

部署时只需把 `USCREEN_LICENSE_PUBKEY`（`keys/public.pub` 内容）与
`activation.json` 一起带上；私钥 `keys/private.seed` 只留在签发机器上，永远不要提交。

### 3.6 状态呈现

`main.go` 已绑定 `Licensing.Status()`（返回 license_key、product、device_id、offline、
issued_at、valid_until、seats_max、seats_used）与 `LicenseStatus` 事件；前端可据此显示
「已授权 / 席位 / 到期日」徽标，无需额外接口。

## 4. 设备 ID：跨平台获取

### 4.1 seatkey 的约定

`device_id` 由客户端自选，只需满足：**同设备每次返回相同值**（幂等）、≤128 字符。
seatkey 不规定算法（见 `internal/web/api.go` 注释）。要求稳定 + 难伪造 + 通常无权限门槛。

### 4.2 各平台来源与 Go 实现（无 cgo）

统一思路：取平台硬件标识 → SHA-256 → 前 32 位 hex（隐藏原始 UUID，长度固定）。

```go
// internal/license/deviceid/deviceid.go（示意）
package deviceid

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Machine 返回当前设备的稳定 ID（跨重启、跨进程）。
func Machine() string {
	var raw string
	switch runtime.GOOS {
	case "windows":
		raw = windowsMachineGUID()
	case "darwin":
		raw = macIOPlatformUUID()
	case "linux":
		raw = linuxMachineID()
	case "android":
		raw = androidID() // 原生模块提供，见下
	case "js":
		raw = webLocalID() // 浏览器/wasm，弱，见下
	default:
		raw = hostnameFallback()
	}
	sum := sha256.Sum256([]byte("uscreen:" + raw))
	return hex.EncodeToString(sum[:16]) // 32 位 hex，<=128 字符约束内
}
```

各平台取值：

| 平台 | 来源 | 命令/API | 可用性 |
|---|---|---|---|
| **Windows** | 注册表 `HKLM\SOFTWARE\Microsoft\Cryptography\MachineGuid` | `reg query "HKLM\\SOFTWARE\\Microsoft\\Cryptography" /v MachineGuid`（或 `golang.org/x/sys/windows/registry`） | Win 2000+ 全线 |
| **macOS** | `IOPlatformUUID`（IOKit） | `ioreg -rd1 -c IOPlatformExpertDevice` 解析 | macOS 10.x+，重装系统/换机才变 |
| **Linux** | `/etc/machine-id`（systemd）；回退 `/var/lib/dbus/machine-id` | 直接读文件 | 主流发行版（Debian/Ubuntu/RHEL/Fedora）默认存在；容器内可能为空需回退 |
| **Android** | `Settings.Secure.ANDROID_ID` | 需原生模块（MyGo native module，Kotlin 侧取）经 `mygo.Native` 回传 | API 8+；重刷机重置 |
| **iOS** | `identifierForVendor` | 同上（Swift 侧） | 重装本厂 app 不变，重刷机可能变 |
| **Web/wasm** | `localStorage` 生成的 UUID | 前端 JS | 换浏览器/清缓存即变——只适合演示，正式 kiosk 不用 |

Windows 解析示例（`exec.Command("reg", "query", ...)` 输出含 `MachineGuid    REG_SZ    xxxxxxxx-xxxx-...`，
用正则取 UUID 段即可）；macOS 同理解析 `"IOPlatformUUID" = "xxxx"`。
Linux 直接 `os.ReadFile("/etc/machine-id")`，`strings.TrimSpace`。

### 4.3 现成的命令：`cmd/deviceid`（已落地）

uscreen 仓库已经把这个指纹做成可执行命令，不需要你记 Go 代码。

**构建与运行**

```bash
cd /Users/huangke/source2027/uscreen

go run ./cmd/deviceid          # 默认输出：32 位小写 hex 的 device_id（裸值，便于脚本/配置文件直接消费）
go run ./cmd/deviceid -raw     # 输出原始平台指纹：MachineGuid / IOPlatformUUID / machine-id

go run ./cmd/deviceid -h       # 查看参数说明

# 编出各平台可执行文件，分发到每台 kiosk 直接运行
GOOS=windows go build -o deviceid.exe ./cmd/deviceid
GOOS=linux   go build -o deviceid    ./cmd/deviceid
```

**各平台示例输出**

```text
# macOS（本机实测，2019+ Intel / Apple Silicon 行为一致；raw 是 IOKit 的 IOPlatformUUID）
$ deviceid
2330a9d842c7a44e913179e0b448d557
$ deviceid -raw
3B342241-D6A6-5EE3-AA68-2E6E36BDCE3B

# Windows（示例值：默认输出为同一格式的 32 位 hex；raw 是注册表 MachineGuid，
# 形如 12345678-9abc-def0-1234-56789abcdef0，不带花括号）
$ deviceid.exe
1a2b3c4d5e6f708192a3b4c5d6e7f8090   # 示例：以实际机器输出为准
$ deviceid.exe -raw
12345678-9abc-def0-1234-56789abcdef0   # 示例：真实值随机器而异

# Linux（示例值：raw 是 /etc/machine-id 的 32 位内容；回退 /var/lib/dbus/machine-id）
$ ./deviceid
0f1e2d3c4b5a69788796a5b4c3d2e1f0   # 示例：以实际机器输出为准
$ ./deviceid -raw
0f1e2d3c4b5a69788796a5b4c3d2e1f0   # systemd 发行版通常正等于默认输出
```

> Windows / Linux 的输出按机器而异，上面的值只展示格式与长度（32 位 hex），
> 请以目标机器上运行的实际输出为准。macOS 输出为本开发机实测值。

**用途**：把输出的 32 位 hex 填进部署机 `license.json` 的 `device_id`（或发给管理员在
seatkey 管理台「激活设备」列表核对：`democli activate --device <该值>` 后，管理台设备
行的 Device ID 即与它一致）。同机多次运行/重启结果不变；换主板或重装系统会变，需重新激活。

实现位于 `internal/deviceid`（纯 Go 无 cgo，桌面三平台开箱即用；Android/iOS/Web 按
4.2 表需原生模块/前端，当前版本在那些平台返回空并带注释警示，不能直接用）。

### 4.4 注意事项

- **改动即重新激活**：换主板/重装系统/清空 machine-id 会让 ID 变化，需管理员给该终端
  重新激活（释放旧席位或发新许可）。kiosk 部署后不要轻易重装系统。
- **不要**拿 `hostname`/MAC 地址做唯一来源（hostname 会重复、MAC 可改且新系统
  读取需要权限）。
- 服务端认证之锚是 **license key + 设备指纹 + 签名**：指纹只是凭证的一部分，
  防的是「同厅多台复制同一文件」，不是防逆向/改机（那是 DRM 范畴，超出本方案）。

---

## 5. 兼容性矩阵

### 5.1 seatkeyd（授权服务器）

| 维度 | 支持 | 说明 |
|---|---|---|
| 平台 | Linux / macOS / Windows（amd64+arm64） | `CGO_ENABLED=0` 纯静态，release/goreleaser 已配 windows |
| 部署形态 | 裸机二进制 / Docker（distroless，`/data` 卷） | SQLite 单文件，备份就是拷文件 |
| Go 版本 | go.mod `go 1.26.5` | 低版本需自行升级工具链 |
| 多实例 | 单进程单库（有意的边界） | 高可用前挂反代做健康检查，多写场景另行设计 |

### 5.2 uscreen 客户端

| 维度 | 支持 | 说明 |
|---|---|---|
| 桌面 | macOS（arm64，用户要求） / Windows (amd64+arm64) / Linux (amd64+arm64) | MyGo：WKWebView / WebView2 / WebKitGTK |
| 移动 | Android（Release 已出 apk/aab）、iOS（模板支持） | 设备指纹走原生模块 |
| Web/wasm | 支持但指纹弱 | 只建议演示 |
| 验证代码 | 纯 Go 标准库（ed25519）+ TS 验证器（阶段一） | 无 cgo、无第三方依赖需求 |
| 系统版本 | 跟随各 OS webview 支持面 | WindowOptions / dev server 已知坑见 MYGO-DOCS.md |

> 兼容性要点：**授权逻辑（验签/吊销）与系统 WebView 完全解耦**——
> WebView 只负责渲染；验签走 Go 侧。因此 uscreen 在哪个平台跑，授权校验
> 行为一致，不会因 WebView 版本差异而放行/拒绝不同。

---

## 6. 上线检查单

- [ ] seatkeyd 部署在稳定域名 + HTTPS（`SEATKEY_COOKIE_SECURE=true`；或反代 TLS）
- [ ] 数据库定期备份（停机拷 `seatkey.db` 或 SQLite backup）
- [ ] 每台 kiosk 的 `license.json`（`server`/`license_key`/`device_id`）按客户生成，
      设备指纹与部署机一致；席位数 ≥ 终端数
- [ ] 离线 kiosk：分发改吊销文件 + 离线激活文件；`revocations.json` 随更新包刷新
- [ ] 到期提醒（UI 徽标 + ticker 滚动）已接通
- [ ] Release 流程验证过「新设备激活 → 席位占满拒绝 → 释放 → 再激活」全链路
- [ ] 应急预案：seatkeyd 挂了不影响已授权 kiosk（缓存信封 7 天+离线窗口 365 天）

## 7. 待办 / 后续

- [ ] uscreen `internal/license` 接入代码落地（第 3 节骨架）
- [ ] 阶段一自研授权规范 v1 = 本吊销清单格式 + Token 字段，Go/TS 双实现
- [ ] 离线 kiosk 的吊销文件「远程弱通知」（如管理台一键生成增量包，微信/邮件下发）
- [ ] `hardening` 分支合回并推送 `idtusky/seatkey`（当前 3 笔加固未推送）