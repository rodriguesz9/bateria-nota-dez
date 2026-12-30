// The avenue seen from above: one drum per player, and an ear you can drag.
const RADIUS = [.5, .47, .43, .34, .33, .2, .3, .22, .3];
const still = matchMedia('(prefers-reduced-motion: reduce)');

export class Stage {
  constructor(canvas, onEar) {
    this.canvas = canvas;
    this.c = canvas.getContext('2d');
    this.onEar = onEar;
    this.players = [];
    this.muted = [];
    this.focus = -1;
    this.ear = { x: 0, y: 0 };
    this.entered = 0;
    new ResizeObserver(() => this.resize()).observe(canvas);
    const move = (e) => {
      const r = canvas.getBoundingClientRect();
      this.walk((e.clientX - r.left - this.ox) / this.k, (this.oy - (e.clientY - r.top)) / this.k);
    };
    canvas.addEventListener('pointerdown', (e) => { canvas.setPointerCapture(e.pointerId); this.drag = true; move(e); });
    canvas.addEventListener('pointermove', (e) => { if (this.drag) move(e); });
    for (const t of ['pointerup', 'pointercancel']) canvas.addEventListener(t, () => { this.drag = false; });
    canvas.addEventListener('keydown', (e) => {
      const d = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, 1], ArrowDown: [0, -1] }[e.key];
      if (!d) return;
      e.preventDefault();
      this.walk(this.ear.x + d[0], this.ear.y + d[1]);
    });
  }

  set(players, ear) {
    this.players = players.map(([inst, x, y], i) => ({ inst, x, y, at: -1e9, power: 0, lag: (i * 7919 % 97) / 97 }));
    this.w = Math.max(...players.map((p) => p[1]));
    this.h = Math.max(...players.map((p) => p[2]));
    this.front = ear.y;
    this.ear = { ...ear };
    if (!this.entered) this.entered = performance.now();
    this.resize();
  }

  walk(x, y) {
    if (!this.players.length) return;
    this.ear = { x: Math.max(-2, Math.min(this.w + 2, x)), y: Math.max(this.front, Math.min(this.h + 1, y)) };
    this.onEar(this.ear);
    this.draw();
  }

  // The closest instrument, metres into the band and metres right of its middle.
  place() {
    const { x, y } = this.ear, far = (p) => Math.hypot(p.x - x, p.y - y);
    const inst = this.players.reduce((a, b) => (far(b) < far(a) ? b : a)).inst;
    return { inst, deep: Math.round(y - this.front), side: Math.round(x - this.w / 2) };
  }

  colours() {
    const s = getComputedStyle(document.documentElement);
    this.col = Object.fromEntries(['campo', 'tinta', 'pele', 'golpe'].map((n) => [n, s.getPropertyValue(`--${n}`).trim()]));
    this.draw();
  }

  resize() {
    const { clientWidth: w, clientHeight: h } = this.canvas;
    const ratio = Math.min(2, devicePixelRatio || 1);
    this.canvas.width = w * ratio;
    this.canvas.height = h * ratio;
    this.ratio = ratio;
    if (!this.players.length) return;
    const wide = this.w + 1.6, tall = this.h - this.front + .8, foot = 30; // the ear needs its own radius below
    this.k = Math.min(w / wide, (h - foot) / tall, 64);
    this.ox = (w - this.w * this.k) / 2;
    this.oy = h - foot + this.front * this.k;
    this.draw();
  }

  hit(inst, power) {
    const now = performance.now();
    for (const p of this.players) if (p.inst === inst) { p.at = now + p.lag * 28; p.power = power; }
    this.last = now;
  }

  // Draws one frame and says whether anything is still moving.
  draw() {
    const { c, k, col } = this;
    if (!col || !this.players.length || !k) return false;
    const now = performance.now();
    c.setTransform(this.ratio, 0, 0, this.ratio, 0, 0);
    c.clearRect(0, 0, this.canvas.width, this.canvas.height);
    const since = still.matches ? 1e9 : now - this.entered;
    for (const p of this.players) {
      const pop = Math.min(1, Math.max(0, (since - (p.y / (this.h + 1)) * 420 - p.lag * 160) / 220));
      if (!pop) continue;
      const age = (now - p.at) / 260;
      const on = age >= 0 && age < 1 ? (1 - age) ** 2 * p.power : 0;
      this.drum(p, this.ox + p.x * k, this.oy - p.y * k, 1.2 * k * (1 - (1 - pop) ** 3), on);
    }
    this.drawEar();
    return since < 1000 || now - (this.last || -1e9) < 320;
  }

  drum(p, x, y, unit, on) {
    const { c, col } = this;
    const grow = still.matches ? 1 : 1 + .16 * on;
    const r = RADIUS[p.inst] * unit * grow;
    c.globalAlpha = this.muted[p.inst] ? .28 : this.focus >= 0 && this.focus !== p.inst ? .35 : 1;
    const skin = on > .06 ? `color-mix(in srgb, ${col.golpe} ${Math.min(100, on * 125).toFixed(0)}%, ${col.pele})` : col.pele;
    const disc = (cx, cy, radius, fill) => { c.beginPath(); c.arc(cx, cy, radius, 0, 7); c.fillStyle = fill; c.fill(); };
    if (p.inst === 6) { // chocalho: rows of jingles on a frame
      c.fillStyle = col.tinta;
      c.fillRect(x - r * 1.35, y - r * .72, r * 2.7, r * 1.44);
      for (let i = -1; i <= 1; i++) for (const j of [-1, 1]) disc(x + i * r * .8, y + j * r * .33, r * .27, skin);
    } else if (p.inst === 7) { // agogô: two bells
      disc(x - r * .75, y + r * .2, r * .95, col.tinta); disc(x + r * .85, y - r * .2, r * .72, col.tinta);
      disc(x - r * .75, y + r * .2, r * .58, skin); disc(x + r * .85, y - r * .2, r * .4, skin);
    } else {
      disc(x, y, r, col.tinta);
      disc(x, y, r * (p.inst < 3 ? .8 : p.inst === 5 ? .72 : .78), skin);
      if (p.inst === 3) { // caixa: the snare wires
        c.strokeStyle = col.tinta; c.lineWidth = Math.max(.7, r * .07);
        c.beginPath();
        for (const d of [-.18, 0, .18]) { c.moveTo(x - r * .7, y + d * r); c.lineTo(x + r * .7, y + d * r); }
        c.stroke();
      }
      if (p.inst === 4) disc(x, y, r * .36, col.tinta);
      if (p.inst === 8) disc(x, y, r * .16, col.tinta); // cuíca: the stick
    }
    c.globalAlpha = 1;
  }

  drawEar() {
    const { c, k, col } = this;
    const x = this.ox + this.ear.x * k, y = this.oy - this.ear.y * k, r = Math.max(17, Math.min(24, k * .75));
    c.beginPath(); c.arc(x, y, r + 3, 0, 7); c.fillStyle = col.campo; c.fill();
    c.beginPath(); c.arc(x, y, r, 0, 7); c.fillStyle = col.golpe; c.fill();
    c.save();
    c.translate(x, y); c.scale(r / 17, r / 17);
    c.strokeStyle = '#fff'; c.lineWidth = 2.4; c.lineCap = c.lineJoin = 'round';
    c.stroke(new Path2D('M-5.5 -2.5a5.7 5.7 0 0 1 11.4 0c0 4.4-4.2 4.6-4.2 8.2a3 3 0 0 1-5.6 1.4M-2.4 -2.4a2.6 2.6 0 0 1 5.2 0c0 1.8-1.8 2-2 3.6'));
    c.restore();
  }
}
