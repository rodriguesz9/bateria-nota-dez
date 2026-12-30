package samba

import (
	"encoding/binary"
	"io"
	"math"
)

// Room is a short stereo impulse response: concrete stands on both sides.
func Room() (left, right []float32) {
	n := samples(1.3)
	out := [2][]float32{make([]float32, n), make([]float32, n)}
	for c := range out {
		r := NewRNG(4242, uint64(c))
		lp, hp := lowpass(4800, 0.6), highpass(180, 0.7)
		for i := samples(0.012); i < n; i++ {
			t := float64(i) / SampleRate
			out[c][i] = float32(0.05 * decay(t, 1.15) * hp.run(lp.run(r.Bi())))
		}
		for e := 1; e <= 7; e++ { // first echoes from the stands
			at := samples(0.011*float64(e) + 0.008*r.Float())
			out[c][at] += float32(0.3 / float64(e) * (1 - 2*float64(e&1)))
		}
	}
	return out[0], out[1]
}

const (
	Wet    = 0.32 // how much of the room is mixed in
	Master = 0.42 // level into the soft limiter
)

// Limit is the soft ceiling at the end of the chain. The page uses the same curve.
func Limit(x float64) float64 { return 0.97 * math.Tanh(x) }

// Song is a short performance: call, groove, break, call, groove, end.
func Song(cycles int) []Section {
	out := []Section{Chamada}
	for i := range max(1, cycles) {
		if cycles >= 4 && i == cycles/2 {
			out = append(out, Paradinha, Chamada)
		}
		out = append(out, Levada)
	}
	return append(out, Final)
}

// Render plays the song and returns stereo audio in [-1, 1]. When dry is true
// the room and the limiter are left out.
func Render(s Settings, song []Section, dry bool) (left, right []float32) {
	cycle := s.StepTime() * Steps
	const start = 0.1 // room for strokes ahead of the first beat
	tail := 2.4
	if len(song) > 0 && song[len(song)-1] != Final {
		tail += cycle // the last strokes land at the end of the cycle, not at its start
	}
	total := samples(start + cycle*float64(max(0, len(song)-1)) + tail)
	left, right = make([]float32, total), make([]float32, total)
	place := Hear(Formation(s.Players), s.X, s.Y)
	count := Headcount(s.Players)
	type key struct{ inst, stroke, take int }
	cache := map[key][2][]float32{}
	for n, what := range song {
		for _, e := range s.Cycle(what, n) {
			k := key{e.Inst, e.Stroke, e.Take}
			hit, ok := cache[k]
			if !ok {
				people := 1
				if e.Inst < Alas {
					people = count[e.Inst]
				}
				hit[0], hit[1] = Hit(e.Inst, e.Stroke, people, e.Take, s.Seed)
				cache[k] = hit
			}
			p := Place{1, 0}
			if e.Inst < Alas {
				p = place[e.Inst]
			}
			at := samples(start + float64(n)*cycle + e.At - Lead)
			mixPanned(left[at:], right[at:], hit[0], hit[1], e.Gain*p.Gain*Master, p.Pan)
		}
	}
	if dry {
		return left, right
	}
	hl, hr := Room()
	wl, wr := convolve(left, hl), convolve(right, hr)
	for i := range left {
		left[i] = float32(Limit(float64(left[i] + Wet*wl[i])))
		right[i] = float32(Limit(float64(right[i] + Wet*wr[i])))
	}
	return left, right
}

// mixPanned follows the stereo panning rule of the Web Audio StereoPannerNode,
// so the file and the page sound the same.
func mixPanned(l, r, inL, inR []float32, gain, pan float64) {
	x := pan
	if pan <= 0 {
		x = pan + 1
	}
	c, s := math.Cos(x*math.Pi/2), math.Sin(x*math.Pi/2)
	ll, rl, lr, rr := 1.0, c, 0.0, s
	if pan > 0 {
		ll, rl, lr, rr = c, 0, s, 1
	}
	a, b, d, e := float32(gain*ll), float32(gain*rl), float32(gain*lr), float32(gain*rr)
	n := min(len(l), len(inL))
	for i := range n {
		l[i] += a*inL[i] + b*inR[i]
		r[i] += d*inL[i] + e*inR[i]
	}
}

// WAV encodes stereo audio as 16-bit PCM.
func WAV(w io.Writer, left, right []float32) error {
	data := len(left) * 4
	b := make([]byte, 0, 44+data)
	le := binary.LittleEndian
	b = append(b, "RIFF"...)
	b = le.AppendUint32(b, uint32(36+data))
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, 16)
	b = le.AppendUint16(b, 1) // PCM
	b = le.AppendUint16(b, 2) // channels
	b = le.AppendUint32(b, SampleRate)
	b = le.AppendUint32(b, SampleRate*4)
	b = le.AppendUint16(b, 4)
	b = le.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = le.AppendUint32(b, uint32(data))
	for i := range left {
		for _, v := range [2]float32{left[i], right[i]} {
			v = max(-1, min(1, v))
			b = le.AppendUint16(b, uint16(int16(math.Round(float64(v)*32767))))
		}
	}
	_, err := w.Write(b)
	return err
}
