# Video playback

Each detail dialog can switch its media viewport from the image gallery to a looping HTML5 video. The 视频 tab sets the video source, plays it with controls, and switching back to 图片 (or closing the dialog) pauses it.

## Sub-features

- `video-tab` — the 图片 / 视频 tabs switch the media type; `aria-selected` follows.
- `video-play` — choosing 视频 shows `#d-video` and starts playback of `/media/showcase.mp4`; the file loops and has controls.
- `video-progress` — `currentTime` advances while the tab is visible; duration is reported.
- `video-back` — choosing 图片 hides and pauses the video and returns to the gallery.
- `video-close` — closing the dialog pauses the video and clears its `src`.
- `video-domain-step` — stepping to another domain inside the dialog returns to image mode; video is hidden and paused.

## How to get to it (user POV)

- Open any domain's detail (click an orb or press Enter), then choose the 视频 tab above the media viewport.
- Choose 图片 to return to the gallery.
- Use the native video controls (play/pause, seek, volume) or the 视频 tab's default autoplay.
- Alternatively use the 下一领域 button while the video is showing (it returns to that domain's image view).

## Driving it with verify.mjs

Preconditions:

- `doctor` is OK; `USCREEN_VERIFY_ID` is exported; `$V` is the helper as in the parent skill.
- A detail dialog is open on any domain and still in image mode: `probe` shows `overlay.open: true`, `detail.video.hidden: true`.
- Chrome with H.264 support (the helper's default Google Chrome). A Chromium build without proprietary codecs reports `detail.video.error: 4`; see Gotchas.

- **Open a detail.** From the home screen run `$V click '#orbs .orb-item[aria-label^="智能制造"]'`. Expect `after.overlayOpen: true` and `after.detailTitle: "智能制造"`.
- **Choose 视频.** Run `$V click '#tab-video'`. `after.videoHidden: false`. A following `$V probe` shows `detail.tabs.video: "true"`, `detail.tabs.image: "false"`, `detail.image.hidden: true`, `detail.video.hidden: false`, `detail.video.src: "/media/showcase.mp4"` and `detail.video.paused: false`.
- **Playback advances.** Run `$V wait --js 'document.querySelector("#d-video").currentTime > 0.5' --timeout 10000`, then `$V probe`. Expect `detail.video.currentTime` greater than 0.5, `detail.video.paused: false`, `detail.video.readyState: 4`, `detail.video.error: null` and a `duration` of about 16 (measured 16 s). Assert that `currentTime` advances, not an exact duration.
- **Player flags.** Run `$V eval --js 'JSON.stringify((v => ({loop: v.loop, controls: v.controls, playsInline: v.playsInline}))(document.querySelector("#d-video")))'`. Expect `loop: true`, `controls: true`, `playsInline: true`.
- **Back to images.** Run `$V click '#tab-img'`. The probe shows `detail.tabs.image: "true"`, `detail.video.hidden: true`, `detail.video.paused: true`, `detail.image.hidden: false` and `detail.counter` back on the gallery (e.g. `1 / 2`).
- **Close while playing.** Choose `$V click '#tab-video'`, wait for playback again, then `$V click '#close'`, `$V wait --js 'document.querySelector("#overlay").hidden' --timeout 2000`, then `$V probe`. Expect `detail.video.paused: true` and `detail.video.src: null` (the attribute was removed; `currentTime` is 0 again).
- **Domain step from video.** Open a detail, choose `#tab-video`, then run `$V click '#d-next'`. The next domain's detail is in image mode: `detailTitle` is the next title, `detail.tabs.image: "true"`, `detail.video.hidden: true`.
- **Proof.** Save a probe with `detail.video.paused: false` and `currentTime > 0.5`, plus `$V shot --out .verify/evidence/$USCREEN_VERIFY_ID/video-playback/playing.png` and `$V snapshot --out .../playing.aria.txt`, under `.verify/evidence/$USCREEN_VERIFY_ID/video-playback/`.

## Gotchas

- Autoplay starts only when you choose 视频: the `src` is assigned in that same call. If `video.play()` is rejected, the app shows the toast `点击视频播放按钮开始播放`; a toast does not mean playback started.
- The helper starts Chrome with `--autoplay-policy=no-user-gesture-required` (mirroring `mygo.PageOptions{Autoplay: mygo.AutoplayAllow}` in `main.go`) and `--mute-audio`. The bundled file has no audio stream, so there is no sound to verify.
- Codec support is a harness property: Google Chrome plays the bundled H.264 MP4 (measured `duration: 16`, `readyState: 4`, `error: null`). A Playwright Chromium or chrome-headless-shell build may not decode it and reports `detail.video.error: 4` with `readyState: 0`. Point `USCREEN_VERIFY_CHROME` at `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome` and relaunch before blaming the app.
- A hidden preview tab pauses the video via the page's `visibilitychange` handler. The helper re-activates its own tab (`/json/activate`) before every action and probe.
- Switching the tab back to 图片 calls `video.pause()` but keeps the element's `src`; only closing the dialog removes the `src` and calls `load()`.
- Stepping to another domain (`#d-next` / `#d-prev`) always resets the dialog to image mode; you must choose 视频 again for the new domain.
- After the dialog is closed the old video state remains readable until the next open (the element persists). Assert `paused: true` and `src: null`, not `currentTime` precision.
- Every domain uses the same file, `/media/showcase.mp4` (measured 16.0 s, H.264, 1920 x 1080, one video stream and no audio stream); changing domain does not change the video URL.
