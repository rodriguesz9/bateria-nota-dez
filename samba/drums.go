package samba

import "math"

// Vibration modes of an ideal circular membrane, as ratios of the fundamental.
// They are zeros of Bessel functions (j01, j11, j21, j02, j31, j12) over j01,
// and they are why a drum does not sound like a string.
var membrane = [6]float64{1, 1.5933, 2.1355, 2.2954, 2.6531, 2.9173}

func samples(sec float64) int { return int(sec * SampleRate) }

// decay is the gain after t seconds for a sound that falls 60 dB in t60.
func decay(t, t60 float64) float64 { return math.Exp(-6.9078 * t / t60) }

// skin adds the ringing membrane. bend is how far above its resting pitch the
// skin starts: a hard stroke stretches it, and the note falls as it relaxes.
func skin(out []float64, freq, bend, bendTime, t60, bright, level float64) {
	for m, ratio := range membrane {
		amp := level * math.Pow(bright, float64(m))
		life := t60 / (1 + 0.9*float64(m))
		phase := 0.0
		for i := range out {
			t := float64(i) / SampleRate
			env := decay(t, life)
			if env < 1e-4 {
				break
			}
			f := freq * ratio * (1 + bend*math.Exp(-t/bendTime))
			phase += 2 * math.Pi * f / SampleRate
			attack := math.Min(1, t/0.0012)
			out[i] += amp * env * attack * math.Sin(phase)
		}
	}
}

// hiss adds filtered noise that dies in t60: sticks, snare wires, platinelas.
func hiss(out []float64, r *RNG, f *biquad, t60, level float64) {
	for i := range out {
		env := decay(float64(i)/SampleRate, t60)
		if env < 1e-4 {
			break
		}
		out[i] += level * env * f.run(r.Bi())
	}
}

func surdo(freq float64, open bool) voice {
	return func(r *RNG, tune float64) []float64 {
		life, size := 1.05, 0.95
		if !open {
			life, size = 0.2, 0.3
		}
		out := make([]float64, samples(size))
		skin(out, freq*tune, 0.16, 0.035, life, 0.42, 0.95)
		hiss(out, r, lowpass(900, 0.7), 0.05, 0.9) // the padded mallet
		return out
	}
}

func caixa(accent bool) voice {
	return func(r *RNG, tune float64) []float64 {
		out := make([]float64, samples(0.26))
		wires, stick := 0.13, 0.35
		if accent {
			wires, stick = 0.2, 0.8
		}
		skin(out, 232*tune, 0.1, 0.012, 0.13, 0.72, 0.36)
		hiss(out, r, bandpass(3900*tune, 0.55), wires, 1.25)
		hiss(out, r, highpass(6500, 0.7), wires*0.7, 0.32)
		hiss(out, r, bandpass(1900, 1), 0.018, stick*1.6)
		return out
	}
}

func repique(freq, life, bright float64) voice {
	return func(r *RNG, tune float64) []float64 {
		out := make([]float64, samples(0.42))
		skin(out, freq*tune, 0.14, 0.014, life, bright, 0.55)
		hiss(out, r, bandpass(2600, 0.8), 0.025, 1.3)
		return out
	}
}

func rim(r *RNG, tune float64) []float64 {
	out := make([]float64, samples(0.16))
	for i, m := range []float64{1130, 1790, 2870, 4210} {
		skinless(out, m*tune, 0.09-0.015*float64(i), 0.34/float64(i+1))
	}
	hiss(out, r, bandpass(3400, 1.2), 0.02, 1.1)
	return out
}

// skinless adds one plain decaying partial, the building block of metal.
func skinless(out []float64, freq, t60, level float64) {
	w := 2 * math.Pi * freq / SampleRate
	for i := range out {
		t := float64(i) / SampleRate
		env := decay(t, t60)
		if env < 1e-4 {
			break
		}
		out[i] += level * env * math.Min(1, t/0.0004) * math.Sin(w*float64(i))
	}
}

func tamborim(level float64) voice {
	return func(r *RNG, tune float64) []float64 {
		out := make([]float64, samples(0.17))
		skin(out, 655*tune, 0.12, 0.006, 0.1, 0.8, 0.5*level)
		// The plastic multi-rod stick lands as a few cracks, not one.
		for n := 0; n < 3; n++ {
			at := int(r.Float() * 0.0022 * SampleRate)
			hiss(out[at:], r, bandpass(4300*tune, 0.8), 0.022, 0.95*level)
		}
		return out
	}
}

func agogo(freq float64) voice {
	return func(r *RNG, tune float64) []float64 {
		out := make([]float64, samples(0.5))
		for _, p := range [][3]float64{{1, .5, .42}, {1.504, .34, .2}, {2.73, .26, .24}, {4.08, .16, .13}, {5.62, .1, .1}} {
			skinless(out, freq*tune*p[0], p[1], p[2])
		}
		hiss(out, r, bandpass(5200, 1), 0.008, 0.7)
		return out
	}
}

func chocalho(accent bool) voice {
	return func(r *RNG, tune float64) []float64 {
		out := make([]float64, samples(0.12))
		width, level := 0.013, 0.7
		if accent {
			width, level = 0.018, 1.15
		}
		f, g := bandpass(7600*tune, 0.8), highpass(4200, 0.7)
		for i := range out {
			// Jingles slide, then hit: the noise swells before it falls.
			t := float64(i)/SampleRate - 0.022
			w := width
			if t > 0 {
				w *= 1.7
			}
			out[i] = level * math.Exp(-t*t/(2*w*w)) * g.run(f.run(r.Bi())) * 1.6
		}
		return out
	}
}

// cuica is friction, not a stroke: a damp cloth pulls a stick fixed to the
// skin, which sticks and slips like a violin string. from and to are the pitch
// at either end of the pull.
func cuica(from, to, length float64) voice {
	return func(r *RNG, tune float64) []float64 {
		out := make([]float64, samples(length))
		body, air := bandpass(820*tune, 1.1), bandpass(1700, 0.9)
		phase, wobble := 0.0, 0.0
		for i := range out {
			x := float64(i) / float64(len(out))
			wobble += 0.004 * (r.Bi() - wobble)
			f := tune * from * math.Pow(to/from, math.Sin(x*math.Pi/2)) * (1 + 0.5*wobble)
			phase += f / SampleRate
			phase -= math.Floor(phase)
			saw := 1 - 2*phase
			if phase < 0.12 { // the slip takes time; this keeps aliasing down
				saw = -1 + 2*phase/0.12*0.88
			}
			env := math.Pow(math.Sin(math.Pi*math.Pow(x, 0.6)), 0.8)
			s := saw + 0.12*r.Bi()
			out[i] = env * (1.1*body.run(s) + 0.45*air.run(s) + 0.3*math.Sin(2*math.Pi*phase))
		}
		return out
	}
}

// apito is the mestre's whistle; the pea inside chops the tone at about 38 Hz.
func apito(length float64) voice {
	return func(r *RNG, tune float64) []float64 {
		out := make([]float64, samples(length))
		breath := bandpass(2900, 2)
		phase := 0.0
		for i := range out {
			t := float64(i) / SampleRate
			env := math.Min(1, t/0.012) * math.Min(1, (length-t)/0.03)
			pea := 0.62 + 0.38*math.Sin(2*math.Pi*38*t)
			phase += 2 * math.Pi * (2780 + 70*pea) * tune / SampleRate
			out[i] = env * pea * (0.42*math.Sin(phase) + 0.1*math.Sin(2*phase) + 0.35*breath.run(r.Bi()))
		}
		return out
	}
}
