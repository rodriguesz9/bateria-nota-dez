// Keeps the Go engine off the main thread. Messages: {id, fn, args} -> {id, out}.
importScripts('wasm_exec.js');

const go = new Go();
const ready = fetch('bateria.wasm')
  .then((r) => { if (!r.ok) throw new Error(`bateria.wasm: ${r.status}`); return r.arrayBuffer(); })
  .then((b) => WebAssembly.instantiate(b, go.importObject))
  .then(({ instance }) => { go.run(instance); });

onmessage = async ({ data: { id, fn, args } }) => {
  try {
    await ready;
    const out = self.bateria[fn](...args);
    const move = Array.isArray(out) ? out.filter(ArrayBuffer.isView).map((v) => v.buffer) : ArrayBuffer.isView(out) ? [out.buffer] : [];
    postMessage({ id, out }, move);
  } catch (e) {
    postMessage({ id, error: String(e) });
  }
};
