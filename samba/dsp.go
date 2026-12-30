// Package samba builds an escola de samba percussion section from arithmetic:
// every drum is synthesised, every player has a place on the avenue and a
// slightly different hand, and no audio sample is ever loaded.
package samba

import "math"

// SampleRate is the only rate the engine works in.
const SampleRate = 44100

// RNG is a splitmix64 generator. The engine never uses the clock or the global
// random source, so the same seed always gives the same bateria.
type RNG struct{ s uint64 }

// NewRNG mixes any number of integers into one independent stream.
func NewRNG(seeds ...uint64) *RNG {
	r := &RNG{s: 0x9e3779b97f4a7c15}
	for _, v := range seeds {
		r.s ^= v * 0xbf58476d1ce4e5b9
		r.next()
	}
	return r
}

func (r *RNG) next() uint64 {
	r.s += 0x9e3779b97f4a7c15
	z := r.s
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

// Float returns a number in [0, 1).
func (r *RNG) Float() float64 { return float64(r.next()>>11) / (1 << 53) }

// Bi returns a number in [-1, 1).
func (r *RNG) Bi() float64 { return 2*r.Float() - 1 }

// Norm returns a normal deviate clipped to ±2.5, so nobody is ever absurdly late.
func (r *RNG) Norm() float64 {
	n := math.Sqrt(-2*math.Log(1-r.Float())) * math.Cos(2*math.Pi*r.Float())
	return math.Max(-2.5, math.Min(2.5, n))
}

// biquad is the usual second-order filter (RBJ cookbook coefficients).
type biquad struct{ b0, b1, b2, a1, a2, x1, x2, y1, y2 float64 }

func (f *biquad) run(x float64) float64 {
	y := f.b0*x + f.b1*f.x1 + f.b2*f.x2 - f.a1*f.y1 - f.a2*f.y2
	f.x2, f.x1, f.y2, f.y1 = f.x1, x, f.y1, y
	return y
}

func design(freq, q float64) (cos, alpha float64) {
	w := 2 * math.Pi * math.Min(freq, SampleRate*0.45) / SampleRate
	return math.Cos(w), math.Sin(w) / (2 * q)
}

func lowpass(freq, q float64) *biquad {
	c, a := design(freq, q)
	n := 1 + a
	return &biquad{b0: (1 - c) / 2 / n, b1: (1 - c) / n, b2: (1 - c) / 2 / n, a1: -2 * c / n, a2: (1 - a) / n}
}

func highpass(freq, q float64) *biquad {
	c, a := design(freq, q)
	n := 1 + a
	return &biquad{b0: (1 + c) / 2 / n, b1: -(1 + c) / n, b2: (1 + c) / 2 / n, a1: -2 * c / n, a2: (1 - a) / n}
}

func bandpass(freq, q float64) *biquad {
	c, a := design(freq, q)
	n := 1 + a
	return &biquad{b0: a / n, b2: -a / n, a1: -2 * c / n, a2: (1 - a) / n}
}

// fft is an in-place radix-2 transform; len(re) must be a power of two.
func fft(re, im []float64, inverse bool) {
	n := len(re)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			re[i], re[j] = re[j], re[i]
			im[i], im[j] = im[j], im[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		ang := -2 * math.Pi / float64(size)
		if inverse {
			ang = -ang
		}
		half := size / 2
		for k := 0; k < half; k++ {
			wi, wr := math.Sincos(ang * float64(k))
			for a := k; a < n; a += size {
				b := a + half
				tr, ti := re[b]*wr-im[b]*wi, re[b]*wi+im[b]*wr
				re[b], im[b] = re[a]-tr, im[a]-ti
				re[a], im[a] = re[a]+tr, im[a]+ti
			}
		}
	}
	if inverse {
		for i := range re {
			re[i] /= float64(n)
			im[i] /= float64(n)
		}
	}
}

// convolve returns the first len(x) samples of x * h, by overlap-add.
func convolve(x, h []float32) []float32 {
	size := 1
	for size < 2*len(h) {
		size <<= 1
	}
	block := size - len(h) + 1
	hr, hi := make([]float64, size), make([]float64, size)
	for i, v := range h {
		hr[i] = float64(v)
	}
	fft(hr, hi, false)
	out := make([]float32, len(x))
	re, im := make([]float64, size), make([]float64, size)
	for at := 0; at < len(x); at += block {
		clear(re)
		clear(im)
		for i := 0; i < block && at+i < len(x); i++ {
			re[i] = float64(x[at+i])
		}
		fft(re, im, false)
		for i := range re {
			re[i], im[i] = re[i]*hr[i]-im[i]*hi[i], re[i]*hi[i]+im[i]*hr[i]
		}
		fft(re, im, true)
		for i := 0; i < size && at+i < len(x); i++ {
			out[at+i] += float32(re[i])
		}
	}
	return out
}
