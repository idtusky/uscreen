---
name: verify-uscreen
description: "Verify the uscreen enterprise digital-showcase kiosk frontend in its browser preview at http://127.0.0.1:5173 (Vite + TypeScript, the same index.html/src/main.ts the MyGo 0.10 desktop window loads). Use after changing domain orbs, the detail gallery, video playback, keyboard/display controls, or the Pulse and news ticker, when you need scripted proof. Drive with the shipped verify.mjs headless-Chrome helper, never the desktop window."
---

# Verify uscreen

uscreen is a full-screen MyGo 0.10 desktop kiosk showcase: five business-domain orbs, a detail dialog with images and a looping video, display controls, and a live data footer. The product surface is the desktop window (`bun run dev`). This skill drives the repo's own browser preview instead: `bun run dev:web` serves the real [index.html](../../../index.html), [src/main.ts](../../../src/main.ts), [src/style.css](../../../src/style.css) and [src/background.ts](../../../src/background.ts) through Vite, with the demo content from [src/web-preview.ts](../../../src/web-preview.ts) standing in for the Go backend. The browser preview is the agent-friendly surface; the desktop window needs a real screen and has no scripted harness.

Read [features/README.md](features/README.md) for the feature index, then the feature file you are about to drive. The helper is [scripts/verify.mjs](scripts/verify.mjs): zero npm dependencies, Node 22+ (built-in `WebSocket`), hides headless Chrome behind the Chrome DevTools Protocol.

Run every command below from the repo root.

## Launch

Install once if `node_modules/` is missing (it is gitignored; this checkout already has it):

```sh
bun install
```

Pick a run id for this verification session and export it. Every later command reads it; there is no flag to repeat:

```sh
export USCREEN_VERIFY_ID=uscreen-$(date +%Y%m%d-%H%M%S)
node .claude/skills/verify-uscreen/scripts/verify.mjs launch
```

`launch` starts `bun run dev:web` (Vite 8, `server.host: 127.0.0.1`, `port: 5173`, `strictPort: true` from `vite.config.ts`) as a detached process group, writes state to `.verify/runs/$USCREEN_VERIFY_ID/`, starts headless Google Chrome against the preview, and waits until the page has rendered five domain orbs. Success ends with:

```text
launch: vite pid <pid> on http://127.0.0.1:5173/
launch: run id <id>
launch: headless Chrome pid <pid>, CDP port <n>
launch: ready (title uscreen · 企业数字展厅, 5 domain orbs rendered)
```

Ready means usable, not just that a port answers: `document.readyState === "complete"`, `location.href` is `http://127.0.0.1:5173/`, and `document.querySelectorAll("#orbs button").length === 5`. HTTP 200 alone is not ready (Vite returns the shell before the module has run).

There is no database, data directory, migration, seed file or login. The preview's content (headline, five domains, news, Pulse numbers) is compiled into `src/web-preview.ts`; a clean checkout always starts with the five domains `智能制造 / 绿色能源 / 数字服务 / 全球贸易 / 创新研发` and the headline `启航 · 五大业务领域`.

Do not start `bun run dev` (mygo dev) while a verify run is active. It also runs `bun run dev:web` through `devCommand` in `mygo.config.ts`, then opens the real full-screen desktop window; `strictPort` makes the second Vite fail, and driving the same server from two places corrupts the state you are asserting. If 5173 is already listening, `launch` refuses and prints the owning pid instead of killing it. Never drive a server or window you did not start; never double-drive the desktop window.

Options: `--width` / `--height` (default 1600 x 1000 window, which yields a 1600 x 857 inner viewport in headless Chrome), `--no-browser` (start Vite only), `--id <id>`. The bounding size is logged in every probe (`viewport`).

Teardown is `cleanup` below. Run it after a successful proof and after every failed iteration.

## Doctor

```sh
mkdir -p .verify/evidence/$USCREEN_VERIFY_ID
node .claude/skills/verify-uscreen/scripts/verify.mjs doctor | tee .verify/evidence/$USCREEN_VERIFY_ID/doctor.txt
```

Read-only check of the instance this run started. It exits 0 when there is no FAIL (a WARN still exits 0). On a healthy run it prints 11 check lines and a final summary, for example:

```text
PASS  vite process: pid 1082 alive
PASS  port owner: 127.0.0.1:5173 listener pid 1086 (our process group 1082: 1082,1086)
PASS  http 200: http://127.0.0.1:5173/
PASS  served page identity: title + #orbs container in index.html
PASS  build revision: HEAD 7a85418a77 (dirty files at launch: 11)
PASS  headless Chrome process: pid 1119
PASS  CDP endpoint: 127.0.0.1:55523 Chrome/159.0.8154.108
PASS  5 domain orbs rendered: 智能制造 / 绿色能源 / 数字服务 / 全球贸易 / 创新研发
PASS  page title: uscreen · 企业数字展厅
PASS  home state (detail closed): activeIndex 03, core 数字服务
PASS  active orb index: 03
doctor: OK (11 checks)
```

It answers "is this instance worth driving": Vite pid alive; the 5173 listener belongs to our process group; HTTP 200 on the IPv4 address; served HTML has the uscreen title and `#orbs`; HEAD still matches the commit recorded at launch (a mismatch is a WARN asking you to reload); Chrome pid alive; CDP endpoint answers; the page has five orbs with the expected titles; `#overlay` is closed and `#active-index` is a real index. Run it first whenever anything looks off, and again after any edit or long pause. A FAIL means stop: run `cleanup`, then `launch` again. Do not "fix" the page with eval.

Doctor compares HEAD against launch only. It does not check that uncommitted edits typecheck; run `bun run typecheck` separately when that matters.

## Drive

```sh
V="node .claude/skills/verify-uscreen/scripts/verify.mjs"
```

With `USCREEN_VERIFY_ID` exported, `$V` talks to that run. Commands open a CDP connection, act, print one JSON line with `action` and `after`, and append the same record to the evidence `actions.log`.

| Command | What it does |
| --- | --- |
| `$V probe` | Print a JSON state snapshot: url, viewport, `orbs` (aria-label / active / selected / title / tag / en), `activeIndex`, `coreActive`, `overlay`, `detail` (title, en, tag, summary, points, counter, image, video, thumbnails, tabs, carousel state), `ticker`, `metrics`, `toast`, `tour`, `motion`, `fullscreenElement`, `activeElement`. |
| `$V eval --js '<expr>'` | Evaluate an expression in the page and print its value (promise-aware). Read-side only in a proof. |
| `$V key ArrowRight` | Dispatch a real key down/up. Names: `ArrowLeft`, `ArrowRight`, `ArrowUp`, `ArrowDown`, `Enter`, `Escape`, `Tab`, `Space`, single letters/digits. Add `--mods shift,meta,ctrl,alt`. |
| `$V click '<selector>' [--nth 0]` | Move the mouse to the element's centre and dispatch mousePressed/mouseReleased there (real pointer + click events). |
| `$V hover '<selector>' [--nth 0]` | Dispatch a mouse move to the element's centre (`pointerenter` fires). |
| `$V drag x1 y1 x2 y2` | Press, move through 14 steps, release (for the gallery swipe). |
| `$V wait '<selector>' [--timeout 5000]` | Wait until the selector matches. `$V wait --js '<expr>' --timeout 5000` waits until the expression is truthy. |
| `$V snapshot --out <file>` | Write the Chrome accessibility tree as indented `role "name"` lines. |
| `$V shot --out <file.png>` | Write a PNG of the 1600 x 857 viewport. |
| `$V open` / `$V reload` | Navigate back to the preview URL / reload ignoring cache, then wait for five orbs. |

Stable handles in this repo (prefer them over coordinates):

- Home orbs: `#orbs .orb-item` buttons, `aria-label="<title>，<tag>，查看详情"`, e.g. `#orbs .orb-item[aria-label^="绿色能源"]`. There are always five: 智能制造, 绿色能源, 数字服务, 全球贸易, 创新研发.
- Selection: `#active-index` is `01`..`05`; `#core-active` is the active title; the active orb button has class `active` (an open detail's orb also has `selected`).
- Detail dialog: `#panel[role=dialog][aria-modal=true][aria-labelledby=d-title]` inside `#overlay`; fields `#d-title`, `#d-en`, `#d-tag`, `#d-summary`, `#d-position` (`02 / 05`), `#d-points li` (3 items per domain).
- Gallery: `#d-image` (`alt="<title>展示图 N"`), `#counter` (`1 / 2`), `#prev` (aria-label `上一张`), `#next` (`下一张`), `#thumbs button` (aria-label `<title>第 N 张图片`, `aria-current="true"` on the showing one), `#carousel-toggle` (aria-label `暂停图片轮播` / `播放图片轮播`), `#tab-img` / `#tab-video` (role tab, names `图片` / `视频`).
- Domain step inside the dialog: `#d-prev` (`上一个业务领域`), `#d-next` (`下一个业务领域`). Close: `#close` (`关闭详情`) or Escape. Backdrop is `[data-close]`.
- Video: `#d-video` (controls, loop, playsinline, `src="/media/showcase.mp4"`).
- Home controls: `#tour-toggle` (aria-pressed, `自动巡展`), `#motion-toggle` (aria-label `暂停动效` / `恢复动效`), `#fullscreen-toggle` (`切换全屏`). Toast: `#toast[role=status]` with `#toast-text`.
- Live data: `#clock`, `#date`, `#online`, `#visits`, `#sync`, ticker `#ticker-text`.

Timing rules that decide whether an assertion is stable:

- Auto tour advances the active orb every 4200 ms until you stop it. Press `a` (or click `#tour-toggle`) and confirm the JSON `after` shows `toast: "已切换为手动探索"`; `probe` then shows `tour.pressed: "false"`. Any hover, focus or pointerdown pauses the tour for 14000 ms, then it resumes if still enabled.
- Inside a detail the image carousel auto-advances every 5000 ms. After opening, click `#carousel-toggle` (it becomes `播放图片轮播`) before asserting a counter. Pressing `m` also stops the carousel but leaves the button labelled `暂停图片轮播`, so trust `detail.carouselPlaying` and the counter, not the label.
- `openDetail` adds the `.open` class and moves focus in a `requestAnimationFrame`. `click`, `key`, `hover` and `drag` already wait two frames before their summary. Tests that navigate via `eval` do not.
- If headless Chrome ever leaves a `chrome://settings/help` tab in front, the preview becomes `document.hidden === true`: the preview Pulse interval stops and frames are throttled. The helper calls `/json/activate/<page id>` before every action and probe, so this is transparent; do not remove that step.
- After `#close` the `#overlay` gets `hidden` only after 420 ms. Use `$V wait --js 'document.querySelector("#overlay").hidden'` before asserting it.

A deterministic drive skeleton (see the feature files for the real assertions):

```sh
$V doctor
$V key a                       # stop the 4.2 s auto tour
$V probe > .verify/evidence/$USCREEN_VERIFY_ID/00-before.json
$V key ArrowRight              # action; the printed "after" is the result
$V probe > .verify/evidence/$USCREEN_VERIFY_ID/01-after.json
$V shot --out .verify/evidence/$USCREEN_VERIFY_ID/01-after.png
```

Read `features/*.md` for the exact selectors, expected values and gotchas of each journey. Do not use `eval` to call internal functions or to set state the user cannot set; `eval` is for reading computed state and geometry (for example the `#d-image` rect that `drag` needs). A journey that cannot reach its precondition is reported as a failure with the unmet precondition, never quietly weakened or replaced by another entry point.

## Evidence

Every proof artifact goes under `.verify/evidence/$USCREEN_VERIFY_ID/`, which is gitignored (`/.verify/` in `.gitignore`) and is the named location that survives cleanup. Scratch lives in `.verify/runs/$USCREEN_VERIFY_ID/` (`state.json`, `vite.log`, `chrome.log`, `chrome-profile/`) and is deleted by cleanup.

What a proof must contain:

1. `doctor.txt` from the doctor command above.
2. `actions.log`, written automatically by `launch`, `key`, `click`, `hover`, `drag`, `eval`, `shot`, `snapshot`, `open`, `reload`. Each line is `{at, argv, ...}` plus the resulting state summary, so the user action and its result are both on record.
3. At least one `probe` JSON before the action and one after, redirected with `>`. Assert on the after state (and on the before state's precondition).
4. At least one screenshot taken after the result: `$V shot --out .verify/evidence/$USCREEN_VERIFY_ID/<name>.png`. The image is 1600 x 857 and shows the app identity.
5. At least one accessibility snapshot of the result: `$V snapshot --out .verify/evidence/$USCREEN_VERIFY_ID/<name>.aria.txt`.

Proof standards for this app:

- Exercise the user path: real clicks/keys through the helper (CDP `Input.dispatch*`), not `element.click()` from eval, and not private functions.
- Capture the action and the resulting state, not only the final screen. The `after` line printed by each mutating command and the before/after probes cover this.
- This app persists nothing: there is no store, file or row to read back. The observable side effects are the DOM state in `probe` (overlay, detail fields, counter, aria-selected, toast, body class) and the screenshot. There is no API or DB to cross-check.
- Browser preview mocks the Go boundary only: `src/web-preview.ts` supplies the same five domains, overview text and news as `main.go`, and `previewPulse()` supplies the numbers instead of the `PulseTick` event. Say so when a proof covers content or Pulse. Do not claim it proves the Go handlers, `Showcase.Now`, license gating, or the desktop window.
- Desktop-only paths (`F` fullscreen on the MyGo window, double-Esc calling `Showcase.quit()`, the real kiosk chrome) cannot be observed in headless Chrome. Record them as not verified on this surface with the reason; do not report them as passed through a browser toast.
- List exactly which feature file and entry point the artifacts belong to. Report an unreachable path with the attempted command and the unmet precondition.

## Cleanup

```sh
node .claude/skills/verify-uscreen/scripts/verify.mjs cleanup
```

`cleanup` uses `USCREEN_VERIFY_ID` (or `.verify/current`). It kills only the two process groups this run started, recorded in `state.json`: the headless Chrome group (`chromePid`) and the `bun run dev:web` group (`pid`, which includes the Vite child listening on 5173). It sends SIGTERM to the group id, waits up to 4 s, then SIGKILL if needed. It never matches a process by name. A PID-reuse guard refuses to signal a group unless the 5173 listener (Vite) or the recorded DevTools port listener (Chrome) still has this repo as its working directory.

Then it deletes `.verify/runs/$USCREEN_VERIFY_ID/` (scratch: state, logs, Chrome profile), removes `.verify/current` if it pointed at this run, and prints the evidence directory listing. It does not touch `.verify/evidence/$USCREEN_VERIFY_ID/`.

Expected tail:

```text
cleanup: stopped pgid <chrome pid>
cleanup: stopped pgid <vite pid>
cleanup: removed scratch .verify/runs/<id>
cleanup: evidence kept at <repo>/.verify/evidence/<id>
  - actions.log (... bytes)
  - ...
```

If it prints `already gone` the process had exited; if it prints `skipped pgid ... (pid reuse guard)` do not force a kill, inspect `lsof -nP -iTCP:5173 -sTCP:LISTEN -t` and the evidence by hand. If it warns that port 5173 still has a listener that is not ours, leave it alone. After cleanup confirm, in one line, that the port is free and the evidence is still on disk:

```sh
lsof -nP -iTCP:5173 -sTCP:LISTEN -t; ls .verify/evidence/$USCREEN_VERIFY_ID
```

The first command prints nothing (exit 1 from lsof means no listener). Cleanup is idempotent and safe after a failed launch; run it after every failed iteration so no processes or scratch are stranded.

## Helpers

Only one script ships, [scripts/verify.mjs](scripts/verify.mjs) (`#!/usr/bin/env node`, executable, zero npm dependencies, Node 22+):

```sh
node .claude/skills/verify-uscreen/scripts/verify.mjs --help
```

It is the single entry point for `launch`, `doctor`, `probe`, `eval`, `key`, `click`, `hover`, `drag`, `wait`, `snapshot`, `shot`, `open`, `reload` and `cleanup`, exactly as used above. Nothing to install; it uses `node:child_process`, `node:fs`, the global `fetch`/`WebSocket`, `lsof` and `pgrep` (both present on macOS; `ps` is avoided because this harness sandbox blocks it).

Environment it reads:

- `USCREEN_VERIFY_ID` — the run id (required for most commands unless `.verify/current` exists after `launch`).
- `USCREEN_VERIFY_CHROME` — Chrome/Chromium executable override. Otherwise it tries `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`, `/Applications/Chromium.app`, Edge, `google-chrome`/`chromium` on PATH, then Playwright's cached `chromium-*` builds.
- `BROWSER=none`, `NO_COLOR=1` are set for the Vite child only.

Chrome is spawned as `--headless=new --no-sandbox --disable-gpu --autoplay-policy=no-user-gesture-required --mute-audio --window-size=1600,1000 --force-device-scale-factor=1 --disable-extensions ...` with a fresh `--user-data-dir` inside the run directory. `--no-sandbox` is needed in this harness sandbox (Chrome's own sandbox fails with `Operation not permitted`); it only ever loads `http://127.0.0.1:5173`. `--autoplay-policy=no-user-gesture-required` mirrors the app's `mygo.PageOptions{Autoplay: mygo.AutoplayAllow}` in `main.go`. The bundled video has no audio stream and the harness also passes `--mute-audio`, so sound is out of scope. Vite is started with `bun run dev:web` from the repo root, output in `.verify/runs/<id>/vite.log`; Chrome's log is `chrome.log` beside it.

The run layout is `.verify/runs/<id>/` for scratch and `.verify/evidence/<id>/` for proof, both under the repo root and gitignored. `launch` writes `.verify/current` so a single-run session can omit `USCREEN_VERIFY_ID`; when several runs exist, pass `--id <id>` or export the variable.

The feature map is the maintained verification source. When controls, labels or data change, update the matching file in `features/` or run `/maintain-verification-skill` to keep the map honest.
