package samba

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

// peakFreq finds the strongest frequency between lo and hi, in Hz.
func peakFreq(x []float32, lo, hi float64) float64 {
	n := 1 << 16
	re, im := make([]float64, n), make([]float64, n)
	for i := 0; i < len(x) && i < n; i++ {
		re[i] = float64(x[i])
	}
	fft(re, im, false)
	best, at := 0.0, 0
	for i := int(lo * float64(n) / SampleRate); i < int(hi*float64(n)/SampleRate); i++ {
		if p := re[i]*re[i] + im[i]*im[i]; p > best {
			best, at = p, i
		}
	}
	return float64(at) * SampleRate / float64(n)
}

func energy(x []float32) (e float64) {
	for _, v := range x {
		e += float64(v) * float64(v)
	}
	return e
}

func index(t *testing.T, id string) int {
	t.Helper()
	for i := range Kit {
		if Kit[i].ID == id {
			return i
		}
	}
	t.Fatalf("no instrument %q", id)
	return -1
}

func TestSurdosAreTunedLowToHigh(t *testing.T) {
	t.Parallel()
	last := 0.0
	for i, want := range []float64{58, 70, 94} {
		l, _ := Hit(i, 0, 1, 0, 1)
		got := peakFreq(l, 30, 400)
		if math.Abs(got-want) > want*0.06 {
			t.Errorf("%s rings at %.1f Hz, want about %.0f", Kit[i].ID, got, want)
		}
		if got <= last {
			t.Errorf("%s is not higher than the drum before it", Kit[i].ID)
		}
		last = got
	}
}

func TestMuffledStrokeIsShorter(t *testing.T) {
	t.Parallel()
	open, _ := Hit(0, 0, 1, 0, 1)
	shut, _ := Hit(0, 1, 1, 0, 1)
	tail := samples(0.27)
	if energy(shut[tail:])/energy(shut) > 0.1*energy(open[tail:])/energy(open) {
		t.Error("the muffled surdo keeps ringing")
	}
}

func TestAgogoBellsHaveTwoNotes(t *testing.T) {
	t.Parallel()
	k := index(t, "agogo")
	hi, _ := Hit(k, 0, 1, 0, 1)
	lo, _ := Hit(k, 1, 1, 0, 1)
	ratio := peakFreq(hi, 600, 1200) / peakFreq(lo, 600, 1200)
	if ratio < 1.28 || ratio > 1.4 { // a fourth is 4/3
		t.Errorf("interval between bells is %.3f, want about a fourth", ratio)
	}
}

func TestEveryStrokeIsCleanAudio(t *testing.T) {
	t.Parallel()
	for k := range Kit {
		for s := range Kit[k].Strokes {
			for _, players := range []int{1, 20} {
				l, r := Hit(k, s, players, 0, 3)
				peak, sum := 0.0, 0.0
				for _, ch := range [][]float32{l, r} {
					for _, v := range ch {
						if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
							t.Fatalf("%s/%d is not a number", Kit[k].ID, s)
						}
						peak = max(peak, math.Abs(float64(v)))
						sum += float64(v)
					}
				}
				if peak < 0.02 || peak > 4 {
					t.Errorf("%s/%d with %d players peaks at %.3f", Kit[k].ID, s, players, peak)
				}
				if dc := sum / float64(2*len(l)); math.Abs(dc) > 0.02*peak {
					t.Errorf("%s/%d has a DC offset of %.4f", Kit[k].ID, s, dc)
				}
				if end := math.Abs(float64(l[len(l)-1])); end > 0.01*peak {
					t.Errorf("%s/%d is cut off at the end", Kit[k].ID, s)
				}
			}
		}
	}
}

func TestSameSeedSameBateria(t *testing.T) {
	t.Parallel()
	a, _ := Hit(3, 0, 40, 1, 9)
	b, _ := Hit(3, 0, 40, 1, 9)
	c, _ := Hit(3, 0, 40, 1, 10)
	same, differ := true, false
	for i := range a {
		same = same && a[i] == b[i]
		differ = differ || i < len(c) && a[i] != c[i]
	}
	if !same || !differ {
		t.Errorf("same seed repeats: %v; new seed differs: %v", same, differ)
	}
}

func TestStraightTimeWithoutBalanco(t *testing.T) {
	t.Parallel()
	s := Default()
	s.Balanco = 0
	for _, e := range s.Cycle(Levada, 4) {
		if want := float64(e.Step) * s.StepTime(); math.Abs(e.At-want) > 1e-12 {
			t.Fatalf("step %d falls at %v, want %v", e.Step, e.At, want)
		}
	}
}

func TestBalancoRushesTheEndOfEachBeat(t *testing.T) {
	t.Parallel()
	s := Default()
	var sum, count [4]float64
	for n := range 60 {
		for _, e := range s.Cycle(Levada, n) {
			sum[e.Step%4] += e.At/s.StepTime() - float64(e.Step)
			count[e.Step%4]++
		}
	}
	for i := range sum {
		if got := sum[i] / count[i]; math.Abs(got-Swing[i]) > 0.005 {
			t.Errorf("sixteenth %d is off by %.4f of a step, want %.4f", i+1, got, Swing[i])
		}
	}
}

func TestSoundLandsWhereTheEventSays(t *testing.T) {
	t.Parallel()
	s := Default()
	s.Balanco, s.Players = 0, MinPlayers
	for i := range s.Muted {
		s.Muted[i] = i != 5
	}
	s.Patterns[5] = "....X..........."
	l, _ := Render(s, []Section{Levada}, true)
	peak := 0.0
	for _, v := range l {
		peak = max(peak, math.Abs(float64(v)))
	}
	for i, v := range l {
		if math.Abs(float64(v)) > 0.15*peak {
			got, want := float64(i)/SampleRate, 0.1+4*s.StepTime()
			if math.Abs(got-want) > 0.003 {
				t.Errorf("tamborim sounds at %.4f s, want %.4f", got, want)
			}
			return
		}
	}
	t.Fatal("silence")
}

func TestACrowdSpreadsTheAttack(t *testing.T) {
	t.Parallel()
	spread := func(players int) float64 {
		l, _ := Hit(5, 0, players, 0, 5)
		total, acc, lo := energy(l), 0.0, -1
		for i, v := range l {
			acc += float64(v) * float64(v)
			if lo < 0 && acc > 0.1*total {
				lo = i
			}
			if acc > 0.6*total {
				return float64(i-lo) / SampleRate
			}
		}
		return 0
	}
	if one, many := spread(1), spread(40); many < 1.5*one {
		t.Errorf("40 tamborins spread over %.4f s, one over %.4f s", many, one)
	}
}

func TestFormationPlacesEverybody(t *testing.T) {
	t.Parallel()
	for n := MinPlayers; n <= MaxPlayers; n++ {
		want, got, seen := Headcount(n), [Alas]int{}, map[[2]float64]bool{}
		people := Formation(n)
		for _, p := range people {
			if p.Inst < 0 {
				t.Fatalf("%d players: somebody has no instrument", n)
			}
			got[p.Inst]++
			seen[[2]float64{p.X, p.Y}] = true
		}
		if got != want || len(people) != n || len(seen) != n {
			t.Fatalf("%d players: got %v, want %v, %d places", n, got, want, len(seen))
		}
	}
}

func TestWalkingUpToTheCuicasBringsThemOut(t *testing.T) {
	t.Parallel()
	people := Formation(250)
	k := index(t, "cuica")
	x, y, n := 0.0, 0.0, 0.0
	for _, p := range people {
		if p.Inst == k {
			x, y, n = x+p.X, y+p.Y, n+1
		}
	}
	fx, fy := Front(250)
	for i, p := range Hear(people, fx, fy) {
		if math.Abs(p.Gain-1) > 1e-9 {
			t.Errorf("%s: gain at the front is %v, want 1", Kit[i].ID, p.Gain)
		}
	}
	near := Hear(people, x/n, y/n)
	for i, p := range near {
		if i != k && p.Gain >= near[k].Gain {
			t.Errorf("%s (%.2f) is louder than the cuícas (%.2f) beside the cuícas", Kit[i].ID, p.Gain, near[k].Gain)
		}
		if math.Abs(p.Pan) > 1 {
			t.Errorf("%s: pan %v", Kit[i].ID, p.Pan)
		}
	}
}

func TestConvolveMatchesTheDefinition(t *testing.T) {
	t.Parallel()
	r := NewRNG(1)
	x, h := make([]float32, 700), make([]float32, 90)
	for i := range x {
		x[i] = float32(r.Bi())
	}
	for i := range h {
		h[i] = float32(r.Bi())
	}
	for i, got := range convolve(x, h) {
		want := 0.0
		for j := 0; j < len(h) && j <= i; j++ {
			want += float64(h[j]) * float64(x[i-j])
		}
		if math.Abs(float64(got)-want) > 1e-4 {
			t.Fatalf("sample %d is %v, want %v", i, got, want)
		}
	}
}

func TestParadinhaStopsTheBand(t *testing.T) {
	t.Parallel()
	s := Default()
	for _, e := range s.Cycle(Paradinha, 3) {
		id := Kit[e.Inst].ID
		if e.Step > 6 && id != "tamborim" && id != "agogo" && id != "apito" {
			t.Errorf("%s plays on step %d of the paradinha", id, e.Step+1)
		}
	}
	for what, parts := range breaks {
		for id, p := range parts {
			if err := CheckPattern(index(t, id), p); err != nil {
				t.Errorf("section %d: %v", what, err)
			}
		}
	}
}

func TestSettingsAreChecked(t *testing.T) {
	t.Parallel()
	good := Default()
	if err := good.Check(); err != nil {
		t.Fatal(err)
	}
	for name, spoil := range map[string]func(*Settings){
		"andamento": func(s *Settings) { s.BPM = math.NaN() },
		"balanço":   func(s *Settings) { s.Balanco = -1 },
		"ritmistas": func(s *Settings) { s.Players = 301 },
		"padrão":    func(s *Settings) { s.Patterns[0] = "X" },
		"toque":     func(s *Settings) { s.Patterns[0] = "Z..............." },
	} {
		s := Default()
		spoil(&s)
		if err := s.Check(); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got error %v", name, err)
		}
	}
}

func TestMixIsLoudButNeverClips(t *testing.T) {
	t.Parallel()
	for _, players := range []int{MinPlayers, 60, MaxPlayers} {
		s := Default()
		s.Players = players
		s.X, s.Y = Front(players)
		l, r := Render(s, []Section{Levada, Levada}, false)
		peak := 0.0
		for i := range l {
			peak = max(peak, math.Abs(float64(l[i])), math.Abs(float64(r[i])))
		}
		rms := math.Sqrt(energy(l[:samples(3)]) / float64(samples(3)))
		t.Logf("%d players: peak %.2f, rms %.1f dBFS", players, peak, 20*math.Log10(rms))
		if peak > 0.97 || rms < 0.07 || rms > 0.35 {
			t.Errorf("%d players: peak %.3f, rms %.3f", players, peak, rms)
		}
	}
}

func TestWAVHeader(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	if err := WAV(&b, []float32{0, 2}, []float32{-2, .5}); err != nil {
		t.Fatal(err)
	}
	v := b.Bytes()
	if len(v) != 52 || string(v[:4]) != "RIFF" || string(v[8:12]) != "WAVE" ||
		binary.LittleEndian.Uint32(v[4:]) != 44 || binary.LittleEndian.Uint32(v[40:]) != 8 {
		t.Fatalf("bad header: % x", v)
	}
	if got := int16(binary.LittleEndian.Uint16(v[48:])); got != 32767 {
		t.Errorf("overload became %d, want 32767", got)
	}
}

func TestLoopEndsInSilence(t *testing.T) {
	t.Parallel()
	for _, bpm := range []float64{60, 90, 100, 170} {
		s := Default()
		s.BPM, s.Players = bpm, 20
		l, r := Render(s, []Section{Levada, Levada}, false)
		end := len(l) - samples(0.05)
		if e := energy(l[end:]) + energy(r[end:]); e > 1e-5*(energy(l)+energy(r)) {
			t.Errorf("at %v bpm the file ends before the sound does", bpm)
		}
	}
}

func TestNoApitoLeavesOnlyTheBand(t *testing.T) {
	t.Parallel()
	s := Default()
	whistles := func() (n int) {
		for _, what := range []Section{Levada, Chamada, Paradinha, Final} {
			for _, e := range s.Cycle(what, 0) {
				if e.Inst >= Alas {
					n++
				}
			}
		}
		return n
	}
	if whistles() == 0 {
		t.Error("the whistle should lead the calls by default")
	}
	s.NoApito = true
	if whistles() != 0 {
		t.Error("the whistle still plays")
	}
}
