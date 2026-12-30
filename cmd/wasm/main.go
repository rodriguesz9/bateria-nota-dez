//go:build js && wasm

// Command wasm exposes the engine to the page's worker as a global "bateria".
package main

import (
	"bytes"
	"strings"
	"syscall/js"
	"unsafe"

	"github.com/rodriguesz9/bateria-nota-dez/samba"
)

type (
	obj  = map[string]any
	list = []any
)

func main() {
	fn := func(f func(a []js.Value) any) js.Func {
		return js.FuncOf(func(_ js.Value, a []js.Value) any { return f(a) })
	}
	js.Global().Set("bateria", obj{
		"kit": fn(kit), "hit": fn(hit), "room": fn(room), "cycle": fn(cycle),
		"formation": fn(formation), "hear": fn(hear), "check": fn(check), "wav": fn(wav),
	})
	select {}
}

func floats(v []float32) js.Value {
	raw := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(v))), len(v)*4)
	b := js.Global().Get("Uint8Array").New(len(raw))
	js.CopyBytesToJS(b, raw)
	return js.Global().Get("Float32Array").New(b.Get("buffer"))
}

func pair(l, r []float32) any { return list{floats(l), floats(r)} }

// settings reads {bpm, balanco, players, seed, patterns, muted, x, y}.
func settings(v js.Value) samba.Settings {
	s := samba.Default()
	s.BPM, s.Balanco = v.Get("bpm").Float(), v.Get("balanco").Float()
	s.Players, s.Seed = v.Get("players").Int(), uint64(v.Get("seed").Int())
	s.X, s.Y = v.Get("x").Float(), v.Get("y").Float()
	for i := range s.Patterns {
		s.Patterns[i] = v.Get("patterns").Index(i).String()
		s.Muted[i] = v.Get("muted").Index(i).Bool()
	}
	return s
}

func kit([]js.Value) any {
	var out list
	for _, in := range samba.Kit {
		var strokes list
		for _, st := range in.Strokes {
			strokes = append(strokes, obj{"symbol": string(st.Symbol), "level": st.Level})
		}
		out = append(out, obj{"id": in.ID, "pattern": in.Pattern, "strokes": strokes})
	}
	return obj{
		"instruments": out, "alas": samba.Alas, "takes": samba.Takes, "lead": samba.Lead,
		"rate": samba.SampleRate, "wet": samba.Wet, "master": samba.Master,
	}
}

func hit(a []js.Value) any {
	k, people := a[0].Int(), 1
	if k < samba.Alas {
		people = samba.Headcount(a[2].Int())[k]
	}
	return pair(samba.Hit(k, a[1].Int(), people, a[3].Int(), uint64(a[4].Int())))
}

func room([]js.Value) any { return pair(samba.Room()) }

// cycle returns events as [position in steps, step, instrument, stroke, take, gain].
func cycle(a []js.Value) any {
	s := settings(a[0])
	out := list{}
	for _, e := range s.Cycle(samba.Section(a[1].Int()), a[2].Int()) {
		out = append(out, list{e.At / s.StepTime(), e.Step, e.Inst, e.Stroke, e.Take, e.Gain})
	}
	return out
}

func formation(a []js.Value) any {
	n := a[0].Int()
	out := list{}
	for _, p := range samba.Formation(n) {
		out = append(out, list{p.Inst, p.X, p.Y})
	}
	x, y := samba.Front(n)
	return obj{"players": out, "x": x, "y": y}
}

func hear(a []js.Value) any {
	out := list{}
	for _, p := range samba.Hear(samba.Formation(a[0].Int()), a[1].Float(), a[2].Float()) {
		out = append(out, list{p.Gain, p.Pan})
	}
	return out
}

func check(a []js.Value) any {
	s := settings(a[0])
	return s.Check() == nil
}

func wav(a []js.Value) any {
	s := settings(a[0])
	l, r := samba.Render(s, samba.Song(a[1].Int()), false)
	var b bytes.Buffer
	if err := samba.WAV(&b, l, r); err != nil {
		return strings.Clone(err.Error())
	}
	out := js.Global().Get("Uint8Array").New(b.Len())
	js.CopyBytesToJS(out, b.Bytes())
	return out
}
