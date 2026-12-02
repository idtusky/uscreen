// The showcase: five glass orbs on a ring, a live HUD fed by Go, and a
// detail page with images and a video. Everything users can touch lives
// here; the app's data and its once-a-second pulse come from main.go.

import { Showcase, events } from "./mygo";
import type { Domain, Overview, Pulse } from "./mygo";
import { startBackground } from "./background";

const $ = <T extends HTMLElement = HTMLElement>(selector: string) =>
  document.querySelector<T>(selector)!;

startBackground($<HTMLCanvasElement>("#bg"));

/* ---------------- top and footer ---------------- */

const overview: Overview = await Showcase.overview();
$("#title").textContent = overview.title;
$("#subtitle").textContent = overview.subtitle;

const ticker = $("#ticker-text");
const newsLine = overview.news.join("　·　");
ticker.textContent = `${newsLine}　·　${newsLine}　·　`;

const number = new Intl.NumberFormat("zh-CN");

function paintPulse(p: Pulse) {
  $("#clock").textContent = p.clock;
  $("#date").textContent = p.date;
  $("#online").textContent = number.format(p.online);
  $("#visits").textContent = number.format(p.visits);
  $("#sync").textContent = `${p.sync.toFixed(2)}%`;
}

paintPulse(await Showcase.now());
events.pulse.on(paintPulse);

/* ---------------- the orbs ---------------- */

const domains: Domain[] = await Showcase.domains();
const orbList = $("#orbs");

function splitTitle(title: string): string {
  if (title.length <= 2) return title;
  const half = Math.ceil(title.length / 2);
  return `${title.slice(0, half)}<br>${title.slice(half)}`;
}

const orbs: HTMLButtonElement[] = domains.map((domain, index) => {
  const item = document.createElement("button");
  item.type = "button";
  item.className = `orb-item p${index}`;
  item.setAttribute("aria-label", `${domain.title}，${domain.tag}，查看详情`);
  item.innerHTML = `
    <span class="orb" style="--art:url('${domain.images[0]}')">
      <span class="orb-ring"></span>
      <span class="orb-label">${splitTitle(domain.title)}</span>
    </span>
    <span class="orb-tag">“${domain.tag}”</span>`;
  item.addEventListener("click", () => openDetail(index));
  orbList.append(item);
  return item;
});

// Attract mode: a hint of what is touchable, until the first touch.
let attractTimer: number | undefined;
let attractAt = 0;

function cycleAttract() {
  orbs.forEach((orb) => orb.classList.remove("active"));
  orbs[attractAt % orbs.length]!.classList.add("active");
  attractAt++;
}

function startAttract() {
  attractTimer = window.setTimeout(() => {
    cycleAttract();
    attractTimer = window.setInterval(cycleAttract, 3400);
  }, 1600);
}

function stopAttract() {
  window.clearTimeout(attractTimer);
  window.clearInterval(attractTimer);
  attractTimer = undefined;
  orbs.forEach((orb) => orb.classList.remove("active"));
}

const stopAttractOnce = () => stopAttract();
window.addEventListener("pointerdown", stopAttractOnce, { once: true });
window.addEventListener("keydown", stopAttractOnce, { once: true });
startAttract();

/* ---------------- detail overlay ---------------- */

const overlay = $("#overlay");
const image = $<HTMLImageElement>("#d-image");
const video = $<HTMLVideoElement>("#d-video");
const thumbs = $("#thumbs");
const counter = $("#counter");
const prev = $<HTMLButtonElement>("#prev");
const next = $<HTMLButtonElement>("#next");
const tabImage = $<HTMLButtonElement>("#tab-img");
const tabVideo = $<HTMLButtonElement>("#tab-video");
const toast = $("#toast");

type Mode = "image" | "video";
let current: Domain | undefined;
let mode: Mode = "image";
let imageIndex = 0;
let lastOrb: HTMLButtonElement | undefined;

// Carousel: images advance on their own every 5s, looping back via
// stepImage's wrap-around. Manual picks reset the clock so the viewer
// isn't jumped right after choosing. One image or video mode: no timer.
const CAROUSEL_MS = 5000;
let carouselTimer: number | undefined;

function startCarousel() {
  stopCarousel();
  if (!current || mode !== "image" || current.images.length <= 1) return;
  carouselTimer = window.setInterval(() => stepImage(1), CAROUSEL_MS);
}

function stopCarousel() {
  window.clearInterval(carouselTimer);
  carouselTimer = undefined;
}

function openDetail(index: number) {
  const domain = domains[index];
  if (!domain) return;
  stopAttract();
  current = domain;
  lastOrb = orbs[index];
  mode = "image";
  imageIndex = 0;

  $("#d-title").textContent = domain.title;
  $("#d-en").textContent = domain.en;
  $("#d-tag").textContent = domain.tag;
  $("#d-summary").textContent = domain.summary;
  $("#d-points").replaceChildren(
    ...domain.highlights.map((text) => {
      const li = document.createElement("li");
      li.textContent = text;
      return li;
    }),
  );

  buildThumbs();
  renderMedia();

  overlay.hidden = false;
  requestAnimationFrame(() => overlay.classList.add("open"));
  $("#close").focus({ preventScroll: true });
}

function buildThumbs() {
  thumbs.replaceChildren();
  if (!current) return;
  current.images.forEach((src, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.setAttribute("aria-label", `第 ${index + 1} 张图片`);
    const img = document.createElement("img");
    img.src = src;
    img.alt = "";
    button.append(img);
    button.addEventListener("click", () => {
      imageIndex = index;
      renderMedia();
      startCarousel();
    });
    thumbs.append(button);
  });
}

function renderMedia() {
  if (!current) return;

  const isImage = mode === "image";
  image.hidden = !isImage;
  video.hidden = isImage;
  thumbs.hidden = !isImage;
  counter.hidden = !isImage;
  prev.hidden = !isImage;
  next.hidden = !isImage;
  tabImage.classList.toggle("on", isImage);
  tabVideo.classList.toggle("on", !isImage);

  if (isImage) {
    video.pause();
    image.src = current.images[imageIndex] ?? "";
    counter.textContent = `${imageIndex + 1} / ${current.images.length}`;
    thumbs.querySelectorAll("button").forEach((button, index) => {
      button.classList.toggle("on", index === imageIndex);
    });
    startCarousel();
    return;
  }

  stopCarousel();
  counter.hidden = true;
  if (!video.src) video.src = current.video;
  video.play().catch(() => {
    // Autoplay may be refused; the controls stay, so the user can start it.
  });
}

function stepImage(delta: number) {
  if (!current || mode !== "image") return;
  const count = current.images.length;
  imageIndex = (imageIndex + delta + count) % count;
  renderMedia();
}

function closeDetail() {
  overlay.classList.remove("open");
  document.body.classList.remove("locked");
  stopCarousel();
  video.pause();
  video.removeAttribute("src");
  video.load();
  current = undefined;
  window.setTimeout(() => {
    if (!overlay.classList.contains("open")) overlay.hidden = true;
  }, 280);
  lastOrb?.focus({ preventScroll: true });
}

$("#close").addEventListener("click", closeDetail);
overlay.querySelector("[data-close]")?.addEventListener("click", closeDetail);
prev.addEventListener("click", () => {
  stepImage(-1);
  startCarousel();
});
next.addEventListener("click", () => {
  stepImage(1);
  startCarousel();
});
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

/* ---------------- keyboard: Esc, arrows, quit ---------------- */

let quitArmedAt = 0;
let toastTimer = 0;

function showQuitHint() {
  toast.classList.add("show");
  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => toast.classList.remove("show"), 2000);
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
      void Showcase.quit();
      return;
    }
    quitArmedAt = now;
    showQuitHint();
    return;
  }

  if (!current || mode !== "image") return;
  if (event.key === "ArrowLeft") {
    event.preventDefault();
    stepImage(-1);
    startCarousel();
  } else if (event.key === "ArrowRight") {
    event.preventDefault();
    stepImage(1);
    startCarousel();
  }
});
