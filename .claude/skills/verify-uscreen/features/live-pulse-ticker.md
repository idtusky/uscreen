# Pulse live data and news ticker

The home screen's header shows a live clock and date plus an online-terminal counter; the footer shows cumulative visits and a sync rate; a ticker along the bottom scrolls the latest news. In the browser preview these numbers come from the page's local `previewPulse()` timer; in the desktop app they come from the Go `PulseTick` event.

## Sub-features

- `pulse-clock-date` — `#clock` shows local `HH:MM:SS` and `#date` shows `YYYY年MM月DD日 · 星期X`; both tick once a second.
- `pulse-online` — `#online` shows the online terminal count, formatted with zh-CN thousands separators.
- `pulse-visits` — `#visits` grows about 1.6 per second from 38214.
- `pulse-sync` — `#sync` shows a percentage with two decimals (`99.9x%`).
- `news-ticker` — `#ticker-text` contains the five news lines joined by `　·　`, repeated.
- `overview-headline` — `#title` is `启航 · 五大业务领域` and `#subtitle` is the overview subtitle.
- `pulse-desktop-boundary` — in the desktop app `Showcase.Now()` paints the first values and `PulseTick` pushes one every second; the browser preview substitutes the same-shaped synthesized values.

## How to get to it (user POV)

- The header clock, date and 在线终端 counter are on the home screen (top right).
- 累计访问 and 数据同步 are at the bottom right; 最新动态 is the ticker at the bottom left.
- Open a detail dialog and the overlay covers all of it; close the dialog to see them again.

## Driving it with verify.mjs

Preconditions:

- `doctor` is OK; `USCREEN_VERIFY_ID` is exported; `$V` is the helper as in the parent skill.
- Home screen with the detail closed: `probe` shows `overlay.hidden: true`. Turn the auto tour off with `$V key a` if you want a still screenshot.

- **Read the snapshot.** Run `$V probe`. Expect `headline: "启航 · 五大业务领域"`, `subheadline: "构建贯通协同、执行有力的现代企业体系"`, and `metrics` with `clock` matching `^\d{2}:\d{2}:\d{2}$`, `date` containing `年` and `星期`, `online` like `1,225` (digits with commas), `visits` like `38,308`, `sync` like `99.92%`.
- **Clock ticks.** Capture and wait in one shell line: `c=$($V eval --js 'document.querySelector("#clock").textContent'); $V wait --js "document.querySelector('#clock').textContent !== '$c'" --timeout 3000`. The wait command exiting 0 proves the clock changed within 3 s.
- **Visits grow.** Capture the number `a=$($V eval --js 'Number(document.querySelector("#visits").textContent.replaceAll(",", ""))')` then `$V wait --js "Number(document.querySelector('#visits').textContent.replaceAll(',', '')) > $a" --timeout 5000`. A later `$V eval` of the same number is larger.
- **Online / sync format.** Run `$V eval --js 'document.querySelector("#online").textContent'` and `$V eval --js 'document.querySelector("#sync").textContent'`. Online is numeric with commas; sync ends in `%` with two decimals. These two oscillate rather than increase, so assert shape and a change, not monotonic growth.
- **Ticker contents.** Run `$V eval --js 'document.querySelector("#ticker-text").textContent.includes("智能制造产线完成第 1000 万件产品下线")'` and repeat for the other four lines: 集团数字展厅正式启用，五大业务领域全景呈现 / 绿色能源装机容量同比增长 28% / 全球贸易网络覆盖 60 个国家和地区 / 创新研发投入强度连续三年保持两位数增长. Every answer is `true`. `probe.tickerLength` is 220 and the string ends with the separator `　·　`.
- **Ticker moves.** It scrolls by CSS animation; take two screenshots a second apart if you want to show it, or just record the text. There is no JS position to assert.
- **Proof.** Save `$V probe > .verify/evidence/$USCREEN_VERIFY_ID/live-pulse-ticker/home.json` and `$V shot --out .../home.png` (with the headline, clock, counters and ticker visible), plus the `wait` outputs in the evidence directory.

## Gotchas

- The browser preview's Pulse is synthesized in the page by `previewPulse()` in `src/web-preview.ts` (once a second, `if (!document.hidden)`). It stands in for the Go boundary: the desktop app paints `Showcase.Now()` once and then `events.pulse.on(paintPulse)` receives the `PulseTick` event that `main.go` emits every second. A green preview proof does not prove those Go handlers.
- The preview timer skips painting while `document.hidden` is true. A background tab looks frozen. The helper activates its own tab before every action and probe.
- `Intl.NumberFormat("zh-CN")` adds commas: `1,225`, `38,308`. Parse with `replaceAll(",", "")` before comparing numbers; do not string-compare against the Go-side value.
- The preview's online value is rounded with `Math.round` and the Go one is truncated with `int(...)`; the two surfaces are close but not identical. Do not use cross-surface equality as an assertion.
- Online oscillates with two sine terms (roughly 1194..1326), sync oscillates near 99.91..99.95; visits starts at 38214 and grows 1.6 per second floored. Assert the clock changes and visits increase; do not demand online or sync monotonicity.
- The clock is local time; assert format and change, never an absolute value. A run crossing midnight also changes the date.
- The ticker is `news.join("　·　")` repeated twice plus a trailing separator (220 chars for the shipped five lines). Assert with `includes`, not equality. The separators are full-width spaces around a middle dot (`　·　`).
- All of these nodes stay in the DOM while a detail is open, but the overlay covers the screen; assert on the home screen. Screenshot proofs should be taken with the detail closed.
- In the desktop app the same values drive the page through the `pulse` event; if you change the `Pulse` type or `makePulse`, update the preview copy in `src/web-preview.ts` too or the surfaces diverge.
