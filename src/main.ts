import { currentWindow, isMyGo } from "mygo-runtime";
import { Showcase, events } from "./mygo";
import type { Domain, Overview, Pulse } from "./mygo";
import { startBackground } from "./background";
import { previewDomains, previewOverview, previewPulse } from "./web-preview";

const $ = <T extends HTMLElement = HTMLElement>(selector: string) => document.querySelector<T>(selector)!;
const motionQuery = window.matchMedia("(prefers-reduced-motion: reduce)");
const finePointer = window.matchMedia("(hover: hover) and (pointer: fine)");
const native = isMyGo();
const TOUR_MS = 4200;
const CAROUSEL_MS = 5000;
const INTERACTION_IDLE_MS = 14000;
const number = new Intl.NumberFormat("zh-CN");
const toast = $("#toast");
const toastText = $("#toast-text");
let motionPaused = motionQuery.matches;
let motionUserPaused = false;
let toastTimer = 0;

function showToast(message: string) {
  toastText.textContent = message;
  toast.classList.add("show");
  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => toast.classList.remove("show"), 2200);
}

startBackground($<HTMLCanvasElement>("#bg"));

async function loadData<T>(load: () => Promise<T>, fallback: T): Promise<T> {
  if (!native) return fallback;
  try {
    return await load();
  } catch {
    showToast("数据链路暂未连接，当前展示本地内容");
    return fallback;
  }
}

const overview: Overview = await loadData(() => Showcase.overview(), previewOverview);
$("#title").textContent = overview.title;
$("#subtitle").textContent = overview.subtitle;
const newsLine = overview.news.join("　·　");
$("#ticker-text").textContent = `${newsLine}　·　${newsLine}　·　`;

const metricValues = new Map<string, number>();

function paintMetric(selector: string, value: number, format: (value: number) => string) {
  const element = $(selector);
  const previous = metricValues.get(selector);
  metricValues.set(selector, value);
  element.textContent = format(value);
  if (previous !== undefined && previous !== value && !motionQuery.matches && !motionPaused) {
    element.animate(
      [
        { opacity: 0.45, transform: "translateY(-3px)" },
        { opacity: 1, transform: "translateY(0)" },
      ],
      { duration: 360, easing: "cubic-bezier(0.2, 0.8, 0.2, 1)" },
    );
  }
}

function paintPulse(pulse: Pulse) {
  $("#clock").textContent = pulse.clock;
  $("#date").textContent = pulse.date;
  paintMetric("#online", pulse.online, (value) => number.format(Math.round(value)));
  paintMetric("#visits", pulse.visits, (value) => number.format(Math.round(value)));
  paintMetric("#sync", pulse.sync, (value) => `${value.toFixed(2)}%`);
}

const domains: Domain[] = await loadData(() => Showcase.domains(), previewDomains);
paintPulse(await loadData(() => Showcase.now(), previewPulse()));
if (native) {
  events.pulse.on(paintPulse);
} else {
  window.setInterval(() => {
    if (!document.hidden) paintPulse(previewPulse());
  }, 1000);
}

const orbList = $("#orbs");
const links = Array.from(document.querySelectorAll<SVGPathElement>("[data-link]"));
const tourProgress = $("#tour-progress");
let activeIndex = 0;
let tourTimer: number | undefined;
let interactionTimer: number | undefined;
let tourEnabled = !motionQuery.matches;

function splitTitle(title: string): string {
  if (title.length <= 2) return title;
  const half = Math.ceil(title.length / 2);
  return `${title.slice(0, half)}<br>${title.slice(half)}`;
}

function wrappedIndex(index: number): number {
  return (index + domains.length) % domains.length;
}

function setActive(index: number) {
  if (!domains.length) return;
  activeIndex = wrappedIndex(index);
  const domain = domains[activeIndex]!;
  orbs.forEach((orb, orbIndex) => orb.classList.toggle("active", orbIndex === activeIndex));
  links.forEach((link, linkIndex) => link.classList.toggle("active", linkIndex === activeIndex));
  $("#active-index").textContent = String(activeIndex + 1).padStart(2, "0");
  $("#core-active").textContent = domain.title;
}

const orbs: HTMLButtonElement[] = domains.map((domain, index) => {
  const item = document.createElement("button");
  item.type = "button";
  item.className = `orb-item p${index}`;
  item.style.setProperty("--i", String(index));
  item.setAttribute("aria-label", `${domain.title}，${domain.tag}，查看详情`);
  item.innerHTML = `
    <span class="orb-float">
      <span class="orb-halo"></span>
      <span class="orb-ring ring-a"></span>
      <span class="orb-ring ring-b"></span>
      <span class="orb" style="--art:url('${domain.images[0] ?? ""}')">
        <span class="orb-index">NODE / ${String(index + 1).padStart(2, "0")}</span>
        <span class="orb-label">${splitTitle(domain.title)}</span>
        <span class="orb-enter">↗</span>
      </span>
    </span>
    <span class="orb-meta"><span class="orb-tag">${domain.tag}</span><span class="orb-en">${domain.en}</span></span>`;
  const orb = item.querySelector<HTMLElement>(".orb")!;
  item.addEventListener("pointerenter", () => {
    setActive(index);
    pauseTourForInteraction();
  });
  item.addEventListener("focus", () => {
    setActive(index);
    pauseTourForInteraction();
  });
  item.addEventListener("pointermove", (event) => {
    if (!finePointer.matches || motionQuery.matches || motionPaused) return;
    const rect = orb.getBoundingClientRect();
    const x = (event.clientX - rect.left) / rect.width - 0.5;
    const y = (event.clientY - rect.top) / rect.height - 0.5;
    orb.style.setProperty("--rx", `${-y * 12}deg`);
    orb.style.setProperty("--ry", `${x * 14}deg`);
  });
  item.addEventListener("pointerleave", () => {
    orb.style.setProperty("--rx", "0deg");
    orb.style.setProperty("--ry", "0deg");
  });
  item.addEventListener("click", () => openDetail(index));
  orbList.append(item);
  return item;
});

function restartTourProgress() {
  tourProgress.classList.remove("running");
  if (!tourEnabled || motionUserPaused || current || document.hidden) return;
  void tourProgress.offsetWidth;
  tourProgress.classList.add("running");
}

function stopTour() {
  window.clearInterval(tourTimer);
  tourTimer = undefined;
  tourProgress.classList.remove("running");
}

function startTour() {
  stopTour();
  if (!tourEnabled || motionUserPaused || current || document.hidden || domains.length < 2) return;
  restartTourProgress();
  tourTimer = window.setInterval(() => {
    setActive(activeIndex + 1);
    restartTourProgress();
  }, TOUR_MS);
}

function pauseTourForInteraction() {
  stopTour();
  window.clearTimeout(interactionTimer);
  if (!tourEnabled || motionUserPaused) return;
  interactionTimer = window.setTimeout(startTour, INTERACTION_IDLE_MS);
}

function updateTourButton() {
  const button = $<HTMLButtonElement>("#tour-toggle");
  button.setAttribute("aria-pressed", String(tourEnabled));
  button.title = tourEnabled ? "暂停自动巡展（A）" : "开启自动巡展（A）";
}

function setMotionPaused(paused: boolean) {
  motionUserPaused = paused;
  // Decorative effects follow the manual toggle and the OS reduced-motion
  // setting; autoplay (tour, image carousel) follows the manual toggle only,
  // so a kiosk machine with system animations disabled still auto-advances.
  motionPaused = paused || motionQuery.matches;
  document.body.classList.toggle("motion-paused", motionPaused);
  const button = $<HTMLButtonElement>("#motion-toggle");
  const label = paused ? "恢复动效" : "暂停动效";
  button.setAttribute("aria-label", label);
  button.title = `${label}（M）`;
  button.querySelector("use")!.setAttribute("href", paused ? "#icon-play" : "#icon-pause");
  window.dispatchEvent(new CustomEvent("showcase:motion", { detail: { paused } }));
  if (paused) {
    stopTour();
    stopCarousel();
  } else {
    startCarousel();
    startTour();
  }
}

$<HTMLButtonElement>("#tour-toggle").addEventListener("click", () => {
  tourEnabled = !tourEnabled;
  updateTourButton();
  if (tourEnabled) {
    if (motionUserPaused) {
      showToast("自动巡展已开启，恢复动效后开始");
    } else {
      setActive(activeIndex + 1);
      startTour();
      showToast("自动巡展已开启");
    }
  } else {
    stopTour();
    showToast("已切换为手动探索");
  }
});

$<HTMLButtonElement>("#motion-toggle").addEventListener("click", () => {
  setMotionPaused(!motionUserPaused);
  showToast(motionUserPaused ? "环境动效与自动播放已暂停" : "环境动效与自动播放已恢复");
});

async function toggleFullscreen() {
  try {
    if (native) {
      await currentWindow.toggleFullScreen();
    } else if (document.fullscreenElement) {
      await document.exitFullscreen();
    } else {
      await document.documentElement.requestFullscreen();
    }
  } catch {
    showToast("当前环境暂不支持切换全屏");
  }
}

$<HTMLButtonElement>("#fullscreen-toggle").addEventListener("click", () => void toggleFullscreen());
document.addEventListener("fullscreenchange", () => {
  $<HTMLButtonElement>("#fullscreen-toggle").setAttribute("aria-label", document.fullscreenElement ? "退出全屏" : "进入全屏");
});

let pointerFrame = 0;
let pointerX = 0;
let pointerY = 0;
const pointerLight = $("#pointer-light");

window.addEventListener("pointermove", (event) => {
  if (!finePointer.matches || motionPaused || motionQuery.matches) return;
  pointerX = event.clientX;
  pointerY = event.clientY;
  if (pointerFrame) return;
  pointerFrame = requestAnimationFrame(() => {
    pointerFrame = 0;
    const x = pointerX / window.innerWidth - 0.5;
    const y = pointerY / window.innerHeight - 0.5;
    document.documentElement.style.setProperty("--px", x.toFixed(3));
    document.documentElement.style.setProperty("--py", y.toFixed(3));
    pointerLight.style.transform = `translate3d(${pointerX - 260}px, ${pointerY - 260}px, 0)`;
    pointerLight.classList.add("visible");
  });
}, { passive: true });

document.documentElement.addEventListener("pointerleave", () => {
  pointerLight.classList.remove("visible");
  document.documentElement.style.setProperty("--px", "0");
  document.documentElement.style.setProperty("--py", "0");
});

window.addEventListener("pointerdown", (event) => {
  pauseTourForInteraction();
  if (motionQuery.matches || motionPaused) return;
  const wave = document.createElement("span");
  wave.className = "touch-wave";
  wave.style.left = `${event.clientX}px`;
  wave.style.top = `${event.clientY}px`;
  document.body.append(wave);
  wave.addEventListener("animationend", () => wave.remove(), { once: true });
  window.setTimeout(() => wave.remove(), 900);
}, { passive: true });

const overlay = $("#overlay");
const screen = $("#screen");
const panel = $("#panel");
const viewport = $("#viewport");
const image = $<HTMLImageElement>("#d-image");
const video = $<HTMLVideoElement>("#d-video");
const thumbs = $("#thumbs");
const counter = $("#counter");
const prev = $<HTMLButtonElement>("#prev");
const next = $<HTMLButtonElement>("#next");
const tabImage = $<HTMLButtonElement>("#tab-img");
const tabVideo = $<HTMLButtonElement>("#tab-video");
const carouselToggle = $<HTMLButtonElement>("#carousel-toggle");
const carouselProgress = $("#carousel-progress");
type Mode = "image" | "video";
let current: Domain | undefined;
let currentIndex = -1;
let mode: Mode = "image";
let imageIndex = 0;
let lastOrb: HTMLButtonElement | undefined;
let carouselTimer: number | undefined;
let carouselPaused = false;

function stopCarousel() {
  window.clearInterval(carouselTimer);
  carouselTimer = undefined;
  carouselProgress.classList.remove("playing");
}

function startCarousel() {
  stopCarousel();
  if (!current || mode !== "image" || current.images.length <= 1 || carouselPaused || motionUserPaused || document.hidden || !overlay.classList.contains("open")) return;
  void carouselProgress.offsetWidth;
  carouselProgress.classList.add("playing");
  carouselTimer = window.setInterval(() => stepImage(1), CAROUSEL_MS);
}

function updateCarouselButton() {
  const label = carouselPaused ? "播放图片轮播" : "暂停图片轮播";
  carouselToggle.setAttribute("aria-label", label);
  carouselToggle.title = label;
  carouselToggle.querySelector("use")!.setAttribute("href", carouselPaused ? "#icon-play" : "#icon-pause");
}

function buildThumbs() {
  thumbs.replaceChildren();
  if (!current) return;
  current.images.forEach((src, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.setAttribute("aria-label", `${current!.title}第 ${index + 1} 张图片`);
    const thumbnail = document.createElement("img");
    thumbnail.src = src;
    thumbnail.alt = "";
    button.append(thumbnail);
    button.addEventListener("click", () => {
      const direction = index >= imageIndex ? 1 : -1;
      imageIndex = index;
      renderMedia(direction);
    });
    thumbs.append(button);
  });
}

function renderMedia(direction = 1) {
  if (!current) return;
  const isImage = mode === "image";
  const hasGallery = current.images.length > 1;
  image.hidden = !isImage;
  video.hidden = isImage;
  thumbs.hidden = !isImage;
  counter.hidden = !isImage;
  prev.hidden = !isImage || !hasGallery;
  next.hidden = !isImage || !hasGallery;
  carouselToggle.hidden = !isImage || !hasGallery;
  carouselProgress.hidden = !isImage || !hasGallery;
  tabImage.classList.toggle("on", isImage);
  tabVideo.classList.toggle("on", !isImage);
  tabImage.setAttribute("aria-selected", String(isImage));
  tabVideo.setAttribute("aria-selected", String(!isImage));
  tabImage.tabIndex = isImage ? 0 : -1;
  tabVideo.tabIndex = isImage ? -1 : 0;

  if (isImage) {
    video.pause();
    const source = current.images[imageIndex] ?? "";
    if (image.getAttribute("src") !== source) image.src = source;
    image.alt = `${current.title}展示图 ${imageIndex + 1}`;
    counter.textContent = `${imageIndex + 1} / ${current.images.length}`;
    thumbs.querySelectorAll("button").forEach((button, index) => {
      button.classList.toggle("on", index === imageIndex);
      if (index === imageIndex) {
        button.setAttribute("aria-current", "true");
        button.scrollIntoView({ block: "nearest", inline: "nearest", behavior: motionQuery.matches ? "auto" : "smooth" });
      } else {
        button.removeAttribute("aria-current");
      }
    });
    if (!motionQuery.matches && !motionPaused) {
      image.getAnimations().forEach((animation) => animation.cancel());
      image.animate(
        [
          { opacity: 0, transform: `translate3d(${direction * 28}px, 0, 0) scale(1.035)` },
          { opacity: 1, transform: "translate3d(0, 0, 0) scale(1)" },
        ],
        { duration: 480, easing: "cubic-bezier(0.16, 1, 0.3, 1)" },
      );
    }
    const nextSource = current.images[(imageIndex + 1) % current.images.length];
    if (nextSource) new Image().src = nextSource;
    startCarousel();
    return;
  }

  stopCarousel();
  if (video.getAttribute("src") !== current.video) video.src = current.video;
  video.play().catch(() => {
    showToast("点击视频播放按钮开始播放");
  });
}

function stepImage(delta: number) {
  if (!current || mode !== "image") return;
  const count = current.images.length;
  imageIndex = (imageIndex + delta + count) % count;
  renderMedia(delta);
}

function updateDomain(index: number, animate: boolean) {
  const domain = domains[wrappedIndex(index)];
  if (!domain) return;
  stopCarousel();
  currentIndex = wrappedIndex(index);
  current = domain;
  lastOrb = orbs[currentIndex];
  mode = "image";
  imageIndex = 0;
  carouselPaused = false;
  setActive(currentIndex);
  orbs.forEach((orb, orbIndex) => orb.classList.toggle("selected", orbIndex === currentIndex));
  $("#d-title").textContent = domain.title;
  $("#d-en").textContent = domain.en;
  $("#d-tag").textContent = domain.tag;
  $("#d-summary").textContent = domain.summary;
  $("#media-domain").textContent = `${String(currentIndex + 1).padStart(2, "0")} / ${domain.en}`;
  $("#d-position").textContent = `${String(currentIndex + 1).padStart(2, "0")} / ${String(domains.length).padStart(2, "0")}`;
  $("#d-points").replaceChildren(
    ...domain.highlights.map((text) => {
      const item = document.createElement("li");
      item.textContent = text;
      return item;
    }),
  );
  buildThumbs();
  updateCarouselButton();
  renderMedia();
  $(".panel-info").scrollTop = 0;
  if (animate && !motionQuery.matches && !motionPaused) {
    $(".panel-info").animate(
      [{ opacity: 0.35, transform: "translateX(16px)" }, { opacity: 1, transform: "translateX(0)" }],
      { duration: 420, easing: "cubic-bezier(0.16, 1, 0.3, 1)" },
    );
  }
}

function openDetail(index: number) {
  const domain = domains[index];
  if (!domain) return;
  stopTour();
  window.clearTimeout(interactionTimer);
  overlay.hidden = false;
  document.body.classList.add("locked", "detail-open");
  screen.inert = true;
  updateDomain(index, false);
  const orbRect = orbs[index]!.getBoundingClientRect();
  const panelRect = panel.getBoundingClientRect();
  const triggerX = orbRect.left + orbRect.width / 2;
  const triggerY = orbRect.top + orbRect.height / 2;
  panel.style.setProperty("--origin-x", `${triggerX - panelRect.left}px`);
  panel.style.setProperty("--origin-y", `${triggerY - panelRect.top}px`);
  overlay.style.setProperty("--trigger-x", `${triggerX}px`);
  overlay.style.setProperty("--trigger-y", `${triggerY}px`);
  requestAnimationFrame(() => {
    overlay.classList.add("open");
    startCarousel();
    $<HTMLButtonElement>("#close").focus({ preventScroll: true });
  });
}

function closeDetail() {
  if (!current) return;
  overlay.classList.remove("open");
  document.body.classList.remove("locked", "detail-open");
  screen.inert = false;
  stopCarousel();
  video.pause();
  video.removeAttribute("src");
  video.load();
  current = undefined;
  currentIndex = -1;
  orbs.forEach((orb) => orb.classList.remove("selected"));
  window.setTimeout(() => {
    if (!overlay.classList.contains("open")) overlay.hidden = true;
  }, 420);
  lastOrb?.focus({ preventScroll: true });
  pauseTourForInteraction();
}

function stepDomain(delta: number) {
  if (!current) return;
  updateDomain(currentIndex + delta, true);
}

$<HTMLButtonElement>("#close").addEventListener("click", closeDetail);
overlay.querySelector("[data-close]")?.addEventListener("click", closeDetail);
prev.addEventListener("click", () => stepImage(-1));
next.addEventListener("click", () => stepImage(1));
$<HTMLButtonElement>("#d-prev").addEventListener("click", () => stepDomain(-1));
$<HTMLButtonElement>("#d-next").addEventListener("click", () => stepDomain(1));
tabImage.addEventListener("click", () => {
  if (mode === "image") return;
  mode = "image";
  renderMedia();
});
tabVideo.addEventListener("click", () => {
  if (mode === "video") return;
  mode = "video";
  renderMedia();
});
carouselToggle.addEventListener("click", () => {
  carouselPaused = !carouselPaused;
  updateCarouselButton();
  if (carouselPaused) stopCarousel();
  else startCarousel();
});

let drag: { pointerId: number; startX: number; startY: number; deltaX: number; engaged: boolean } | undefined;

image.addEventListener("pointerdown", (event) => {
  if (mode !== "image" || !current || current.images.length < 2) return;
  drag = { pointerId: event.pointerId, startX: event.clientX, startY: event.clientY, deltaX: 0, engaged: false };
  image.setPointerCapture(event.pointerId);
});

image.addEventListener("pointermove", (event) => {
  if (!drag || drag.pointerId !== event.pointerId) return;
  const deltaX = event.clientX - drag.startX;
  const deltaY = event.clientY - drag.startY;
  if (!drag.engaged && Math.abs(deltaX) > 8 && Math.abs(deltaX) > Math.abs(deltaY)) drag.engaged = true;
  if (!drag.engaged) return;
  drag.deltaX = deltaX;
  image.style.transform = `translate3d(${deltaX * 0.24}px, 0, 0) scale(1.025)`;
  image.style.opacity = String(1 - Math.min(Math.abs(deltaX) / 900, 0.25));
});

function finishDrag(event: PointerEvent) {
  if (!drag || drag.pointerId !== event.pointerId) return;
  const { deltaX, engaged } = drag;
  drag = undefined;
  if (image.hasPointerCapture(event.pointerId)) image.releasePointerCapture(event.pointerId);
  image.style.transform = "";
  image.style.opacity = "";
  if (engaged && Math.abs(deltaX) > 48) {
    stepImage(deltaX < 0 ? 1 : -1);
  } else if (engaged && !motionQuery.matches) {
    image.animate([{ transform: `translate3d(${deltaX * 0.24}px, 0, 0)` }, { transform: "translate3d(0, 0, 0)" }], { duration: 220, easing: "ease-out" });
  }
}

image.addEventListener("pointerup", finishDrag);
image.addEventListener("pointercancel", finishDrag);

let quitArmedAt = 0;

function trapDetailFocus(event: KeyboardEvent) {
  const focusable = Array.from(panel.querySelectorAll<HTMLElement>("button:not([hidden]):not([disabled]), video[controls]:not([hidden]), [tabindex='0']"))
    .filter((element) => element.getClientRects().length > 0);
  const first = focusable[0];
  const last = focusable[focusable.length - 1];
  if (!first || !last) return;
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}

window.addEventListener("keydown", (event) => {
  if (event.key === "Escape") {
    if (current) {
      closeDetail();
      quitArmedAt = 0;
      return;
    }
    const now = Date.now();
    if (quitArmedAt && now - quitArmedAt < 1800) {
      if (native) void Showcase.quit();
      else showToast("浏览器预览模式可直接关闭标签页");
      return;
    }
    quitArmedAt = now;
    showToast("再次按 Esc 退出展厅");
    return;
  }

  if (current && event.key === "Tab") {
    trapDetailFocus(event);
    return;
  }

  if (!event.metaKey && !event.ctrlKey && !event.altKey) {
    if (event.key.toLowerCase() === "f") {
      event.preventDefault();
      void toggleFullscreen();
      return;
    }
    if (event.key.toLowerCase() === "m") {
      event.preventDefault();
      setMotionPaused(!motionUserPaused);
      return;
    }
    if (event.key.toLowerCase() === "a") {
      event.preventDefault();
      $<HTMLButtonElement>("#tour-toggle").click();
      return;
    }
  }

  if (current) {
    if (mode !== "image") return;
    if (event.key === "ArrowLeft") {
      event.preventDefault();
      stepImage(-1);
    } else if (event.key === "ArrowRight") {
      event.preventDefault();
      stepImage(1);
    }
    return;
  }

  if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
    event.preventDefault();
    setActive(activeIndex + (event.key === "ArrowRight" ? 1 : -1));
    orbs[activeIndex]?.focus({ preventScroll: true });
    pauseTourForInteraction();
  } else if (event.key === "Enter" && !(document.activeElement instanceof HTMLButtonElement)) {
    openDetail(activeIndex);
  }
});

document.addEventListener("visibilitychange", () => {
  if (document.hidden) {
    stopTour();
    stopCarousel();
    video.pause();
  } else {
    startTour();
    startCarousel();
  }
});

window.setTimeout(() => {
  domains.forEach((domain) => {
    domain.images.forEach((source) => {
      new Image().src = source;
    });
  });
}, 900);

setActive(0);
updateTourButton();
updateCarouselButton();
setMotionPaused(false);
