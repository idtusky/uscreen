// A slow field of drifting particles joined by faint lines: the screen's
// living backdrop. Drawn on a 2D canvas at a device pixel ratio capped at 2,
// paused while the page is hidden, and still when the user asked for reduced
// motion.

interface Point {
  x: number;
  y: number;
  vx: number;
  vy: number;
  r: number;
  a: number;
}

interface Ripple {
  x: number;
  y: number;
  age: number;
}

export function startBackground(canvas: HTMLCanvasElement): () => void {
  const ctx = canvas.getContext("2d");
  if (!ctx) return () => {};

  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const pointer = { x: -1e4, y: -1e4 };
  let width = 0;
  let height = 0;
  let points: Point[] = [];
  let ripples: Ripple[] = [];
  let raf = 0;
  let paused = false;
  let last = performance.now();

  const resize = () => {
    const dpr = Math.min(window.devicePixelRatio || 1, 2);
    width = canvas.clientWidth || window.innerWidth;
    height = canvas.clientHeight || window.innerHeight;
    canvas.width = Math.round(width * dpr);
    canvas.height = Math.round(height * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

    const count = Math.round(Math.min(120, Math.max(36, (width * height) / 22000)));
    points = Array.from({ length: count }, () => ({
      x: Math.random() * width,
      y: Math.random() * height,
      vx: (Math.random() - 0.5) * 0.16,
      vy: -0.03 - Math.random() * 0.12,
      r: 0.6 + Math.random() * 1.7,
      a: 0.1 + Math.random() * 0.42,
    }));
  };

  const draw = (dt: number) => {
    ctx.clearRect(0, 0, width, height);
    const link = Math.min(150, Math.max(90, width * 0.1));
    const t = dt * 0.06;

    for (const p of points) {
      p.x += p.vx * t;
      p.y += p.vy * t;
      if (p.y < -10) {
        p.y = height + 10;
        p.x = Math.random() * width;
      }
      if (p.x < -10) p.x = width + 10;
      if (p.x > width + 10) p.x = -10;

      const dx = p.x - pointer.x;
      const dy = p.y - pointer.y;
      const d2 = dx * dx + dy * dy;
      const radius = 130;
      if (d2 < radius * radius && d2 > 0.01) {
        const d = Math.sqrt(d2);
        const f = (1 - d / radius) * 0.3;
        p.x += (dx / d) * f;
        p.y += (dy / d) * f;
      }
    }

    ctx.lineWidth = 0.6;
    for (let i = 0; i < points.length; i++) {
      const a = points[i]!;
      for (let j = i + 1; j < points.length; j++) {
        const b = points[j]!;
        const d = Math.hypot(a.x - b.x, a.y - b.y);
        if (d < link) {
          ctx.strokeStyle = `rgba(56, 189, 248, ${(1 - d / link) * 0.12})`;
          ctx.beginPath();
          ctx.moveTo(a.x, a.y);
          ctx.lineTo(b.x, b.y);
          ctx.stroke();
        }
      }
    }

    for (const p of points) {
      ctx.beginPath();
      ctx.fillStyle = `rgba(125, 211, 252, ${p.a})`;
      ctx.arc(p.x, p.y, p.r, 0, Math.PI * 2);
      ctx.fill();

      const pointerDistance = Math.hypot(p.x - pointer.x, p.y - pointer.y);
      if (pointerDistance < 170) {
        ctx.strokeStyle = `rgba(103, 232, 249, ${(1 - pointerDistance / 170) * 0.28})`;
        ctx.beginPath();
        ctx.moveTo(p.x, p.y);
        ctx.lineTo(pointer.x, pointer.y);
        ctx.stroke();
      }
    }

    ripples = ripples.filter((ripple) => ripple.age < 900);
    for (const ripple of ripples) {
      ripple.age += dt;
      const progress = ripple.age / 900;
      ctx.lineWidth = 1;
      ctx.strokeStyle = `rgba(103, 232, 249, ${(1 - progress) * 0.32})`;
      ctx.beginPath();
      ctx.arc(ripple.x, ripple.y, 12 + ripple.age * 0.15, 0, Math.PI * 2);
      ctx.stroke();
      ctx.strokeStyle = `rgba(56, 189, 248, ${(1 - progress) * 0.12})`;
      ctx.beginPath();
      ctx.arc(ripple.x, ripple.y, 6 + ripple.age * 0.1, 0, Math.PI * 2);
      ctx.stroke();
    }
  };

  const loop = (now: number) => {
    const dt = Math.min(now - last, 64);
    last = now;
    draw(dt);
    raf = requestAnimationFrame(loop);
  };

  const onPointer = (e: PointerEvent) => {
    pointer.x = e.clientX;
    pointer.y = e.clientY;
  };
  const onLeave = () => {
    pointer.x = -1e4;
    pointer.y = -1e4;
  };
  const onPointerDown = (event: PointerEvent) => {
    if (reduce || paused) return;
    ripples.push({ x: event.clientX, y: event.clientY, age: 0 });
    if (ripples.length > 5) ripples.shift();
  };
  const onMotion = (event: Event) => {
    paused = (event as CustomEvent<{ paused: boolean }>).detail.paused;
    if (paused) {
      cancelAnimationFrame(raf);
      raf = 0;
    } else if (!document.hidden && !reduce && !raf) {
      last = performance.now();
      raf = requestAnimationFrame(loop);
    }
  };
  const onVisibility = () => {
    if (document.hidden) {
      cancelAnimationFrame(raf);
      raf = 0;
    } else if (!raf && !reduce && !paused) {
      last = performance.now();
      raf = requestAnimationFrame(loop);
    }
  };

  resize();
  window.addEventListener("resize", resize);
  window.addEventListener("pointermove", onPointer, { passive: true });
  window.addEventListener("pointerdown", onPointerDown, { passive: true });
  window.addEventListener("pointerleave", onLeave);
  window.addEventListener("showcase:motion", onMotion);
  document.addEventListener("visibilitychange", onVisibility);

  if (reduce) {
    draw(16);
  } else {
    raf = requestAnimationFrame(loop);
  }

  return () => {
    cancelAnimationFrame(raf);
    window.removeEventListener("resize", resize);
    window.removeEventListener("pointermove", onPointer);
    window.removeEventListener("pointerdown", onPointerDown);
    window.removeEventListener("pointerleave", onLeave);
    window.removeEventListener("showcase:motion", onMotion);
    document.removeEventListener("visibilitychange", onVisibility);
  };
}
