#!/usr/bin/env node
// uscreen verification helper.
//
// Zero npm dependencies. Starts the Vite browser preview, owns a headless
// Chrome instance, drives it over the Chrome DevTools Protocol, captures
// evidence, and tears down only the processes this run started.
//
// Run `node verify.mjs --help` for the command list.

import { spawn, spawnSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const SCRIPT_DIR = path.dirname(fileURLToPath(import.meta.url));
const REPO = path.resolve(SCRIPT_DIR, "../../../..");
const VERIFY_ROOT = path.join(REPO, ".verify");
const RUNS_DIR = path.join(VERIFY_ROOT, "runs");
const EVIDENCE_DIR = path.join(VERIFY_ROOT, "evidence");
const CURRENT_FILE = path.join(VERIFY_ROOT, "current");
const DEFAULT_PORT = 5173;
const DEFAULT_WIDTH = 1600;
const DEFAULT_HEIGHT = 1000;

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function fail(message, code = 1) {
  process.stderr.write(`verify: ${message}\n`);
  process.exit(code);
}

function parseArgv(argv) {
  const positional = [];
  const flags = {};
  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    if (!arg.startsWith("--")) {
      positional.push(arg);
      continue;
    }
    const eq = arg.indexOf("=");
    if (eq !== -1) {
      flags[arg.slice(2, eq)] = arg.slice(eq + 1);
      continue;
    }
    const key = arg.slice(2);
    const next = argv[i + 1];
    if (next !== undefined && !next.startsWith("--")) {
      flags[key] = next;
      i += 1;
    } else {
      flags[key] = true;
    }
  }
  return { positional, flags };
}

function stamp() {
  const d = new Date();
  const p = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}${p(d.getSeconds())}`;
}

function resolveId(flags) {
  if (typeof flags.id === "string") return flags.id;
  if (process.env.USCREEN_VERIFY_ID) return process.env.USCREEN_VERIFY_ID;
  if (fs.existsSync(CURRENT_FILE)) {
    const id = fs.readFileSync(CURRENT_FILE, "utf8").trim();
    if (id) return id;
  }
  fail("no run id. Pass --id <id>, set USCREEN_VERIFY_ID, or run launch first.");
}

function runDir(id) {
  return path.join(RUNS_DIR, id);
}
function evidenceDir(id) {
  return path.join(EVIDENCE_DIR, id);
}
function statePath(id) {
  return path.join(runDir(id), "state.json");
}
function readState(id) {
  const file = statePath(id);
  if (!fs.existsSync(file)) fail(`no state at ${path.relative(REPO, file)}. Was run ${id} launched?`);
  return JSON.parse(fs.readFileSync(file, "utf8"));
}
function writeState(state) {
  fs.writeFileSync(statePath(state.id), `${JSON.stringify(state, null, 2)}\n`);
}

function record(id, argv, extra = {}) {
  fs.mkdirSync(evidenceDir(id), { recursive: true });
  fs.appendFileSync(
    path.join(evidenceDir(id), "actions.log"),
    `${JSON.stringify({ at: new Date().toISOString(), argv, ...extra })}\n`,
  );
}

function git(args) {
  const result = spawnSync("git", args, { cwd: REPO, encoding: "utf8" });
  return result.status === 0 ? result.stdout.trim() : "";
}

function alive(pid) {
  if (!pid) return false;
  try {
    process.kill(pid, 0);
    return true;
  } catch {
    return false;
  }
}

function groupAlive(pgid) {
  if (!pgid) return false;
  try {
    process.kill(-pgid, 0);
    return true;
  } catch {
    return false;
  }
}

// `ps` can be blocked by the harness sandbox (EPERM); pgrep and lsof are not.
function pidsInGroup(pgid) {
  const result = spawnSync("pgrep", ["-g", String(pgid)], { encoding: "utf8" });
  if (result.status !== 0) return [];
  return (result.stdout || "")
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean)
    .map(Number);
}

function cwdOf(pid) {
  const result = spawnSync("lsof", ["-a", "-p", String(pid), "-d", "cwd", "-Fn"], { encoding: "utf8" });
  const line = (result.stdout || "").split("\n").find((entry) => entry.startsWith("n"));
  return line ? line.slice(1) : "";
}

function listeners(port) {
  const result = spawnSync("lsof", ["-nP", `-iTCP:${port}`, "-sTCP:LISTEN", "-t"], { encoding: "utf8" });
  return (result.stdout || "")
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean)
    .map(Number);
}

function readTail(file, lines = 25) {
  try {
    return fs.readFileSync(file, "utf8").split("\n").slice(-lines).join("\n");
  } catch {
    return "";
  }
}

function findChrome() {
  if (process.env.USCREEN_VERIFY_CHROME) return process.env.USCREEN_VERIFY_CHROME;
  const candidates = [
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
    "/Applications/Chromium.app/Contents/MacOS/Chromium",
    "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
  ];
  for (const candidate of candidates) {
    if (fs.existsSync(candidate)) return candidate;
  }
  for (const name of ["google-chrome", "chromium", "chromium-browser", "msedge"]) {
    const which = spawnSync("which", [name], { encoding: "utf8" });
    if (which.status === 0 && which.stdout.trim()) return which.stdout.trim();
  }
  const caches = [
    path.join(process.env.HOME || "", "Library/Caches/ms-playwright"),
    path.join(process.env.HOME || "", ".cache/ms-playwright"),
  ];
  for (const cache of caches) {
    if (!fs.existsSync(cache)) continue;
    for (const entry of fs.readdirSync(cache)) {
      if (!entry.startsWith("chromium-")) continue;
      const base = path.join(cache, entry, "chrome-mac-arm64", "Google Chrome for Testing.app", "Contents", "MacOS", "Google Chrome for Testing");
      if (fs.existsSync(base)) return base;
      const linuxBase = path.join(cache, entry, "chrome-linux", "chrome");
      if (fs.existsSync(linuxBase)) return linuxBase;
    }
  }
  return "";
}

// ---------- Chrome DevTools Protocol ----------

async function listTargets(chromePort) {
  const response = await fetch(`http://127.0.0.1:${chromePort}/json/list`);
  if (!response.ok) throw new Error(`/json/list answered ${response.status}`);
  return response.json();
}

async function pageTarget(state) {
  const targets = await listTargets(state.chromePort);
  return (
    targets.find((t) => t.type === "page" && t.url.startsWith(state.url)) ||
    targets.find((t) => t.type === "page") ||
    null
  );
}

// Headless Chrome may leave a chrome://settings/help tab in front, which makes
// the preview tab document.hidden === true: preview Pulse stops, the tour stops
// and requestAnimationFrame is throttled. Bring our own page to the front
// before every interaction and check.
async function activateOurPage(state) {
  try {
    const targets = await listTargets(state.chromePort);
    const target = targets.find((t) => t.type === "page" && t.url.startsWith(state.url));
    if (target) {
      await fetch(`http://127.0.0.1:${state.chromePort}/json/activate/${target.id}`, { signal: AbortSignal.timeout(2000) });
    }
  } catch {
    // activation is best effort; the caller's CDP call will report a real outage
  }
}

async function closeStrayPages(state) {
  try {
    const targets = await listTargets(state.chromePort);
    for (const target of targets) {
      if (target.type !== "page") continue;
      if (target.url.startsWith(state.url)) continue;
      if (target.url === "about:blank" || target.url.startsWith("chrome://")) {
        await fetch(`http://127.0.0.1:${state.chromePort}/json/close/${target.id}`, { signal: AbortSignal.timeout(2000) });
      }
    }
  } catch {
    // best effort
  }
}

function connect(wsUrl) {
  return new Promise((resolve, reject) => {
    const ws = new WebSocket(wsUrl);
    let nextId = 0;
    const pending = new Map();
    const timer = setTimeout(() => reject(new Error("WebSocket open timed out")), 10000);
    ws.onopen = () => {
      clearTimeout(timer);
      resolve({
        send(method, params = {}) {
          return new Promise((res, rej) => {
            const id = ++nextId;
            const timeout = setTimeout(() => {
              if (pending.has(id)) {
                pending.delete(id);
                rej(new Error(`CDP timeout: ${method}`));
              }
            }, 30000);
            timeout.unref?.();
            pending.set(id, { res, rej, timeout });
            ws.send(JSON.stringify({ id, method, params }));
          });
        },
        close() {
          try {
            ws.close();
          } catch {
            /* ignore */
          }
        },
      });
    };
    ws.onerror = () => {
      clearTimeout(timer);
      reject(new Error("WebSocket connection failed"));
    };
    ws.onmessage = (event) => {
      let message;
      try {
        message = JSON.parse(String(event.data));
      } catch {
        return;
      }
      if (message.id && pending.has(message.id)) {
        const { res, rej, timeout } = pending.get(message.id);
        clearTimeout(timeout);
        pending.delete(message.id);
        if (message.error) rej(new Error(`${message.error.message || "CDP error"} (${message.error.code})`));
        else res(message.result);
      }
    };
    ws.onclose = () => {
      for (const { rej, timeout } of pending.values()) {
        clearTimeout(timeout);
        rej(new Error("CDP socket closed"));
      }
      pending.clear();
    };
  });
}

async function evaluate(conn, expression) {
  const result = await conn.send("Runtime.evaluate", {
    expression,
    awaitPromise: true,
    returnByValue: true,
    userGesture: true,
  });
  if (result.exceptionDetails) {
    const description = result.exceptionDetails.exception?.description || result.exceptionDetails.text;
    throw new Error(`page evaluation failed: ${description}`);
  }
  return result.result?.value;
}

async function withPage(state, fn) {
  if (!state.chromePort) throw new Error("run has no browser (launched with --no-browser?)");
  await activateOurPage(state);
  const target = await pageTarget(state);
  if (!target) throw new Error("no page target found in the headless browser");
  const conn = await connect(target.webSocketDebuggerUrl);
  try {
    return await fn(conn);
  } finally {
    conn.close();
  }
}

// Let pending requestAnimationFrame callbacks run (openDetail adds its .open
// class and moves focus in a rAF) before a summary is taken.
async function settleFrame(conn) {
  try {
    await evaluate(
      conn,
      `new Promise((resolve) => {
        const timer = setTimeout(() => resolve("timeout"), 1500);
        requestAnimationFrame(() => requestAnimationFrame(() => { clearTimeout(timer); resolve("frame"); }));
      })`,
    );
  } catch {
    // a missing frame must not hide the real result of the action
  }
}

const PROBE = String.raw`(() => {
  const el = (s) => document.querySelector(s);
  const txt = (s) => (el(s)?.textContent ?? "").replace(/\s+/g, " ").trim();
  const orbs = Array.from(document.querySelectorAll("#orbs .orb-item"));
  const overlay = el("#overlay");
  const img = el("#d-image");
  const vid = el("#d-video");
  const ae = document.activeElement;
  const tab = (e) => e ? e.getAttribute("aria-selected") : null;
  const thumbButtons = Array.from(document.querySelectorAll("#thumbs button"));
  return {
    url: location.href,
    docTitle: document.title,
    readyState: document.readyState,
    viewport: { width: innerWidth, height: innerHeight, dpr: devicePixelRatio },
    headline: txt("#title"),
    subheadline: txt("#subtitle"),
    activeIndex: txt("#active-index"),
    coreActive: txt("#core-active"),
    orbs: orbs.map((o) => ({
      label: o.getAttribute("aria-label"),
      active: o.classList.contains("active"),
      selected: o.classList.contains("selected"),
      title: (o.querySelector(".orb-label")?.textContent ?? "").replace(/\s+/g, ""),
      tag: o.querySelector(".orb-tag")?.textContent ?? "",
      en: o.querySelector(".orb-en")?.textContent ?? "",
    })),
    overlay: {
      hidden: overlay?.hidden ?? null,
      open: overlay?.classList.contains("open") ?? null,
      bodyLocked: document.body.classList.contains("locked"),
    },
    detail: {
      title: txt("#d-title"),
      en: txt("#d-en"),
      tag: txt("#d-tag"),
      summary: txt("#d-summary"),
      position: txt("#d-position"),
      mediaDomain: txt("#media-domain"),
      points: Array.from(document.querySelectorAll("#d-points li")).map((li) => li.textContent.trim()),
      counter: txt("#counter"),
      image: img ? {
        src: img.getAttribute("src"),
        alt: img.getAttribute("alt"),
        hidden: img.hidden,
        naturalWidth: img.naturalWidth,
        naturalHeight: img.naturalHeight,
      } : null,
      video: vid ? {
        src: vid.getAttribute("src"),
        hidden: vid.hidden,
        paused: vid.paused,
        currentTime: Math.round(vid.currentTime * 100) / 100,
        duration: Number.isFinite(vid.duration) ? Math.round(vid.duration * 100) / 100 : null,
        readyState: vid.readyState,
        error: vid.error ? vid.error.code : null,
      } : null,
      thumbnails: thumbButtons.map((b) => ({ label: b.getAttribute("aria-label"), current: b.getAttribute("aria-current") })),
      tabs: {
        image: tab(el("#tab-img")),
        video: tab(el("#tab-video")),
      },
      prevHidden: el("#prev")?.hidden ?? null,
      nextHidden: el("#next")?.hidden ?? null,
      carouselLabel: el("#carousel-toggle")?.getAttribute("aria-label") ?? null,
      carouselPlaying: el("#carousel-progress")?.classList.contains("playing") ?? null,
    },
    ticker: txt("#ticker-text").slice(0, 240),
    tickerLength: (el("#ticker-text")?.textContent ?? "").length,
    metrics: { clock: txt("#clock"), date: txt("#date"), online: txt("#online"), visits: txt("#visits"), sync: txt("#sync") },
    toast: { text: txt("#toast-text"), shown: el("#toast")?.classList.contains("show") ?? null },
    tour: { pressed: el("#tour-toggle")?.getAttribute("aria-pressed") ?? null },
    motion: { paused: document.body.classList.contains("motion-paused"), label: el("#motion-toggle")?.getAttribute("aria-label") ?? null },
    fullscreenElement: document.fullscreenElement ? (document.fullscreenElement.id || document.fullscreenElement.tagName) : null,
    activeElement: ae ? { tag: ae.tagName, id: ae.id || null, ariaLabel: ae.getAttribute("aria-label") || null, text: (ae.textContent || "").replace(/\s+/g, " ").trim().slice(0, 80) } : null,
  };
})()`;

async function probe(state) {
  return withPage(state, (conn) => evaluate(conn, PROBE));
}

async function pageSummary(state) {
  const p = await probe(state);
  return {
    url: p.url,
    activeIndex: p.activeIndex,
    coreActive: p.coreActive,
    activeOrb: p.orbs.find((o) => o.active)?.label ?? null,
    overlayOpen: p.overlay.open,
    detailTitle: p.overlay.open ? p.detail.title : null,
    imageCounter: p.overlay.open ? p.detail.counter : null,
    videoHidden: p.overlay.open ? p.detail.video?.hidden ?? null : null,
    toast: p.toast.text,
    activeElement: p.activeElement,
  };
}

async function pageReady(state) {
  await activateOurPage(state);
  const target = await pageTarget(state);
  if (!target) return false;
  const conn = await connect(target.webSocketDebuggerUrl);
  try {
    const value = await evaluate(
      conn,
      `JSON.stringify({ ready: document.readyState, orbs: document.querySelectorAll("#orbs button").length, url: location.href })`,
    );
    const parsed = JSON.parse(value);
    return parsed.ready === "complete" && parsed.orbs === 5 && parsed.url.startsWith(state.url);
  } catch {
    return false;
  } finally {
    conn.close();
  }
}

async function waitReady(state, timeoutMs = 45000) {
  const deadline = Date.now() + timeoutMs;
  let lastError = "";
  while (Date.now() < deadline) {
    try {
      if (await pageReady(state)) return;
    } catch (error) {
      lastError = error.message;
    }
    await sleep(350);
  }
  throw new Error(`page not ready after ${timeoutMs}ms${lastError ? `: ${lastError}` : ""}`);
}

async function startChrome(state, width, height) {
  const chrome = findChrome();
  if (!chrome) fail("no Chrome/Chromium found. Set USCREEN_VERIFY_CHROME to a Chrome executable.");
  const profile = path.join(runDir(state.id), "chrome-profile");
  fs.mkdirSync(profile, { recursive: true });
  const logFile = path.join(runDir(state.id), "chrome.log");
  const fd = fs.openSync(logFile, "a");
  const args = [
    "--headless=new",
    `--user-data-dir=${profile}`,
    "--remote-debugging-port=0",
    "--remote-allow-origins=*",
    "--no-first-run",
    "--no-default-browser-check",
    "--disable-extensions",
    "--disable-component-update",
    "--disable-sync",
    "--disable-background-networking",
    "--no-sandbox",
    "--disable-gpu",
    "--hide-scrollbars",
    "--mute-audio",
    `--window-size=${width},${height}`,
    "--force-device-scale-factor=1",
    "--autoplay-policy=no-user-gesture-required",
    "about:blank",
  ];
  const child = spawn(chrome, args, { cwd: REPO, detached: true, stdio: ["ignore", fd, fd] });
  fs.closeSync(fd);
  child.unref();
  state.chromePid = child.pid;
  state.chrome = chrome;
  state.chromeLog = logFile;
  state.chromeLogFdOpen = false;
  writeState(state); // cleanup can find the browser even if the DevTools port never appears

  const portFile = path.join(profile, "DevToolsActivePort");
  const deadline = Date.now() + 20000;
  while (Date.now() < deadline) {
    if (fs.existsSync(portFile)) {
      const first = fs.readFileSync(portFile, "utf8").split("\n")[0];
      if (first && /^\d+$/.test(first.trim())) {
        state.chromePort = Number(first.trim());
        break;
      }
    }
    if (!alive(child.pid)) break;
    await sleep(150);
  }
  if (!state.chromePort) {
    fail(`Chrome did not expose a DevTools port. See ${path.relative(REPO, logFile)}`);
  }
  writeState(state);

  // Navigate the initial about:blank tab to the preview.
  let navigated = false;
  const navDeadline = Date.now() + 15000;
  while (Date.now() < navDeadline && !navigated) {
    try {
      const target = (await listTargets(state.chromePort)).find((t) => t.type === "page");
      if (target) {
        const conn = await connect(target.webSocketDebuggerUrl);
        try {
          await conn.send("Page.navigate", { url: state.url });
          navigated = true;
        } finally {
          conn.close();
        }
      }
    } catch {
      // Chrome is still starting; retry.
    }
    if (!navigated) await sleep(200);
  }
  if (!navigated) throw new Error("could not navigate the headless browser to the preview");
  await closeStrayPages(state);
  await activateOurPage(state);
}

// ---------- commands ----------

async function cmdLaunch(flags) {
  const id = typeof flags.id === "string" ? flags.id : process.env.USCREEN_VERIFY_ID || `uscreen-${stamp()}`;
  const port = Number(flags.port ?? DEFAULT_PORT);
  const width = Number(flags.width ?? DEFAULT_WIDTH);
  const height = Number(flags.height ?? DEFAULT_HEIGHT);

  if (fs.existsSync(statePath(id))) {
    fail(`run ${id} already has state. Clean it up first: node ${path.relative(process.cwd(), fileURLToPath(import.meta.url))} cleanup --id ${id}`);
  }
  if (!fs.existsSync(path.join(REPO, "node_modules", "vite"))) {
    fail(`node_modules/vite is missing. Run \`bun install\` in ${REPO} first.`);
  }
  const busy = listeners(port);
  if (busy.length) {
    fail(
      `port ${port} is already listening (pid ${busy.join(", ")}). Another dev server (bun run dev / dev:web) is running. Do not double-drive it; stop that instance first.`,
    );
  }

  fs.mkdirSync(runDir(id), { recursive: true });
  fs.mkdirSync(evidenceDir(id), { recursive: true });

  const logFile = path.join(runDir(id), "vite.log");
  const fd = fs.openSync(logFile, "a");
  const env = { ...process.env, BROWSER: "none", NO_COLOR: "1" };
  const child = spawn("bun", ["run", "dev:web"], { cwd: REPO, env, detached: true, stdio: ["ignore", fd, fd] });
  fs.closeSync(fd);
  child.unref();

  const state = {
    id,
    repo: REPO,
    url: `http://127.0.0.1:${port}/`,
    port,
    pid: child.pid,
    startedAt: new Date().toISOString(),
    head: git(["rev-parse", "HEAD"]),
    dirtyFiles: git(["status", "--porcelain"]).split("\n").filter(Boolean).length,
    viteLog: logFile,
    chromePid: null,
    chromePort: null,
    chrome: null,
  };
  writeState(state);
  fs.writeFileSync(CURRENT_FILE, `${id}\n`);

  // Wait until Vite answers HTTP 200 on the IPv4 address the app uses.
  const deadline = Date.now() + 45000;
  let up = false;
  while (Date.now() < deadline) {
    if (!alive(child.pid) && !groupAlive(child.pid)) break;
    try {
      const response = await fetch(state.url, { signal: AbortSignal.timeout(1500) });
      if (response.status === 200) {
        up = true;
        break;
      }
    } catch {
      // not up yet
    }
    await sleep(300);
  }
  if (!up) {
    const tail = readTail(logFile, 30);
    fail(`Vite did not answer ${state.url}. Vite log tail:\n${tail}\nState is kept; run cleanup --id ${id}.`);
  }

  process.stdout.write(`launch: vite pid ${child.pid} on ${state.url}\n`);
  process.stdout.write(`launch: run id ${id}\n`);
  record(id, ["launch", `--id ${id}`], { pid: child.pid, head: state.head, dirtyFiles: state.dirtyFiles });

  if (flags["no-browser"] === true) {
    process.stdout.write("launch: --no-browser set, skipped headless Chrome\n");
    return;
  }
  await startChrome(state, width, height);
  try {
    await waitReady(state);
  } catch (error) {
    const tail = readTail(logFile, 10);
    fail(`${error.message}\nVite log tail:\n${tail}\nState is kept; run cleanup --id ${id}.`);
  }
  writeState(state);
  process.stdout.write(`launch: headless Chrome pid ${state.chromePid}, CDP port ${state.chromePort}\n`);
  process.stdout.write("launch: ready (title uscreen · 企业数字展厅, 5 domain orbs rendered)\n");
}

async function cmdDoctor(flags) {
  const id = resolveId(flags);
  const results = [];
  const add = (ok, label, detail) => results.push({ ok, label, detail });
  const warn = (label, detail) => results.push({ ok: true, warn: true, label, detail });

  if (!fs.existsSync(statePath(id))) fail(`doctor: no state for run ${id}`);
  const state = readState(id);

  add(alive(state.pid) || groupAlive(state.pid), "vite process", `pid ${state.pid} ${alive(state.pid) ? "alive" : "gone"}`);

  const portPids = listeners(state.port);
  const groupPids = pidsInGroup(state.pid);
  const portIsOurs =
    portPids.length > 0 &&
    (groupPids.length > 0
      ? portPids.every((pid) => groupPids.includes(pid))
      : portPids.every((pid) => cwdOf(pid) === REPO));
  add(
    portIsOurs,
    "port owner",
    `127.0.0.1:${state.port} listener pid ${portPids.join(",") || "none"} (our process group ${state.pid}: ${groupPids.join(",") || "none"})`,
  );

  let httpOk = false;
  let body = "";
  try {
    const response = await fetch(state.url, { signal: AbortSignal.timeout(3000) });
    httpOk = response.status === 200;
    body = await response.text();
  } catch {
    body = "";
  }
  add(httpOk, "http 200", state.url);
  add(body.includes("<title>uscreen · 企业数字展厅</title>") && body.includes('id="orbs"'), "served page identity", "title + #orbs container in index.html");

  const headNow = git(["rev-parse", "HEAD"]);
  if (state.head && headNow && state.head !== headNow) {
    warn("build revision", `launched at ${state.head.slice(0, 10)}, HEAD is now ${headNow.slice(0, 10)}; reload before trusting the page`);
  } else {
    add(true, "build revision", `HEAD ${String(state.head).slice(0, 10)} (dirty files at launch: ${state.dirtyFiles})`);
  }

  const chromeAlive = alive(state.chromePid);
  add(chromeAlive, "headless Chrome process", `pid ${state.chromePid ?? "none"}`);
  if (chromeAlive) {
    let version = null;
    try {
      const response = await fetch(`http://127.0.0.1:${state.chromePort}/json/version`, { signal: AbortSignal.timeout(2000) });
      version = await response.json();
    } catch {
      version = null;
    }
    add(!!version, "CDP endpoint", `127.0.0.1:${state.chromePort} ${version?.Browser ?? "unreachable"}`);

    try {
      const p = await probe(state);
      add(p.orbs.length === 5, "5 domain orbs rendered", p.orbs.map((o) => o.title).join(" / "));
      add(p.docTitle === "uscreen · 企业数字展厅", "page title", p.docTitle);
      add(p.overlay.hidden === true && p.overlay.open === false, "home state (detail closed)", `activeIndex ${p.activeIndex}, core ${p.coreActive}`);
      add(p.activeIndex === "01" || p.activeIndex === "02" || p.activeIndex === "03" || p.activeIndex === "04" || p.activeIndex === "05", "active orb index", p.activeIndex);
    } catch (error) {
      add(false, "page probe", error.message);
    }
  }

  for (const r of results) {
    const tag = !r.ok ? "FAIL" : r.warn ? "WARN" : "PASS";
    process.stdout.write(`${tag}  ${r.label}: ${r.detail}\n`);
  }
  const failed = results.filter((r) => !r.ok).length;
  if (failed) {
    process.stdout.write(`doctor: FAILED (${failed} of ${results.length})\n`);
    process.exit(1);
  }
  process.stdout.write(`doctor: OK (${results.length} checks)\n`);
}

async function cmdProbe(flags) {
  const state = readState(resolveId(flags));
  const p = await probe(state);
  process.stdout.write(`${JSON.stringify(p, null, 2)}\n`);
}

async function cmdEval(flags, positional) {
  const state = readState(resolveId(flags));
  const expression = typeof flags.js === "string" ? flags.js : positional[0];
  if (!expression) fail("eval needs --js '<expression>' or a positional expression");
  const value = await withPage(state, (conn) => evaluate(conn, expression));
  process.stdout.write(`${typeof value === "string" ? value : JSON.stringify(value, null, 2)}\n`);
  record(state.id, ["eval", `--js ${expression}`]);
}

const KEYMAP = {
  ArrowLeft: { key: "ArrowLeft", code: "ArrowLeft", vk: 37 },
  ArrowUp: { key: "ArrowUp", code: "ArrowUp", vk: 38 },
  ArrowRight: { key: "ArrowRight", code: "ArrowRight", vk: 39 },
  ArrowDown: { key: "ArrowDown", code: "ArrowDown", vk: 40 },
  Enter: { key: "Enter", code: "Enter", vk: 13, text: "\r" },
  Escape: { key: "Escape", code: "Escape", vk: 27 },
  Tab: { key: "Tab", code: "Tab", vk: 9 },
  Space: { key: " ", code: "Space", vk: 32, text: " " },
};

function keySpec(name) {
  if (KEYMAP[name]) return KEYMAP[name];
  if (/^[a-zA-Z]$/.test(name)) {
    const upper = name.toUpperCase();
    return { key: name, code: `Key${upper}`, vk: upper.charCodeAt(0), text: name };
  }
  if (/^[0-9]$/.test(name)) {
    return { key: name, code: `Digit${name}`, vk: name.charCodeAt(0), text: name };
  }
  return { key: name, code: name, vk: 0 };
}

async function cmdKey(flags, positional) {
  const state = readState(resolveId(flags));
  const name = positional[0];
  if (!name) fail("key needs a key name (ArrowRight, Enter, Escape, Tab, a, m, f ...)");
  const spec = keySpec(name);
  const mods = String(flags.mods ?? "")
    .split(",")
    .map((m) => m.trim().toLowerCase())
    .filter(Boolean);
  let modifierMask = 0;
  if (mods.includes("alt")) modifierMask |= 1;
  if (mods.includes("ctrl") || mods.includes("control")) modifierMask |= 2;
  if (mods.includes("meta") || mods.includes("cmd")) modifierMask |= 4;
  if (mods.includes("shift")) modifierMask |= 8;

  await withPage(state, async (conn) => {
    const base = {
      key: spec.key,
      code: spec.code,
      windowsVirtualKeyCode: spec.vk,
      nativeVirtualKeyCode: spec.vk,
      modifiers: modifierMask,
    };
    await conn.send("Input.dispatchKeyEvent", {
      type: spec.text && modifierMask === 0 ? "keyDown" : "rawKeyDown",
      ...base,
      ...(spec.text ? { text: spec.text, unmodifiedText: spec.text } : {}),
    });
    await conn.send("Input.dispatchKeyEvent", { type: "keyUp", ...base });
    await settleFrame(conn);
  });
  await sleep(120);
  const summary = await pageSummary(state);
  record(state.id, ["key", name, ...(mods.length ? [`--mods ${mods.join(",")}`] : [])], { result: summary });
  process.stdout.write(`${JSON.stringify({ action: `key ${name}${mods.length ? ` (${mods.join("+")})` : ""}`, after: summary })}\n`);
}

async function cmdClick(flags, positional) {
  const state = readState(resolveId(flags));
  const selector = positional[0];
  if (!selector) fail("click needs a CSS selector");
  const nth = Number(flags.nth ?? 0);
  const point = await withPage(state, (conn) =>
    evaluate(
      conn,
      `(() => {
        const all = Array.from(document.querySelectorAll(${JSON.stringify(selector)}));
        const el = all[${nth}];
        if (!el) return { error: "no element matches (${selector.replace(/"/g, '\\"')}) at index ${nth}; found " + all.length };
        el.scrollIntoView({ block: "center", inline: "center" });
        const r = el.getBoundingClientRect();
        if (r.width === 0 || r.height === 0) return { error: "element has no layout box (hidden?)" };
        return { x: r.left + r.width / 2, y: r.top + r.height / 2, width: r.width, height: r.height,
                 label: el.getAttribute("aria-label") || el.id || (el.textContent || "").trim().slice(0, 60), found: all.length };
      })()`,
    ),
  );
  if (point.error) fail(`click: ${point.error}`);
  await withPage(state, async (conn) => {
    await conn.send("Input.dispatchMouseEvent", { type: "mouseMoved", x: point.x, y: point.y });
    await conn.send("Input.dispatchMouseEvent", {
      type: "mousePressed",
      x: point.x,
      y: point.y,
      button: "left",
      buttons: 1,
      clickCount: 1,
    });
    await conn.send("Input.dispatchMouseEvent", {
      type: "mouseReleased",
      x: point.x,
      y: point.y,
      button: "left",
      buttons: 0,
      clickCount: 1,
    });
    await settleFrame(conn);
  });
  await sleep(180);
  const summary = await pageSummary(state);
  record(state.id, ["click", selector, ...(nth ? ["--nth", nth] : [])], { point, result: summary });
  process.stdout.write(`${JSON.stringify({ action: `click ${selector}`, clicked: point, after: summary })}\n`);
}

async function cmdHover(flags, positional) {
  const state = readState(resolveId(flags));
  const selector = positional[0];
  if (!selector) fail("hover needs a CSS selector");
  const nth = Number(flags.nth ?? 0);
  const point = await withPage(state, (conn) =>
    evaluate(
      conn,
      `(() => {
        const all = Array.from(document.querySelectorAll(${JSON.stringify(selector)}));
        const el = all[${nth}];
        if (!el) return { error: "no element matches at index ${nth}; found " + all.length };
        el.scrollIntoView({ block: "center", inline: "center" });
        const r = el.getBoundingClientRect();
        if (r.width === 0 || r.height === 0) return { error: "element has no layout box (hidden?)" };
        return { x: r.left + r.width / 2, y: r.top + r.height / 2, width: r.width, height: r.height,
                 label: el.getAttribute("aria-label") || el.id || (el.textContent || "").trim().slice(0, 60) };
      })()`,
    ),
  );
  if (point.error) fail(`hover: ${point.error}`);
  await withPage(state, async (conn) => {
    await conn.send("Input.dispatchMouseEvent", { type: "mouseMoved", x: point.x, y: point.y });
    await settleFrame(conn);
  });
  await sleep(150);
  const summary = await pageSummary(state);
  record(state.id, ["hover", selector, ...(nth ? ["--nth", nth] : [])], { point, result: summary });
  process.stdout.write(`${JSON.stringify({ action: `hover ${selector}`, hovered: point, after: summary })}\n`);
}

async function cmdDrag(flags, positional) {
  const state = readState(resolveId(flags));
  const [x1, y1, x2, y2] = positional.map(Number);
  if ([x1, y1, x2, y2].some((n) => Number.isNaN(n))) fail("drag needs four numbers: x1 y1 x2 y2");
  await withPage(state, async (conn) => {
    const steps = 14;
    await conn.send("Input.dispatchMouseEvent", { type: "mouseMoved", x: x1, y: y1 });
    await conn.send("Input.dispatchMouseEvent", { type: "mousePressed", x: x1, y: y1, button: "left", buttons: 1, clickCount: 1 });
    for (let i = 1; i <= steps; i += 1) {
      const x = x1 + ((x2 - x1) * i) / steps;
      const y = y1 + ((y2 - y1) * i) / steps;
      await conn.send("Input.dispatchMouseEvent", { type: "mouseMoved", x, y, button: "left", buttons: 1 });
      await sleep(12);
    }
    await conn.send("Input.dispatchMouseEvent", { type: "mouseReleased", x: x2, y: y2, button: "left", buttons: 0, clickCount: 1 });
    await settleFrame(conn);
  });
  await sleep(200);
  const summary = await pageSummary(state);
  record(state.id, ["drag", String(x1), String(y1), String(x2), String(y2)], { result: summary });
  process.stdout.write(`${JSON.stringify({ action: `drag ${x1},${y1} -> ${x2},${y2}`, after: summary })}\n`);
}

async function cmdWait(flags, positional) {
  const state = readState(resolveId(flags));
  const timeout = Number(flags.timeout ?? 5000);
  const expression = typeof flags.js === "string" ? flags.js : null;
  if (expression) {
    const deadlineJs = Date.now() + timeout;
    let ok = false;
    while (Date.now() < deadlineJs) {
      ok = await withPage(state, (conn) => evaluate(conn, expression));
      if (ok) break;
      await sleep(200);
    }
    if (!ok) fail(`wait: --js ${expression} stayed false for ${timeout}ms`);
    process.stdout.write(`wait: --js became truthy\n`);
    return;
  }
  const selector = positional[0];
  if (!selector) fail("wait needs a CSS selector");
  const deadline = Date.now() + timeout;
  let count = 0;
  while (Date.now() < deadline) {
    count = await withPage(state, (conn) =>
      evaluate(conn, `document.querySelectorAll(${JSON.stringify(selector)}).length`),
    );
    if (count > 0) break;
    await sleep(200);
  }
  if (!count) fail(`wait: ${selector} did not appear within ${timeout}ms`);
  process.stdout.write(`wait: ${selector} present (${count} match${count === 1 ? "" : "es"})\n`);
}

function formatAx(nodes) {
  const byId = new Map(nodes.map((n) => [n.nodeId, n]));
  function depth(node) {
    let d = 0;
    let parent = node.parentId && byId.get(node.parentId);
    while (parent) {
      d += 1;
      parent = parent.parentId && byId.get(parent.parentId);
    }
    return d;
  }
  const skip = new Set(["none", "InlineTextBox", "LineBreak"]);
  const lines = [];
  for (const node of nodes) {
    if (node.ignored) continue;
    const role = node.role?.value ?? "";
    const name = (node.name?.value ?? "").replace(/\s+/g, " ").trim();
    if (skip.has(role)) continue;
    if (role === "generic" && !name) continue;
    const indent = "  ".repeat(Math.max(0, depth(node) - 1));
    lines.push(`${indent}${role}${name ? ` "${name}"` : ""}`);
  }
  return lines;
}

async function cmdSnapshot(flags) {
  const state = readState(resolveId(flags));
  const out = typeof flags.out === "string" ? path.resolve(process.cwd(), flags.out) : null;
  const { nodes } = await withPage(state, (conn) => conn.send("Accessibility.getFullAXTree", {}));
  const lines = formatAx(nodes);
  const text = `${lines.join("\n")}\n`;
  if (out) {
    fs.mkdirSync(path.dirname(out), { recursive: true });
    fs.writeFileSync(out, text);
    record(state.id, ["snapshot", "--out", flags.out]);
    process.stdout.write(`snapshot: wrote ${lines.length} AX lines to ${out}\n`);
  } else {
    process.stdout.write(text);
  }
}

async function cmdShot(flags) {
  const state = readState(resolveId(flags));
  const outFlag = flags.out;
  if (typeof outFlag !== "string") fail("shot needs --out <file.png>");
  const out = path.resolve(process.cwd(), outFlag);
  const { data } = await withPage(state, (conn) => conn.send("Page.captureScreenshot", { format: "png" }));
  fs.mkdirSync(path.dirname(out), { recursive: true });
  const buffer = Buffer.from(data, "base64");
  fs.writeFileSync(out, buffer);
  record(state.id, ["shot", "--out", outFlag]);
  process.stdout.write(`shot: wrote ${buffer.length} bytes to ${out}\n`);
}

async function cmdOpen(flags) {
  const state = readState(resolveId(flags));
  await withPage(state, (conn) => conn.send("Page.navigate", { url: state.url }));
  await waitReady(state);
  record(state.id, ["open"]);
  process.stdout.write(`open: navigated to ${state.url}\n`);
}

async function cmdReload(flags) {
  const state = readState(resolveId(flags));
  await withPage(state, async (conn) => {
    await conn.send("Page.reload", { ignoreCache: true });
  });
  await waitReady(state);
  record(state.id, ["reload"]);
  process.stdout.write(`reload: reloaded ${state.url}\n`);
}

async function cmdCleanup(flags) {
  const id = resolveId(flags);
  if (!fs.existsSync(statePath(id))) {
    process.stdout.write(`cleanup: no run state for ${id}; nothing to kill\n`);
    return;
  }
  const state = readState(id);
  const report = [];

  async function killGroup(pgid, marker) {
    if (!pgid) return;
    if (!groupAlive(pgid)) {
      report.push(`already gone: pgid ${pgid}`);
      return;
    }
    // PID reuse guard: the group must still contain one of our own processes.
    // For Vite that is the listener whose cwd is this repo; for Chrome it is
    // the listener on the DevTools port we recorded.
    let ours = false;
    if (marker === "vite") {
      const vitePids = listeners(state.port);
      ours = vitePids.length ? vitePids.some((pid) => cwdOf(pid) === REPO) : true;
    } else if (marker === "chrome") {
      const chromePids = listeners(state.chromePort);
      ours = chromePids.some((pid) => cwdOf(pid) === REPO);
      if (!ours && !chromePids.length) ours = true; // browser already closed its ports; group is still the one we spawned
    }
    if (!ours) {
      report.push(`skipped pgid ${pgid}: no listener matches this run (pid reuse guard)`);
      return;
    }
    try {
      process.kill(-pgid, "SIGTERM");
    } catch {
      /* race */
    }
    const deadline = Date.now() + 4000;
    while (Date.now() < deadline && groupAlive(pgid)) await sleep(150);
    if (groupAlive(pgid)) {
      try {
        process.kill(-pgid, "SIGKILL");
      } catch {
        /* race */
      }
    }
    report.push(`stopped pgid ${pgid}`);
  }

  await killGroup(state.chromePid, "chrome");
  await killGroup(state.pid, "vite");

  const stillListening = listeners(state.port);
  if (stillListening.length) {
    report.push(`WARNING: port ${state.port} still has listeners ${stillListening.join(",")} (not ours to kill)`);
  }

  const dir = runDir(id);
  const resolvedRun = path.resolve(dir);
  if (!resolvedRun.startsWith(path.resolve(RUNS_DIR) + path.sep)) {
    fail(`refusing to delete unexpected path ${resolvedRun}`);
  }
  fs.rmSync(resolvedRun, { recursive: true, force: true });

  if (fs.existsSync(CURRENT_FILE) && fs.readFileSync(CURRENT_FILE, "utf8").trim() === id) {
    const remaining = fs.existsSync(RUNS_DIR)
      ? fs.readdirSync(RUNS_DIR).filter((entry) => fs.existsSync(path.join(RUNS_DIR, entry, "state.json")))
      : [];
    if (remaining.length) fs.writeFileSync(CURRENT_FILE, `${remaining[remaining.length - 1]}\n`);
    else fs.rmSync(CURRENT_FILE, { force: true });
  }

  for (const line of report) process.stdout.write(`cleanup: ${line}\n`);
  process.stdout.write(`cleanup: removed scratch ${path.relative(REPO, dir)}\n`);

  const ev = evidenceDir(id);
  if (fs.existsSync(ev)) {
    const files = [];
    const walk = (d) => {
      for (const entry of fs.readdirSync(d, { withFileTypes: true })) {
        const full = path.join(d, entry.name);
        if (entry.isDirectory()) walk(full);
        else files.push(`${path.relative(ev, full)} (${fs.statSync(full).size} bytes)`);
      }
    };
    walk(ev);
    process.stdout.write(`cleanup: evidence kept at ${ev}\n`);
    for (const file of files) process.stdout.write(`  - ${file}\n`);
  } else {
    process.stdout.write(`cleanup: no evidence directory at ${ev}\n`);
  }
}

function usage() {
  process.stdout.write(`uscreen verification helper (zero dependencies, CDP over headless Chrome)

Usage: node .claude/skills/verify-uscreen/scripts/verify.mjs <command> [options]

  launch [--id ID] [--port 5173] [--width 1600] [--height 1000] [--no-browser]
  doctor [--id ID]
  probe
  eval --js '<expression>'
  key <KeyName> [--mods shift,meta,ctrl,alt]
  click <css selector> [--nth 0]
  hover <css selector> [--nth 0]
  drag <x1> <y1> <x2> <y2>
  wait <css selector> [--timeout 5000]
  snapshot --out <file>
  shot --out <file.png>
  open
  reload
  cleanup [--id ID]

Run id resolution: --id, then USCREEN_VERIFY_ID, then .verify/current (written by launch).
Scratch: .verify/runs/<id>   Evidence (survives cleanup): .verify/evidence/<id>
`);
}

const COMMANDS = {
  launch: cmdLaunch,
  doctor: cmdDoctor,
  probe: cmdProbe,
  eval: cmdEval,
  key: cmdKey,
  click: cmdClick,
  hover: cmdHover,
  drag: cmdDrag,
  wait: cmdWait,
  snapshot: cmdSnapshot,
  shot: cmdShot,
  open: cmdOpen,
  reload: cmdReload,
  cleanup: cmdCleanup,
};

const rawArgs = process.argv.slice(2);
if (rawArgs.length === 0 || rawArgs[0] === "--help" || rawArgs[0] === "-h" || rawArgs[0] === "help") {
  usage();
  process.exit(0);
}
const command = rawArgs[0];
const handler = COMMANDS[command];
if (!handler) fail(`unknown command ${command}. Run with --help.`);
const { positional, flags } = parseArgv(rawArgs.slice(1));
try {
  await handler(flags, positional);
} catch (error) {
  fail(error?.stack || String(error));
}
