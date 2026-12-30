package samba

import "math"

// voice makes one stroke by one player. tune is close to 1 and differs from
// player to player, because no two drums are ever tuned alike.
type voice func(r *RNG, tune float64) []float64

// Stroke is one way of playing an instrument, written as one letter.
type Stroke struct {
	Symbol byte
	Name   string
	Level  float64
	make   voice
}

// Instrument is one ala (wing) of the bateria.
type Instrument struct {
	ID, Name string
	Strokes  []Stroke
	Pattern  string  // sixteen sixteenth notes; '.' rests
	Share    float64 // part of the players; 0 for the mestre's whistle
	Gain     float64
	Loose    float64 // typical timing spread between players, in seconds
	detune   float64
}

// Steps is the length of a pattern: two bars of 2/4 in sixteenth notes.
const Steps = 16

// Kit is the whole bateria. The patterns are a simplified, playable
// arrangement; every real escola has its own, and is proud of it.
var Kit = []Instrument{
	{"primeira", "Surdo de primeira", []Stroke{{'X', "aberto", 1, surdo(58, true)}, {'x', "abafado", .6, surdo(58, false)}},
		"....X.......X...", .045, 1.15, .004, .012},
	{"segunda", "Surdo de segunda", []Stroke{{'X', "aberto", 1, surdo(70, true)}, {'x', "abafado", .6, surdo(70, false)}},
		"X...x...X...x...", .045, .92, .004, .012},
	{"terceira", "Surdo de terceira", []Stroke{{'X', "aberto", .85, surdo(94, true)}, {'x', "abafado", .5, surdo(94, false)}},
		"..X...XX..X.X...", .05, .5, .005, .012},
	{"caixa", "Caixa", []Stroke{{'X', "acento", 1, caixa(true)}, {'x', "leve", .36, caixa(false)}},
		"XxxXxxXxxxXxXxxX", .34, .6, .006, .03},
	{"repique", "Repique", []Stroke{{'X', "aberto", 1, repique(262, .3, .6)}, {'x', "mão", .5, repique(236, .12, .45)}, {'o', "aro", .75, rim}},
		"XxoxXxoxXxoxXxXx", .11, .78, .005, .025},
	{"tamborim", "Tamborim", []Stroke{{'X', "batida", 1, tamborim(1)}, {'x', "leve", .42, tamborim(.8)}},
		"X.X.XX.X.X.XX.X.", .15, .98, .005, .03},
	{"chocalho", "Chocalho", []Stroke{{'X', "acento", 1, chocalho(true)}, {'x', "leve", .5, chocalho(false)}},
		"XxxxXxxxXxxxXxxx", .1, .18, .006, .04},
	{"agogo", "Agogô", []Stroke{{'A', "agudo", .9, agogo(1046)}, {'G', "grave", 1, agogo(784)}},
		"A.A.GG.A.A.GG.G.", .08, .33, .005, .008},
	{"cuica", "Cuíca", []Stroke{{'A', "agudo", .9, cuica(430, 660, .17)}, {'G', "grave", 1, cuica(330, 262, .2)}},
		"A..A..G...A.G...", .08, .22, .008, .03},
	{"apito", "Apito", []Stroke{{'X', "longo", 1, apito(.42)}, {'x', "curto", .9, apito(.11)}},
		"................", 0, .3, 0, 0},
}

// Alas is the number of instruments with players (everything but the whistle).
const Alas = 9

const whistle = 9

// Lead is how much earlier than its nominal time a rendered stroke starts, so
// that players who rush have room to do it.
const Lead = 0.025

// Takes is how many different versions of each stroke exist; they rotate.
const Takes = 3

func (in *Instrument) stroke(symbol byte) int {
	for i := range in.Strokes {
		if in.Strokes[i].Symbol == symbol {
			return i
		}
	}
	return -1
}

// Hit renders one stroke of instrument k by all its players, in stereo.
// Players differ in tuning, strength, place and, above all, timing.
func Hit(k, stroke, players, take int, seed uint64) (left, right []float32) {
	in := &Kit[k]
	st := &in.Strokes[stroke]
	players = max(1, players)
	// A few distinct drums are enough: past that the ear hears a crowd.
	pool := make([][]float64, min(players, 7))
	size := 0
	for i := range pool {
		r := NewRNG(seed, uint64(k), uint64(stroke), uint64(take), uint64(i))
		tune := 1 + in.detune*NewRNG(seed, uint64(k), uint64(i)).Bi()
		pool[i] = st.make(r, tune)
		size = max(size, len(pool[i]))
	}
	size += samples(2*Lead) + 1
	left, right = make([]float32, size), make([]float32, size)
	for p := range players {
		person := NewRNG(seed, uint64(k), uint64(p), 77) // habits: stay for life
		now := NewRNG(seed, uint64(k), uint64(p), uint64(stroke), uint64(take), 78)
		late, side := 0.0, 0.0
		if players > 1 {
			late = in.Loose * (0.7*person.Norm() + 0.7*now.Norm())
			side = 0.75 * person.Bi()
		}
		at := samples(Lead + math.Max(-Lead, math.Min(Lead, late)))
		amp := 1 + 0.18*now.Bi()
		angle := (side + 1) * math.Pi / 4
		gl, gr := float32(amp*math.Cos(angle)*math.Sqrt2), float32(amp*math.Sin(angle)*math.Sqrt2)
		for i, v := range pool[p%len(pool)] {
			left[at+i] += gl * float32(v)
			right[at+i] += gr * float32(v)
		}
	}
	// Low drums add up almost in phase and high ones do not, so loudness is set
	// from the energy of the result: it grows only a little with the crowd.
	one, all := 0.0, 0.0
	for _, v := range pool[0] {
		one += 2 * v * v
	}
	for i := range left {
		all += float64(left[i])*float64(left[i]) + float64(right[i])*float64(right[i])
	}
	level := float32(st.Level * in.Gain * math.Pow(float64(players), 0.07) * math.Sqrt(one/all))
	for i := range left {
		left[i] *= level
		right[i] *= level
	}
	return left, right
}
