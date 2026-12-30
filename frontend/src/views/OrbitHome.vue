<template>
  <main id="orbit">
    <canvas ref="surface" aria-hidden="true"></canvas>
    <header lang="en">
      <strong>AI API Gateway</strong>
      <p>Connect your app to GPT, Claude, and Gemini.</p>
    </header>
    <h1>三日凌空</h1>
    <a href="/login" aria-label="回应信号，进入登录页"><i aria-hidden="true"></i>回应信号<span aria-hidden="true">→</span></a>
  </main>
</template>

<script setup>
import { onMounted, onBeforeUnmount, ref } from 'vue'

const surface = ref(null)
let dispose
onMounted(() => {
  const canvas = surface.value
  const ctx = canvas.getContext('2d', { alpha: false });
  const sky = document.createElement('canvas');
  const field = sky.getContext('2d');
  const reduced = matchMedia('(prefers-reduced-motion: reduce)');
  const tau = Math.PI * 2;
  let w, h, cx, cy, radius, seed, frame, previous;
  let dust = [];
  const stars = [];
  const echoes = [];
  const link = canvas.parentElement.querySelector('a');
  let pointer = null;
  let signal = 0;
  let scale = 1;

  function random() {
    seed = (1664525 * seed + 1013904223) >>> 0;
    return seed / 4294967296;
  }

  function glow(c, x, y, size, color, intensity = 1, aspect = 1) {
    c.save();
    c.translate(x, y);
    c.scale(1, aspect);
    const light = c.createRadialGradient(0, 0, 0, 0, 0, size);
    for (const [t, a] of [[0, 1], [.12, .55], [.4, .15], [1, 0]]) {
      light.addColorStop(t, 'rgba(' + color + ',' + a * intensity + ')');
    }
    c.fillStyle = light;
    c.fillRect(-size, -size, 2 * size, 2 * size);
    c.restore();
  }

  function disk(c, x, y, r, color) {
    c.fillStyle = color;
    c.beginPath();
    c.arc(x, y, r, 0, tau);
    c.fill();
  }

  // 多尺度插值噪声构成星云和岩层纹理。
  const grid = new Float32Array(65536);
  function noise(x, y) {
    const i = Math.floor(x), j = Math.floor(y);
    let u = x - i, v = y - j;
    u *= u * (3 - 2 * u);
    v *= v * (3 - 2 * v);
    const at = (a, b) => grid[(a & 255) + ((b & 255) << 8)];
    return (at(i, j) * (1 - u) + at(i + 1, j) * u) * (1 - v)
      + (at(i, j + 1) * (1 - u) + at(i + 1, j + 1) * u) * v;
  }

  function texture(x, y) {
    let sum = 0, weight = .52;
    for (let n = 0; n < 7; n++) {
      sum += weight * noise(x, y);
      const next = 1.7 * x + 1.2 * y;
      y = 1.7 * y - 1.2 * x;
      x = next;
      weight *= .54;
    }
    return sum;
  }

  function atmosphere() {
    const image = field.createImageData(w, h);
    const rgba = image.data;
    for (let y = 0; y < h; y++) {
      const v = y / h;
      for (let x = 0; x < w; x++) {
        const u = (x - cx) / h;
        const p = 4 * (y * w + x);
        const cloud = texture(u * 3 + 16, v * 5);
        const band = v - .39 + .32 * u + .22 * (cloud - .5);
        const gas = Math.exp(-Math.abs(band) * 9) * Math.pow(cloud, 3) * 180;
        const horizon = Math.exp(-Math.abs(v - .665) * 8) * (1.1 - Math.min(.8, Math.abs(u)));
        const haze = horizon * (55 + cloud * 110);
        const grain = random() * 4;
        rgba[p] = 2 + grain + gas * .43 + haze * .72;
        rgba[p + 1] = 5 + grain + gas * .86 + haze;
        rgba[p + 2] = 13 + grain + gas * 1.25 + haze * 1.24;
        rgba[p + 3] = 255;
      }
    }
    field.putImageData(image, 0, 0);
    field.globalCompositeOperation = 'lighter';
    for (let i = 0; i < w * h / 205; i++) {
      const x = random() * w, y = random() * h * .67;
      const power = random() ** 6;
      if (power > .78 && Math.hypot(x - cx, y - cy) > radius) stars.push({ x, y });
      const size = (.25 + power) * Math.max(.75, h / 1100);
      if (power > .96) glow(field, x, y, size * 6, '133,191,255', .38);
      disk(field, x, y, size, 'rgba(210,231,255,' + (.17 + .77 * power) + ')');
    }
    glow(field, cx, .662 * h, h * .63, '255,153,74', .88, .25);
    glow(field, cx, .659 * h, h * .6, '255,203,126', .95, .045);
    field.globalCompositeOperation = 'source-over';
  }

  function mountains() {
    const terrain = field.getImageData(0, 0, w, h);
    const pixels = terrain.data;
    for (let layer = 0; layer < 6; layer++) {
      const base = .66 + layer * .033;
      const ridge = new Float32Array(w);
      for (let x = 0; x < w; x++) {
        const distance = Math.abs(x - cx) / w * 2;
        const slope = distance ** 1.5 * (.23 + .08 * Math.sin(layer * 4));
        const rough = texture(x / h * 9, 35 + layer * 13);
        ridge[x] = h * (base - slope * (rough + .09) - (.025 + .12 * distance) * (rough - .35));
      }
      const fade = [.57,.38,.24,.13,.07,.025][layer];
      for (let x = 0; x < w; x++) {
        const side = x < cx ? 1 : -1;
        const warmth = Math.exp(-Math.abs(x - cx) / (.2 * h));
        for (let y = Math.floor(ridge[x]); y < h; y++) {
          const p = 4 * (y * w + x);
          const depth = (y - ridge[x]) / h;
          const rock = depth < .16 ? texture((x - side * y * .72) * 22 / h, y * 7 / h + layer) : 0;
          const light = fade * (.56 + Math.max(0, rock - .28) * 2.1 * Math.exp(-depth * 20));
          pixels[p] = 2 + light * (94 + warmth * 214);
          pixels[p + 1] = 5 + light * (157 + warmth * 88);
          pixels[p + 2] = 11 + light * 206;
        }
      }
    }
    field.putImageData(terrain, 0, 0);
    // 近景岩脊和孤立的观测者。
    field.fillStyle = '#02050a';
    field.beginPath();
    field.moveTo(0, h);
    for (let x = 0; x <= w; x++) {
      const d = Math.abs(x - cx) / h;
      const y = .715 + Math.min(.24, d * .9) + .042 * (texture(x / h * 14, 4) - .5);
      field.lineTo(x, h * y);
    }
    field.lineTo(w, h);
    field.fill();
    field.save();
    field.translate(cx, h * .72);
    field.scale(h / 1000, h / 1000);
    field.fillStyle = '#05080c';
    field.strokeStyle = '#ffcb8c';
    field.lineWidth = .65;
    const suit = new Path2D('M-9 8 L-7 -25 L-10 -20 L-9 -40 L-5 -44 L5 -44 L10 -40 L11 -21 L7 -24 L9 8 L3 8 L0 -16 L-3 8 Z');
    field.stroke(suit);
    field.fill(suit);
    disk(field, 0, -49, 6, '#080c10');
    field.stroke();
    field.restore();
  }

  function eclipse() {
    field.save();
    field.translate(cx, cy);
    field.globalCompositeOperation = 'lighter';
    glow(field, 0, 0, radius * 3.5, '255,124,48', .65);
    for (let n = 0; n < 14000; n++) {
      const angle = random() * tau;
      const flare = noise(9 * Math.cos(angle), 9 * Math.sin(angle));
      const length = radius * (.015 + flare ** 3 * random() ** 3 * .65);
      field.rotate(angle);
      field.beginPath();
      field.moveTo(radius * .99, 0);
      field.quadraticCurveTo(radius + length * .67, length * .05, radius + length, length * .25);
      field.strokeStyle = 'rgba(255,124,46,' + (.012 + random() * .04) + ')';
      field.stroke();
      field.rotate(-angle);
    }
    for (const [width, color] of [[.24,'#ff451010'],[.12,'#ff731a28'],[.054,'#ff8d3260'],[.022,'#ffb257'],[.009,'#fff8d3']]) {
      field.beginPath();
      field.arc(0, 0, radius, 0, tau);
      field.lineWidth = Math.max(1, radius * width);
      field.strokeStyle = color;
      field.shadowBlur = radius * width;
      field.shadowColor = '#ff8027';
      field.stroke();
    }
    field.restore();
    const planet = field.createRadialGradient(cx, cy, 0, cx, cy, radius);
    planet.addColorStop(0, '#02040a');
    planet.addColorStop(.93, '#080a10');
    planet.addColorStop(1, '#231b19');
    disk(field, cx, cy, radius * .995, planet);
  }

  function sun(x, y, r, color) {
    glow(ctx, x, y, r * 9, color, .85);
    glow(ctx, x, y, r * 3, color);
    glow(ctx, x, y, r * 14, color, .47, .018);
    disk(ctx, x, y, r, '#fff5df');
  }

  function locate(event) {
    return { x: event.clientX * scale, y: event.clientY * scale };
  }

  function track(event) {
    if (!reduced.matches) pointer = locate(event);
  }

  function leave() {
    pointer = null;
  }

  function transmit(event) {
    if (reduced.matches || event.button !== 0) return;
    track(event);
    if (echoes.length === 4) echoes.shift();
    echoes.push({ ...pointer, start: performance.now() });
  }

  function constellation() {
    const reach = 112 * scale;
    const { x, y } = pointer;
    glow(ctx, x, y, reach, '108,191,255', .24);
    ctx.lineWidth = .8 * scale;
    ctx.strokeStyle = '#a6daff';
    for (const star of stars) {
      const distance = Math.hypot(star.x - x, star.y - y);
      if (distance >= reach) continue;
      ctx.globalAlpha = .65 * (1 - distance / reach);
      ctx.beginPath();
      ctx.moveTo(x, y);
      ctx.lineTo(star.x, star.y);
      ctx.stroke();
      disk(ctx, star.x, star.y, 1.6 * scale, '#d9f4ff');
    }
    ctx.globalAlpha = 1;
  }

  function drawSignal(ms) {
    const active = link.matches(':hover, :focus-visible');
    signal += (Number(active) - signal) * .13;
    if (pointer && Math.hypot(pointer.x - cx, pointer.y - cy) > radius) constellation();
    while (echoes.length && ms - echoes[0].start >= 1400) echoes.shift();
    for (const echo of echoes) {
      const age = Math.max(0, ms - echo.start) / 1400;
      const size = (1 - (1 - age) ** 3) * radius * 1.45;
      ctx.globalAlpha = (1 - age) ** 2;
      ctx.strokeStyle = '#a6e1ff';
      ctx.lineWidth = scale;
      ctx.beginPath();
      ctx.arc(echo.x, echo.y, size, 0, tau);
      ctx.stroke();
      glow(ctx, echo.x, echo.y, radius * .52, '112,200,255', .65);
    }
    ctx.globalAlpha = 1;
    // 日食中心的信号波随登录入口聚焦和星空点按增强。
    const latest = echoes[echoes.length - 1];
    const strength = Math.max(signal, latest ? 1 - (ms - latest.start) / 1400 : 0);
    const unit = radius / 100;
    ctx.fillStyle = '#ffcb91';
    for (let i = -15; i <= 15; i++) {
      const envelope = (1 - Math.abs(i) / 16) ** 2;
      const wave = Math.abs(Math.cos(i * .78 + ms * .002));
      const amplitude = unit * (.6 + envelope * (4 + strength * 9) * wave);
      ctx.globalAlpha = .32 + .58 * envelope;
      ctx.fillRect(cx + (i * 2.6 - .5) * unit, cy + radius * .24 - amplitude, unit, amplitude * 2);
    }
    ctx.globalAlpha = 1;
  }

  function draw(ms) {
    if (!reduced.matches) frame = requestAnimationFrame(draw);
    if (ms - previous < 33) return;
    previous = ms;
    const time = ms * .001;
    ctx.drawImage(sky, 0, 0);
    ctx.globalCompositeOperation = 'lighter';
    const separation = Math.min(w * .365, h * .38);
    sun(cx - separation + .03 * w * Math.sin(time * .17), cy - .15 * h + .045 * h * Math.sin(time * .24), radius * .105, '119,200,255');
    sun(cx + separation + .024 * w * Math.sin(time * .23), cy + .055 * h + .03 * h * Math.cos(time * .2), radius * .155, '255,123,42');
    drawSignal(ms);
    const angle = time * .13 - .8;
    const x = cx + radius * Math.cos(angle), y = cy + radius * Math.sin(angle);
    glow(ctx, x, y, radius * (.53 + signal * .55), '255,132,44', .89);
    glow(ctx, x, y, radius * .9, '255,203,137', .76, .04);
    glow(ctx, x, y, radius * .1, '255,248,206');
    for (const point of dust) {
      const px = (point.x + time * point.speed) % w;
      const py = (point.y + h - time * point.speed * .36 % h) % h;
      if (Math.hypot(px - cx, py - cy) < radius && point.size < 1.5) continue;
      ctx.globalAlpha = (.5 + .45 * Math.sin(point.x + time * point.speed * .16)) * .8;
      disk(ctx, px, py, point.size, py > h * .59 ? '#ffb56e' : '#bfeaff');
    }
    ctx.globalAlpha = 1;
    ctx.globalCompositeOperation = 'source-over';
  }

  function resize() {
    cancelAnimationFrame(frame);
    seed = 198711;
    stars.length = echoes.length = 0;
    pointer = null;
    signal = 0;
    scale = Math.min(devicePixelRatio, 2400 / innerWidth, 1500 / innerHeight);
    w = canvas.width = sky.width = Math.round(innerWidth * scale);
    h = canvas.height = sky.height = Math.round(innerHeight * scale);
    cx = w / 2;
    cy = h * .355;
    radius = Math.min(h * .207, w * .24);
    for (let i = 0; i < grid.length; i++) grid[i] = random();
    atmosphere();
    mountains();
    eclipse();
    dust = Array.from({ length: 250 }, () => ({ x: random() * w, y: random() * h, size: .4 + random() ** 3 * 1.6, speed: 3 + random() * 12 }));
    previous = -100;
    draw(0);
  }
  let timer;
  function scheduleResize() {
    clearTimeout(timer);
    timer = setTimeout(resize, 160);
  }
  window.addEventListener('resize', scheduleResize);
  canvas.addEventListener('pointermove', track);
  canvas.addEventListener('pointerleave', leave);
  canvas.addEventListener('pointerdown', transmit);
  reduced.addEventListener('change', resize);
  dispose = () => {
    window.removeEventListener('resize', scheduleResize);
    canvas.removeEventListener('pointermove', track);
    canvas.removeEventListener('pointerleave', leave);
    canvas.removeEventListener('pointerdown', transmit);
    reduced.removeEventListener('change', resize);
    clearTimeout(timer);
    cancelAnimationFrame(frame);
  };
  resize();
})
onBeforeUnmount(() => dispose?.())
</script>

<style scoped>
#orbit {
  position: fixed;
  inset: 0;
  overflow: hidden;
  background: radial-gradient(ellipse at center, #234058, #030711 65%);
  color: white;
  isolation: isolate;
}
#orbit canvas { width: 100%; height: 100%; display: block; }
#orbit header {
  position: absolute;
  inset: max(7.5%, env(safe-area-inset-top)) 12px auto;
  transform: translateY(-50%);
  text-align: center;
  pointer-events: none;
  font: 400 clamp(12px, 1.85vh, 17px)/1.35 Inter, Arial, sans-serif;
  color: #c0d4e8;
  text-shadow: 0 1px 6px #020611;
}
#orbit header strong {
  display: block;
  color: #edf7ff;
  font-size: clamp(16px, 2.9vh, 28px);
  font-weight: 500;
  letter-spacing: .2em;
  text-transform: uppercase;
}
#orbit header p { margin: .45em 0 0; }
@media (max-height: 500px) {
  #orbit header { top: 8%; font-size: 11px; }
  #orbit header strong { font-size: 14px; }
  #orbit header p { margin-top: 0; }
}
#orbit h1 {
  position: absolute;
  top: 35.5%;
  left: 50%;
  transform: translate(-50%, -72%);
  margin: 0;
  padding-left: .42em;
  white-space: nowrap;
  pointer-events: none;
  font: 400 min(5.2vw, 4.5vh)/1.2 'Songti SC', SimSun, serif;
  letter-spacing: .42em;
  color: #ffe8ca;
  text-shadow: 0 0 18px #ffac6655;
}
@media (prefers-reduced-motion: no-preference) {
  #orbit canvas { cursor: crosshair; touch-action: manipulation; }
}
#orbit a {
  position: absolute;
  bottom: max(10%, calc(24px + env(safe-area-inset-bottom)));
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 22px;
  min-width: 226px;
  height: 58px;
  border: 1px solid #d4eeff80;
  border-radius: 32px;
  color: #f4faff;
  background: linear-gradient(115deg, #c4ddff14, #829db208 55%, #c4ddff13);
  box-shadow: inset 0 1px 0 #eefaff26, 0 0 32px #75bdff16;
  backdrop-filter: blur(10px);
  font: 500 16px/1 'Microsoft YaHei', sans-serif;
  text-decoration: none;
  letter-spacing: .32em;
  transition: background-color .4s, border-color .4s, box-shadow .4s;
}
#orbit a:hover, #orbit a:focus-visible {
  background-color: #9bd7ff20;
  border-color: #e4f9ff;
  box-shadow: 0 0 36px #80cfff44;
}
#orbit i { width: 6px; height: 6px; border-radius: 50%; background: #c6f8ff; box-shadow: 0 0 10px #87e1ff; }
#orbit i::before { content: ''; display: block; border-radius: 50%; border: 1px solid #a4e8ff; width: 100%; height: 100%; margin: -1px; animation: signal 2.6s ease-out infinite; }
#orbit span { font: 22px Arial,sans-serif; letter-spacing: 0; transition: transform .4s; }
#orbit a:hover span { transform: translateX(5px); }
@keyframes signal { to { transform: scale(3.6); opacity: 0; } }
@media (prefers-reduced-motion: reduce) { #orbit i::before { animation: none; } }
@media (max-height: 500px) { #orbit a { height: 42px; bottom: 5%; } }

</style>
