# Detail image gallery

Opening a domain shows a modal detail dialog with the domain's text and an image viewport. Two images per domain can be stepped with the side arrows, the thumbnail strip, the left/right arrow keys or a horizontal swipe; an autoplay carousel advances every 5 s; the dialog can step to the neighbouring domain without closing.

## Sub-features

- `detail-open` — a dialog opens with title, English name, tag, summary, three highlights and position `NN / 05`.
- `gallery-step-buttons` — 上一张 / 下一张 step the image and keep `#counter` and `aria-current` in sync.
- `gallery-thumbs` — the two-thumbnail strip jumps to a chosen image.
- `gallery-keys` — ArrowLeft / ArrowRight step images while the dialog is in image mode.
- `gallery-swipe` — a horizontal pointer drag of more than 48 px on the image steps it.
- `gallery-autoplay` — the carousel starts on open and advances every 5000 ms; `#carousel-toggle` pauses and resumes it.
- `detail-domain-step` — 上一领域 / 下一领域 switch domain inside the dialog and reset the media to image 1.
- `detail-close` — 关闭详情 or Escape closes the dialog and restores the home screen.

## How to get to it (user POV)

- Click any orb on the home screen, or press Enter on the active orb.
- Inside the dialog: the ‹ / › buttons beside the image, the thumbnail strip under it, the 图片 / 视频 tabs above it, the 上一个业务领域 / 下一个业务领域 buttons in the right column, and the × button in the top-right corner.
- With the dialog open: ArrowLeft / ArrowRight on the keyboard, or swipe the image on a touch screen.

## Driving it with verify.mjs

Preconditions:

- `doctor` is OK; `USCREEN_VERIFY_ID` is exported; `$V` is the helper as in the parent skill.
- Home screen with the dialog closed and the auto tour stopped (`$V key a`; `tour.pressed: "false"`).

- **Open the dialog.** Run `$V click '#orbs .orb-item[aria-label^="绿色能源"]'`. `after.overlayOpen: true` and `after.detailTitle: "绿色能源"`. Then `$V probe` shows `overlay.open: true`, `detail.position: "02 / 05"`, `detail.en: "GREEN ENERGY"`, `detail.tag: "链上协同"`, `detail.points.length === 3`, `detail.counter: "1 / 2"`, `detail.image.src: "/media/d2-1.svg"`, `detail.image.alt: "绿色能源展示图 1"`, `detail.thumbnails[0].current: "true"`, `detail.tabs.image: "true"`, `detail.tabs.video: "false"`.
- **Pause the carousel.** Run `$V click '#carousel-toggle'`. Then `$V probe` shows `detail.carouselLabel: "播放图片轮播"` and `detail.carouselPlaying: false`. (Without this, the counter advances every 5000 ms.)
- **Next image.** Run `$V click '#next'`. `after.imageCounter: "2 / 2"`. `$V probe` shows `detail.image.src: "/media/d2-2.svg"`, `detail.image.alt: "绿色能源展示图 2"` and `detail.thumbnails[1].current: "true"`.
- **Previous image.** Run `$V click '#prev'`. `after.imageCounter: "1 / 2"`; the probe shows `detail.image.src: "/media/d2-1.svg"`.
- **Thumbnail.** Run `$V click '#thumbs button[aria-label="绿色能源第 2 张图片"]'`. `after.imageCounter: "2 / 2"`; the probe shows `detail.thumbnails[1].current: "true"` and `detail.image.src: "/media/d2-2.svg"`.
- **Arrow keys.** With the dialog in image mode, run `$V key ArrowRight`. `after.imageCounter` steps to `2 / 2` (and ArrowLeft steps back to `1 / 2`). This changes the image, not the domain: `after.detailTitle` stays `绿色能源`.
- **Swipe.** Read the image box with `$V eval --js 'JSON.stringify(document.querySelector("#d-image").getBoundingClientRect())'`, pick two points on the same y inside it about 40 % of its width apart, then run `$V drag <x1> <y1> <x2> <y2>` with x1 > x2. The counter steps forward (x1 < x2 steps back). At the shipped 1600 x 857 viewport a drag from `700 400` to `400 400` works.
- **Step to the next domain.** Run `$V click '#d-next'`. Expect `after.detailTitle: "数字服务"`, `after.activeIndex: "03"` and `after.imageCounter: "1 / 2"`. The probe shows `detail.position: "03 / 05"`, `detail.image.src: "/media/d3-1.svg"`. Run `$V click '#d-prev'` to go back to 绿色能源.
- **Close.** Run `$V click '#close'`, then `$V wait --js 'document.querySelector("#overlay").hidden' --timeout 2000`, then `$V probe`. Expect `overlay.hidden: true`, `overlay.open: false`, `overlay.bodyLocked: false`; the dialog text (`detail.title`) keeps its last value because the element is not cleared. Focus returns to the last orb (`activeElement.ariaLabel` is its label).
- **Proof.** Capture the probe and a `$V shot --out .../<name>.png` showing the dialog title and the `#counter` text, plus `$V snapshot --out .../<name>.aria.txt`. Save them under `.verify/evidence/$USCREEN_VERIFY_ID/detail-image-gallery/`.

## Gotchas

- The image carousel auto-advances every 5000 ms whenever the dialog is in image mode, motion is not paused, the document is visible and there is more than one image. Pause it before asserting a counter.
- Every step (`#next`, `#prev`, thumbnail, swipe, arrow key) restarts the 5 s timer. Stepping to another domain also resets `carouselPaused` to false, so pause again after `#d-next`.
- Pressing M stops the carousel but does not change the button label: it still reads `暂停图片轮播`. Trust `detail.carouselPlaying` (class `playing` on `#carousel-progress`) and the counter instead.
- ArrowLeft / ArrowRight inside the dialog step images only in image mode; in video mode the handler returns without doing anything.
- The swipe needs a horizontal drag longer than 48 px with |dx| > |dy|; the gesture engages after 8 px. The pointerdown listener is on `#d-image`, so compute the drag inside its bounding rect.
- `#prev`, `#next`, `#carousel-toggle` and the counter carry the `hidden` attribute in video mode, and the arrows are also hidden when a domain has only one image. Every shipped domain has exactly two images.
- `#overlay` gets the `hidden` attribute 420 ms after close. Wait for `overlay.hidden` before asserting the home state.
- The dialog is modal: `#screen` becomes `inert` and Tab is trapped inside `#panel`. Close with `#close` or Escape, not by clicking behind the dialog.
- Thumbnail aria-labels are `<title>第 N 张图片` with no space between title and 第, e.g. `绿色能源第 2 张图片`.
- `#counter` uses `1 / 2` (spaces around the slash) and `#d-position` uses `02 / 05`; keep the spaces when comparing strings.
- While a detail is open the underlying orb keeps class `selected`; `active` is the separate home selection state.
