# Domain orb navigation

The home screen presents five business domains as glass orbs around a central 05 matrix. Exactly one orb is active; arrow keys, hover and focus move the selection, the auto tour advances it on a timer, and clicking an orb (or pressing Enter on it) opens that domain.

## Sub-features

- `orbs-render` — five orb buttons render with the domain title, tag and English name.
- `orb-select-arrows` — ArrowRight / ArrowLeft move the active orb one step and wrap around both ends.
- `orb-select-pointer` — hovering an orb with the mouse makes it active without opening it.
- `orb-open` — clicking an orb, or activating the focused orb with Enter, opens its detail dialog.
- `tour-auto` — auto tour is on by default, advances the active orb every 4200 ms and stops while a detail is open.
- `tour-toggle` — A or the 自动巡展 button switch between auto tour and manual exploration.
- `tour-idle-resume` — hover, focus or pointerdown pauses the tour for 14000 ms; it then resumes if still enabled.

## How to get to it (user POV)

- Load `http://127.0.0.1:5173/` (the only page; there is no path routing).
- Press ← or → on the home screen.
- Hover, focus with Tab, tap or click one of the five orbs: 智能制造, 绿色能源, 数字服务, 全球贸易, 创新研发.
- Press A, or choose 自动巡展 in the top-right toolbar.

## Driving it with verify.mjs

Preconditions:

- `doctor` exits 0 and `probe` shows `overlay.hidden: true` (home screen, no dialog).
- `USCREEN_VERIFY_ID` is exported and `$V="node .claude/skills/verify-uscreen/scripts/verify.mjs"` as in the parent skill.
- For any assertion about a specific `activeIndex`, stop the tour first: by default it changes the index every 4200 ms.

- **Baseline.** Run `$V probe`. Expect `orbs.length === 5` with `title` 智能制造, 绿色能源, 数字服务, 全球贸易, 创新研发, exactly one with `active: true`, `overlay.hidden === true` and `activeIndex` one of `01`..`05`.
- **Stop the tour.** Run `$V key a`. `after.toast` is `已切换为手动探索`; the next `$V probe` shows `tour.pressed: "false"` and the active index no longer moves by itself. Record the index now, for example `activeIndex: "01"`.
- **Step right.** Run `$V key ArrowRight`. `after.activeIndex` is the next index (01 → 02), `after.coreActive` is that domain's title (02 → 绿色能源) and `after.activeElement.ariaLabel` is `<title>，<tag>，查看详情`. The following `probe` shows the matching orb with `active: true`.
- **Wrap around.** From index 01 run `$V key ArrowLeft`. `after.activeIndex` is `05` and `after.coreActive` is 创新研发.
- **Pointer hover.** Run `$V hover '#orbs .orb-item[aria-label^="创新研发"]'`. Expect `after.activeIndex: "05"`, `after.coreActive: "创新研发"` and `after.overlayOpen: false` (hover does not open the dialog).
- **Open by click.** Run `$V click '#orbs .orb-item[aria-label^="绿色能源"]'`. Expect `after.overlayOpen: true`, `after.detailTitle: "绿色能源"` and `after.activeIndex: "02"`. Capture `$V shot --out .verify/evidence/$USCREEN_VERIFY_ID/domain-orb-navigation/open.png` and `$V snapshot --out .verify/evidence/$USCREEN_VERIFY_ID/domain-orb-navigation/open.aria.txt`; the accessibility tree contains a `dialog` whose name is the domain title.
- **Open by Enter.** From the home screen with focus on the page body run `$V key Enter`. The active domain's detail opens (`after.overlayOpen: true`). After ←/→ the orb button has focus, so Enter activates that button and opens the same domain.
- **Proof.** Save before and after probes with `>` under `.verify/evidence/$USCREEN_VERIFY_ID/domain-orb-navigation/`. The screenshot must show the active index / `#core-active` name, and for the open state the dialog with `#d-title`.

## Gotchas

- Auto tour advances every 4200 ms and starts on the first page load. A probe taken seconds apart can legitimately show a different activeIndex.
- After ←/→ the code focuses the orb button. Do not assert `document.activeElement` is `BODY`; expect `activeElement.ariaLabel` to be the orb label.
- Hovering an orb changes the active state but does not move keyboard focus. If another orb button still has focus (for example after ←/→), pressing Enter activates that focused button and opens that domain, not the hovered one. Move focus with ←/→ or click the orb you mean.
- Any hover, focus or pointerdown pauses the tour for 14000 ms and then it resumes if tour is still enabled. Turn the tour off with A for a long proof.
- Turning the tour on with A also calls `setActive(activeIndex + 1)` once immediately, so the index changes before the first 4200 ms tick.
- Pressing A while motion is paused does not start the tour. The toast is `自动巡展已开启，恢复动效后开始` (press M to resume motion first).
- With `prefers-reduced-motion: reduce` the tour starts disabled and motion paused. The helper's Chrome does not emulate reduced motion, so the default is tour on.
- Orb aria-labels use full-width commas (`绿色能源，链上协同，查看详情`). Match with `[aria-label^="绿色能源"]`, not with an English exact match.
- `#orbs` is filled by JavaScript after the module runs. `launch` waits for five `#orbs button`s; a plain HTTP request only proves the HTML shell was served.
- Reloading the page resets the state: index 01, tour on, no dialog.
