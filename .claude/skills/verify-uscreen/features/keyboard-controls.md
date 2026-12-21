# Keyboard and display controls

The showcase is built for a kiosk without a visible mouse. Keyboard shortcuts cover orb selection, opening and closing details, the auto tour (A), motion (M), fullscreen (F) and a guarded quit on two quick Escapes; the top-right toolbar exposes the same tour, motion and fullscreen switches.

## Sub-features

- `keys-arrows` — on the home screen ←/→ move the active orb and focus it; in a detail ←/→ step images.
- `key-enter` — Enter opens the active domain from the body, or activates the focused orb button.
- `key-esc-close` — Escape closes an open detail (and does not arm quit).
- `key-esc-quit` — two Escape presses within 1800 ms with the detail closed: the desktop app calls `Showcase.quit()`; the browser preview only shows a toast.
- `key-a-tour` — A toggles the auto tour, same as `#tour-toggle`.
- `key-m-motion` — M pauses/resumes ambient motion and autoplay, same as `#motion-toggle`.
- `key-f-fullscreen` — F asks for fullscreen, same as `#fullscreen-toggle`.
- `toolbar-buttons` — 自动巡展, the motion pause icon and the fullscreen icon are clickable buttons in the top-right toolbar.
- `detail-focus-trap` — while the detail dialog is open, Tab stays inside `#panel`.

## How to get to it (user POV)

- On the home screen press ← → Enter A M F. Key handling ignores presses with Cmd/Ctrl/Alt held.
- In a detail press ← → to step images, Tab to move within the dialog, Escape to close.
- Click the three buttons of the 展示控制 toolbar: 自动巡展 (`#tour-toggle`), pause/resume motion (`#motion-toggle`), fullscreen (`#fullscreen-toggle`).
- Press Esc twice, quickly, when no detail is open.

## Driving it with verify.mjs

Preconditions:

- `doctor` is OK; `USCREEN_VERIFY_ID` is exported; `$V` is the helper as in the parent skill.
- Start from the home screen with the detail closed: `probe` shows `overlay.hidden: true`.
- Remove the auto tour timing first when asserting an index: `$V key a` (see the orb map).

- **Arrow selection.** Run `$V key ArrowRight`. `after.activeIndex` advances one (wraps 05 → 01), `after.coreActive` matches and `after.activeElement.ariaLabel` is the new orb's label. `$V key ArrowLeft` steps back. In a detail the same keys step images: `after.imageCounter` changes and `after.detailTitle` stays.
- **Enter.** With focus on the body on the home screen run `$V key Enter`: `after.overlayOpen: true`, `after.detailTitle` is the active domain. After an arrow key the orb button is focused; Enter then activates that button (same dialog opens).
- **Escape closes the detail.** Open a detail, then `$V key Escape`. `after.overlayOpen: false`; wait with `$V wait --js 'document.querySelector("#overlay").hidden'` and the probe shows `overlay.hidden: true`. Focus returns to the orb.
- **Arm quit.** With the detail already closed run `$V key Escape`. `after.toast` is `再次按 Esc 退出展厅` and `probe` shows `toast.shown: true`. Nothing quits on this first press.
- **Double-Esc in the browser preview.** In one shell line so both land inside 1800 ms: `$V key Escape; $V key Escape`. The second `after.toast` is `浏览器预览模式可直接关闭标签页`; the URL stays `http://127.0.0.1:5173/`. This is the browser stand-in for the desktop quit.
- **Auto tour toggle.** On the home screen run `$V key a`. `after.toast` is `已切换为手动探索`; a probe shows `tour.pressed: "false"`. Run `$V key a` again: the toast is `自动巡展已开启`, `tour.pressed: "true"`, and `after.activeIndex` has already moved one step (the toggle calls `setActive(activeIndex + 1)` once).
- **Motion toggle.** Run `$V key m`. `after.toast` is `环境动效与自动播放已暂停`; the probe shows `motion.paused: true` and `motion.label: "恢复动效"`. `$V key m` again restores: `motion.paused: false`, `motion.label: "暂停动效"`, toast `环境动效与自动播放已恢复`.
- **Toolbar buttons.** Run `$V click '#tour-toggle'`, `$V click '#motion-toggle'` and `$V click '#fullscreen-toggle'`. A `probe` after each shows the same state changes as the keys: `tour.pressed` flips, `motion.paused`/`motion.label` flip. `#tour-toggle` is the only one with visible text (`自动巡展`).
- **Focus trap.** Open a detail (`overlay.open: true`, focus on `#close`), then run `$V key Tab` three times and `$V eval --js '!!document.activeElement.closest("#panel")'`. Each answer is `true`; focus never leaves the dialog or lands in the inert `#screen`.
- **F fullscreen (headless limitation).** Run `$V key f`. `after.toast` is `当前环境暂不支持切换全屏` and `probe.fullscreenElement` is `null`: headless Chrome rejects `requestFullscreen()`. Record fullscreen as not verified on this surface; do not report it as passed.
- **Proof.** Save probe snapshots for the before/after of each shortcut you claim, and a screenshot of the toolbar / toast state under `.verify/evidence/$USCREEN_VERIFY_ID/keyboard-controls/`.

## Gotchas

- The double-Esc window is 1800 ms from the previous armed press. A first Esc that closes a detail resets the arming to 0, so with a detail open it takes one Esc to close and then two more within 1800 ms to quit. Send consecutive presses in one shell line.
- In the browser preview double-Esc cannot quit a window: it shows `浏览器预览模式可直接关闭标签页`. The desktop path `Showcase.quit()` (which calls `mygo.App.Quit()`) is not verifiable here.
- F calls `requestFullscreen()` in the browser preview and `currentWindow.toggleFullScreen()` in the desktop window. Headless Chrome rejects the request and the toast `当前环境暂不支持切换全屏` is what you will see; `fullscreenElement` stays null. This is a harness limitation.
- After ←/→ the handler focuses `orbs[activeIndex]`. Enter's own branch is skipped when the active element is a button (`!(document.activeElement instanceof HTMLButtonElement)`), but the focused button's native activation opens the same detail. Do not assert that Enter was handled by the window listener.
- A/M/F are ignored when Cmd, Ctrl or Alt is held. Modifier combos therefore reach the browser, not the app.
- Pressing A while motion is paused turns the tour preference on but does not run it; the toast is `自动巡展已开启，恢复动效后开始`. Press M first.
- Escape in video mode still closes the dialog. Arrow keys in video mode do nothing (the handler returns for non-image mode).
- Scroll/focus state matters: after closing a detail focus is on the last orb button, so a subsequent ArrowLeft/Right continues from the orb, not from the body.
- The toolbar `#tour-toggle` shows state through `aria-pressed`; `#motion-toggle` and `#fullscreen-toggle` show it through a changing `aria-label` (暂停动效/恢复动效, 切换全屏/退出全屏).
