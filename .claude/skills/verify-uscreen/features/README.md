# uscreen verification map

This directory is the maintained source for verifying the user-facing behavior of the uscreen showcase. Read the index before driving the app, then use the matching feature file as the recipe.

## Baseline preconditions

- Work from the repo root with `USCREEN_VERIFY_ID` exported (see the parent [SKILL.md](../SKILL.md)). `bun install` once if `node_modules/` is missing.
- Launch the browser preview with `node .claude/skills/verify-uscreen/scripts/verify.mjs launch`. It owns `http://127.0.0.1:5173` and a headless Chrome, and is the only instance you may drive.
- `bun run dev` (mygo dev) opens the real desktop window and starts the same Vite server. Do not run it while a verify run is active and never double-drive a window you did not start.
- There is no data directory, migration, seed file or sign-in. Preview content comes from `src/web-preview.ts`: five domains 智能制造, 绿色能源, 数字服务, 全球贸易, 创新研发; headline `启航 · 五大业务领域`; five news lines; synthesized Pulse.
- Start from the home screen: `#overlay` hidden, `#screen` not inert, no dialog. `reload` restores it, except that auto tour is on again.
- Run `doctor` and require 11 PASS lines (including five orbs, page title `uscreen · 企业数字展厅`, and the 5173 listener in this run's process group) before driving.
- Never drive an instance that was not started by this verification run.

## Driving conventions

- Start every recipe from the baseline state unless its preconditions say otherwise.
- Treat every command as literal. Keep quoted Chinese names and flags unchanged.
- Prefer the stable handles listed in the parent skill (ARIA labels on the orb buttons, ids such as `#next`, `#d-title`, `#tab-video`) over coordinates or DOM position.
- Actions go through `verify.mjs key`, `click`, `hover` and `drag`; these send real CDP input events and print a JSON `after` summary. `probe` is the state snapshot; `eval --js` is for reading values and geometry only.
- Timing is part of the state: auto tour 4200 ms, carousel 5000 ms, interaction pause 14000 ms, detail close animation 420 ms, double-Esc window 1800 ms. Press `a` to make orb selection deterministic and pause the carousel before asserting a counter.
- The helper re-activates its own preview tab before every action. Headless Chrome can leave a `chrome://settings/help` tab in front; a hidden preview tab stops the preview Pulse and throttles animation frames.
- Evidence for a run goes to `.verify/evidence/<id>/` and survives cleanup; scratch `.verify/runs/<id>/` does not. Every action appended to `actions.log` automatically.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final screen: `actions.log` + a `probe` JSON before and after + a screenshot and accessibility snapshot of the result.
- Assert on observable app state in `probe` (activeIndex, detail fields, counter, aria-selected, overlay, toast) and on the screenshot. uscreen persists nothing; there is no row or file to read back.
- Record the feature ID and entry point used with every artifact.
- Report an unreachable path with the attempted command and the unmet precondition. Do not report a skipped entry point as verified through a different path.
- The web preview stands in for the Go backend only (`src/web-preview.ts` data and synthesized Pulse). Do not claim it proves `Showcase.*` bindings, the `PulseTick` event, license gating or the desktop window.
- Fullscreen (`F`), double-Esc quitting the window and the native kiosk chrome are desktop-only. In headless Chrome the F toast is observable but fullscreen is not; record it as not verified here.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the user-visible behavior. It then uses exactly four H2 sections in this order.

1. `Sub-features` lists short IDs with one line for each behavior.
2. `How to get to it (user POV)` lists every user entry point.
3. `Driving it with verify.mjs` starts with `Preconditions:` and uses labeled bullets that pair each user action with an exact command and observable result.
4. `Gotchas` lists traps that can waste or invalidate a verification run.

Keep implementation details out of the map. Name only user paths, stable handles, required state, commands, and observable proof.

## Features

- [Domain orb navigation](./domain-orb-navigation.md) covers the five orbs, arrow-key and pointer selection, wrap-around, the auto tour and opening a domain.
- [Detail image gallery](./detail-image-gallery.md) covers opening the dialog, stepping images with buttons, thumbnails, arrow keys and swipe, the auto carousel, and stepping to another domain.
- [Video playback](./video-playback.md) covers the 视频 tab, autoplay, the progress check, switching back to 图片, and pause/cleanup on close.
- [Keyboard and display controls](./keyboard-controls.md) covers ←/→/Enter/Esc, A/M/F, the toolbar buttons, the detail focus trap and the quit arming toast.
- [Pulse live data and news ticker](./live-pulse-ticker.md) covers the ticking clock and counters and the news ticker, and where the preview stops standing in for Go.
