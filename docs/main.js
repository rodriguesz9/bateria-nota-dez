import { text } from './i18n.js';
import { Stage } from './stage.js';

const $ = (id) => document.getElementById(id);
const LEVADA = 0, CHAMADA = 1, PARADINHA = 2, STEPS = 16;
const store = { get: (k) => { try { return localStorage.getItem(k); } catch { return null; } }, set: (k, v) => { try { localStorage.setItem(k, v); } catch { /* private window */ } } };

// ---- engine -------------------------------------------------------------
const worker = new Worker('worker.js');
const waiting = new Map();
let calls = 0;
worker.onmessage = ({ data }) => {
  const { yes, no } = waiting.get(data.id);
  waiting.delete(data.id);
  data.error ? no(new Error(data.error)) : yes(data.out);
};
worker.onerror = (e) => { for (const { no } of waiting.values()) no(new Error(e.message)); waiting.clear(); };
const ask = (fn, ...args) => new Promise((yes, no) => { waiting.set(++calls, { yes, no }); worker.postMessage({ id: calls, fn, args }); });

const song = { bpm: 138, balanco: 1, players: 250, seed: 10, patterns: [], muted: Array(9).fill(false), x: 0, y: 0 };
let kit, original, lang = store.get('bateria-lang') || (navigator.language.startsWith('pt') ? 'pt' : 'en');
const t = () => text[lang];

const stage = new Stage($('stage'), (ear) => { Object.assign(song, ear); $('hint').dataset.done = ''; listen(); wake(); tellPlace(); });

// ---- strokes ------------------------------------------------------------
const hits = new Map();
let tuning = 0;
const stereo = ([l, r]) => {
  const b = new AudioBuffer({ length: l.length, numberOfChannels: 2, sampleRate: kit.rate });
  b.copyToChannel(l, 0); b.copyToChannel(r, 1);
  return b;
};
// Renders every stroke for the current head count. Old sounds stay until replaced.
async function tune() {
  const mine = ++tuning, jobs = [];
  for (let take = 0; take < kit.takes; take++) {
    kit.instruments.forEach((inst, k) => inst.strokes.forEach((_, s) => jobs.push([k, s, take])));
  }
  for (const [k, s, take] of jobs) {
    if (mine !== tuning) return;
    if (k >= kit.alas && hits.has(`${k}/${s}/${take}`)) continue;
    const out = await ask('hit', k, s, song.players, take, song.seed);
    if (mine === tuning) hits.set(`${k}/${s}/${take}`, stereo(out));
  }
}

// ---- playback -----------------------------------------------------------
let ctx, bus, alas, playing = false, starting = false, timer, live = [];
let anchor, cycle, queue, shown = [];

async function openSound() {
  ctx = new AudioContext({ sampleRate: kit.rate, latencyHint: 'interactive' });
  bus = new GainNode(ctx, { gain: kit.master });
  const room = new ConvolverNode(ctx, { disableNormalization: true, buffer: stereo(await ask('room')) });
  // The shaper only accepts -1..1, so the signal enters at a sixth of its size.
  const curve = Float32Array.from({ length: 8193 }, (_, i) => 0.97 * Math.tanh(6 * (i / 4096 - 1)));
  const limit = new WaveShaperNode(ctx, { curve });
  const into = new GainNode(ctx, { gain: 1 / 6 });
  bus.connect(into);
  bus.connect(room).connect(new GainNode(ctx, { gain: kit.wet })).connect(into);
  into.connect(limit).connect(ctx.destination);
  alas = kit.instruments.map(() => {
    const gain = new GainNode(ctx), pan = new StereoPannerNode(ctx);
    gain.connect(pan).connect(bus);
    return { gain, pan };
  });
  await listen(true);
}

let hearing = false, hearAgain = false;
async function listen(now) {
  if (!alas) return;
  if (hearing) { hearAgain = true; return; }
  hearing = true;
  const place = await ask('hear', song.players, song.x, song.y);
  place.forEach(([g, p], i) => {
    const ease = now === true ? 0.001 : 0.04;
    alas[i].gain.gain.setTargetAtTime(song.muted[i] ? 0 : g, ctx.currentTime, ease);
    alas[i].pan.pan.setTargetAtTime(p, ctx.currentTime, ease);
  });
  hearing = false;
  if (hearAgain) { hearAgain = false; listen(); }
}

// Position is counted in steps, so the tempo can change without losing the beat.
const stepTime = () => 15 / song.bpm;
const timeOf = (pos) => anchor.time + (pos - anchor.pos) * anchor.step;
const posOf = (time) => anchor.pos + (time - anchor.time) / anchor.step;

const unmuted = () => ({ ...song, muted: Array(9).fill(false) });
async function load(n) {
  const kind = cycle.kinds[n] ?? (cycle.kinds[n] = queue.shift() ?? LEVADA);
  const run = cycle, version = (run.version[n] = (run.version[n] || 0) + 1);
  const events = await ask('cycle', unmuted(), kind, n);
  if (run === cycle && run.version[n] === version) run.events[n] = events;
}

function schedule() {
  if (!playing) return;
  const ahead = document.hidden ? 1.6 : 0.16;
  const until = ctx.currentTime + ahead + kit.lead;
  const limit = posOf(until);
  for (let n = Math.max(0, Math.floor((cycle.done - 1) / STEPS)); n <= Math.floor((limit + 1) / STEPS); n++) {
    if (!cycle.version[n]) load(n);
    for (const [at, step, inst, stroke, take, gain] of cycle.events[n] || []) {
      const id = `${n}/${step}/${inst}`, pos = n * STEPS + at;
      if (pos >= limit || cycle.fired.has(id)) continue;
      cycle.fired.add(id);
      const time = timeOf(pos);
      if (time < ctx.currentTime - 0.05) continue;
      const buffer = hits.get(`${inst}/${stroke}/${take}`);
      const source = new AudioBufferSourceNode(ctx, { buffer });
      const level = new GainNode(ctx, { gain });
      source.connect(level).connect(alas[inst].gain);
      source.start(Math.max(0, time - kit.lead));
      const voice = { source, level };
      live.push(voice);
      source.onended = () => { live = live.filter((v) => v !== voice); level.disconnect(); };
      shown.push({ time, step, inst, stroke, kind: cycle.kinds[n] });
    }
  }
  cycle.done = Math.max(cycle.done, limit - 2);
  const here = Math.floor(posOf(ctx.currentTime) / STEPS);
  if (!cycle.version[here + 1] && posOf(ctx.currentTime) / STEPS - here > 0.8) load(here + 1);
  for (const id of cycle.fired) if (+id.split('/')[0] < here - 1) cycle.fired.delete(id);
  const kind = cycle.kinds[here] ?? LEVADA;
  if (kind !== cycle.now) { cycle.now = kind; label(); }
}

async function start() {
  if (starting) return;
  starting = true;
  try { await begin(); } finally { starting = false; }
}
async function begin() {
  if (!alas) await openSound();
  await ctx.resume();
  queue = [CHAMADA];
  cycle = { kinds: {}, events: {}, version: {}, fired: new Set(), done: 0, now: CHAMADA };
  await load(0);
  anchor = { pos: 0, time: ctx.currentTime + 0.15, step: stepTime() };
  playing = true;
  clearInterval(timer);
  timer = setInterval(schedule, 40);
  schedule(); label(); wake();
}

function stop() {
  playing = false;
  clearInterval(timer);
  // Each stroke fades by itself, so playing again at once never brings it back.
  for (const { source, level } of live) {
    level.gain.setTargetAtTime(0, ctx.currentTime, 0.03);
    source.stop(ctx.currentTime + 0.25);
  }
  shown = [];
  label();
}

// Something in the arrangement changed: replan the bars that are not over yet.
function replan() {
  if (!playing) return;
  const here = Math.max(0, Math.floor(posOf(ctx.currentTime) / STEPS));
  for (const n of [here, here + 1]) if (cycle.version[n]) load(n);
}

function takeBreak() {
  const next = Math.max(0, Math.floor(posOf(ctx.currentTime) / STEPS)) + 1;
  // If the next bars are already being scheduled, wait for the following turn.
  const n = posOf(ctx.currentTime + 0.4) >= next * STEPS ? next + 1 : next;
  for (const [i, kind] of [PARADINHA, CHAMADA].entries()) {
    cycle.kinds[n + i] = kind;
    if (cycle.version[n + i]) load(n + i);
  }
  cycle.break = n;
  label();
}

// ---- picture ------------------------------------------------------------
let frame = 0;
function wake() { if (!frame) frame = requestAnimationFrame(paint); }
function paint() {
  frame = 0;
  if (playing) {
    const now = ctx.currentTime - (ctx.outputLatency || 0);
    const due = shown.filter((e) => e.time <= now);
    shown = shown.filter((e) => e.time > now);
    for (const e of due) {
      if (e.inst >= kit.alas || song.muted[e.inst]) continue;
      stage.hit(e.inst, kit.instruments[e.inst].strokes[e.stroke].level);
      if (e.kind !== LEVADA) continue;
      const cell = cells[e.inst][e.step];
      cell.dataset.hit = '';
      setTimeout(() => delete cell.dataset.hit, 110);
    }
  }
  if (stage.draw() || playing) wake();
}

// ---- score --------------------------------------------------------------
const cells = [];
function buildGrid() {
  kit.instruments.slice(0, kit.alas).forEach((inst, k) => {
    const row = document.createElement('div');
    row.className = 'row';
    const name = document.createElement('button');
    name.className = 'name';
    name.onclick = () => { song.muted[k] = !song.muted[k]; stage.muted = song.muted; drawRow(k); listen(); wake(); remember(); };
    name.onpointerenter = name.onfocus = () => { stage.focus = k; wake(); };
    name.onpointerleave = name.onblur = () => { stage.focus = -1; wake(); };
    row.append(name);
    cells[k] = Array.from({ length: STEPS }, (_, i) => {
      const b = document.createElement('button');
      b.className = 'cell';
      b.append(document.createElement('i'));
      b.tabIndex = k || i ? -1 : 0;
      b.onclick = () => {
        const all = ['.', ...inst.strokes.map((s) => s.symbol)];
        const p = [...song.patterns[k]];
        p[i] = all[(all.indexOf(p[i]) + 1) % all.length];
        song.patterns[k] = p.join('');
        drawRow(k); replan(); remember();
      };
      b.onkeydown = (e) => {
        const d = { ArrowLeft: [0, -1], ArrowRight: [0, 1], ArrowUp: [-1, 0], ArrowDown: [1, 0] }[e.key];
        if (!d) return;
        e.preventDefault();
        const to = cells[k + d[0]]?.[i + d[1]];
        if (to) { b.tabIndex = -1; to.tabIndex = 0; to.focus(); }
      };
      row.append(b);
      return b;
    });
    $('grid').append(row);
  });
}

function drawRow(k) {
  const row = $('grid').children[k], name = row.firstChild, s = t();
  row.classList.toggle('muted', song.muted[k]);
  name.textContent = s.short[k];
  name.title = `${s.mute} ${s.names[k]}`;
  name.setAttribute('aria-label', name.title);
  name.setAttribute('aria-pressed', song.muted[k]);
  cells[k].forEach((b, i) => {
    const at = kit.instruments[k].strokes.findIndex((x) => x.symbol === song.patterns[k][i]);
    at < 0 ? delete b.dataset.s : (b.dataset.s = at);
    b.setAttribute('aria-label', `${s.names[k]}, ${s.step} ${i + 1}: ${at < 0 ? s.rest : s.strokes[k][at]}`);
  });
  $('reset').hidden = song.patterns.every((p, i) => p === original[i]);
}

// ---- words --------------------------------------------------------------
let ready = false, failed = false;
function label() {
  const s = t();
  $('play').disabled = !ready;
  $('playText').textContent = failed ? s.failed : !ready ? s.loading : playing ? s.stop : s.play;
  $('play').setAttribute('aria-pressed', playing);
  const here = playing ? Math.floor(posOf(ctx.currentTime) / STEPS) : 0;
  const breaking = playing && cycle.now === PARADINHA;
  const queued = playing && !breaking && cycle.break > here;
  $('break').disabled = !playing || breaking || queued || (cycle.break !== undefined && here <= cycle.break + 1);
  $('breakText').textContent = breaking ? s.breaking : queued ? s.queued : s.paradinha;
  breaking || queued ? ($('break').dataset.on = '') : delete $('break').dataset.on;
}

function words() {
  const s = t();
  document.documentElement.lang = lang === 'pt' ? 'pt-BR' : 'en';
  for (const el of document.querySelectorAll('[data-t]')) el.textContent = s[el.dataset.t];
  $('lang').textContent = lang === 'pt' ? 'English' : 'Português';
  $('lang').lang = lang === 'pt' ? 'en' : 'pt-BR';
  $('stage').setAttribute('aria-label', s.earLabel);
  $('grid').setAttribute('aria-label', s.grid);
  document.querySelectorAll('#themes input').forEach((el, i) => { el.setAttribute('aria-label', s.themes[i]); el.parentNode.title = s.themes[i]; });
  if (kit) song.patterns.forEach((_, k) => drawRow(k));
  numbers(); label();
}

function numbers() {
  const s = t();
  for (const id of ['bpm', 'balanco', 'players']) $(id).value = song[id];
  $('bpmOut').textContent = `${song.bpm} bpm`;
  $('playersOut').textContent = song.players;
  const b = song.balanco;
  $('balancoOut').textContent = b === 0 ? s.straight : b === 1 ? s.swung : `${Math.round(b * 100)}%${b > 1.4 ? `, ${s.loose}` : ''}`;
  $('balanco').setAttribute('aria-valuetext', $('balancoOut').textContent);
}

// ---- link ---------------------------------------------------------------
function remember() {
  const q = new URLSearchParams();
  if (song.bpm !== 138) q.set('bpm', song.bpm);
  if (song.balanco !== 1) q.set('balanco', song.balanco);
  if (song.players !== 250) q.set('ritmistas', song.players);
  song.patterns.forEach((p, i) => { if (p !== original[i]) q.set(kit.instruments[i].id, p); });
  const mute = kit.instruments.filter((_, i) => song.muted[i]).map((i) => i.id);
  if (mute.length) q.set('mudo', mute);
  history.replaceState(null, '', q.size ? `#${q}` : location.pathname + location.search);
}
async function recall() {
  const q = new URLSearchParams(location.hash.slice(1));
  const num = (key, usual) => (!q.has(key) ? usual : /^\d+(\.\d+)?$/.test(q.get(key)) ? Number(q.get(key)) : NaN);
  const mute = (q.get('mudo') ?? '').split(',');
  const wish = { ...song, bpm: num('bpm', 138), balanco: num('balanco', 1), players: num('ritmistas', 250),
    muted: song.muted.map((_, i) => mute.includes(kit.instruments[i].id)),
    patterns: original.map((p, i) => q.get(kit.instruments[i].id) ?? p) };
  // The engine has the last word: a broken link falls back to the original.
  if (Number.isInteger(wish.players) && Number.isInteger(wish.bpm) && await ask('check', wish)) Object.assign(song, wish);
  stage.muted = song.muted;
}

function say(id, key, back) {
  $(id).textContent = t()[key];
  clearTimeout(say[id]);
  say[id] = setTimeout(() => { $(id).textContent = t()[back]; }, 2200);
}

// Says where the ear is, for who cannot see it, once it rests.
let telling;
function tellPlace() {
  clearTimeout(telling);
  telling = setTimeout(() => {
    const at = stage.place();
    $('near').textContent = t().near(t().names[at.inst], at.deep, at.side);
  }, 350);
}

// ---- controls -----------------------------------------------------------
$('play').onclick = () => (playing ? stop() : start());
$('break').onclick = takeBreak;
$('bpm').oninput = (e) => {
  song.bpm = +e.target.value;
  if (playing) {
    const pos = posOf(ctx.currentTime);
    anchor = { pos, time: ctx.currentTime, step: stepTime() };
  }
  numbers();
};
$('balanco').oninput = (e) => { song.balanco = +e.target.value; numbers(); replan(); };
let later;
$('players').oninput = (e) => {
  song.players = +e.target.value;
  numbers();
  clearTimeout(later);
  later = setTimeout(async () => { await seat(); tune(); }, 120);
};
for (const id of ['bpm', 'balanco', 'players']) $(id).onchange = remember;
$('reset').onclick = () => { song.patterns = [...original]; song.patterns.forEach((_, k) => drawRow(k)); replan(); remember(); $('grid').querySelector('.name').focus(); };
$('lang').onclick = () => { lang = lang === 'pt' ? 'en' : 'pt'; store.set('bateria-lang', lang); words(); };
$('share').onclick = async () => {
  remember();
  try { await navigator.clipboard.writeText(location.href); say('share', 'copied', 'share'); } catch { say('share', 'copyFailed', 'share'); }
};
$('wav').onclick = async () => {
  $('wav').disabled = true;
  clearTimeout(say.wav);
  $('wav').textContent = t().rendering;
  // A worker of its own, so that recording never interrupts what is playing.
  const w = new Worker('worker.js');
  try {
    const out = await new Promise((yes, no) => {
      w.onmessage = ({ data }) => (data.out instanceof Uint8Array ? yes(data.out) : no(new Error(data.error || data.out)));
      w.onerror = no;
      w.postMessage({ id: 1, fn: 'wav', args: [song, 8] });
    });
    const a = document.createElement('a');
    a.href = URL.createObjectURL(new Blob([out], { type: 'audio/wav' }));
    a.download = 'bateria-nota-dez.wav';
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 10000);
    $('wav').textContent = t().wav;
  } catch { say('wav', 'wavFailed', 'wav'); }
  w.terminate();
  $('wav').disabled = false;
};

text.pt.themes.forEach((_, i) => {
  const l = document.createElement('label'), r = document.createElement('input'), d = document.createElement('i');
  Object.assign(r, { type: 'radio', name: 'theme', value: i, checked: +(store.get('bateria-theme') || 0) === i });
  r.onchange = () => { store.set('bateria-theme', i); paintTheme(i); };
  d.dataset.theme = i;
  l.append(r, d);
  $('themes').append(l);
});
function paintTheme(i) {
  document.documentElement.dataset.theme = i;
  document.querySelector('meta[name=theme-color]').content = getComputedStyle(document.documentElement).getPropertyValue('--campo').trim();
  stage.colours();
}

async function seat() {
  const f = await ask('formation', song.players);
  Object.assign(song, { x: f.x, y: f.y });
  stage.set(f.players, { x: f.x, y: f.y });
  listen(); wake();
}

// ---- go -----------------------------------------------------------------
words();
paintTheme(+(store.get('bateria-theme') || 0));
try {
  kit = await ask('kit');
  original = kit.instruments.slice(0, kit.alas).map((i) => i.pattern);
  song.patterns = [...original];
  buildGrid();
  await recall();
  words();
  await seat();
  await tune();
  ready = true;
  $('wav').disabled = false;
} catch (e) {
  console.error(e);
  failed = true;
  $('error').hidden = false;
}
label();
addEventListener('hashchange', async () => { await recall(); words(); await seat(); replan(); tune(); });
