package samba

import (
	"fmt"
	"math"
)

// Swing is where each sixteenth of a beat falls, as a fraction of a sixteenth.
// Studies of recorded samba agree on the shape: the beat stays put while the
// third and fourth sixteenths come early. The exact amounts here were chosen
// for this project and are not measurements.
var Swing = [4]float64{0, 0.02, -0.09, -0.15}

// Section is what the bateria is doing for the next sixteen steps.
type Section int

const (
	Levada    Section = iota // the groove
	Chamada                  // the repique calls everybody in
	Paradinha                // the band stops dead and the light drums answer
	Final                    // one last stroke
)

// breaks holds the fixed parts, by instrument ID. Anything absent is silent.
var breaks = map[Section]map[string]string{
	Chamada: {
		"apito": "X...............", "repique": "X..X..X.XXXXXxXx",
		"caixa": "............xxXX", "terceira": "............X.X.",
	},
	Paradinha: {
		"apito": "..........x.x...", "primeira": "X..X..X.........", "segunda": "X..X..X.........",
		"terceira": "X..X..X.........", "caixa": "X..X..X.........", "repique": "X..X..X.........",
		"tamborim": "X..X..X.X.X.XX.X", "agogo": "G..G..A.A.A.GG.A", "chocalho": "X..X..X.........",
	},
	Final: {
		"primeira": "X...............", "segunda": "X...............", "terceira": "X...............",
		"caixa": "X...............", "repique": "X...............", "tamborim": "X...............",
		"agogo": "A...............", "chocalho": "X...............",
	},
}

// Settings is everything that defines a performance.
type Settings struct {
	BPM      float64
	Balanco  float64 // 0 is a machine, 1 is the default swing
	Players  int
	Seed     uint64
	Patterns [Alas]string
	Muted    [Alas]bool
	NoApito  bool    // leaves out the whistle that leads the calls
	X, Y     float64 // where the listener stands, in metres; see Formation
}

// Limits of the settings, shared by the command and the page.
const (
	MinBPM, MaxBPM         = 60, 170
	MinPlayers, MaxPlayers = 9, 300
	MaxBalanco             = 2
)

// Default is a full bateria at a parade tempo, heard from the front.
func Default() Settings {
	s := Settings{BPM: 138, Balanco: 1, Players: 250, Seed: 10}
	for i := range Alas {
		s.Patterns[i] = Kit[i].Pattern
	}
	s.X, s.Y = Front(s.Players)
	return s
}

// Check reports the first setting that makes no sense.
func (s *Settings) Check() error {
	if !(s.BPM >= MinBPM && s.BPM <= MaxBPM) {
		return fmt.Errorf("andamento fora de %d a %d bpm: %v", MinBPM, MaxBPM, s.BPM)
	}
	if !(s.Balanco >= 0 && s.Balanco <= MaxBalanco) {
		return fmt.Errorf("balanço fora de 0 a %d: %v", MaxBalanco, s.Balanco)
	}
	if s.Players < MinPlayers || s.Players > MaxPlayers {
		return fmt.Errorf("ritmistas fora de %d a %d: %d", MinPlayers, MaxPlayers, s.Players)
	}
	for i, p := range s.Patterns {
		if err := CheckPattern(i, p); err != nil {
			return err
		}
	}
	return nil
}

// CheckPattern reports whether p can be played on instrument k.
func CheckPattern(k int, p string) error {
	if len(p) != Steps {
		return fmt.Errorf("%s: o padrão precisa de %d casas, veio com %d", Kit[k].ID, Steps, len(p))
	}
	for i := range len(p) {
		if p[i] != '.' && Kit[k].stroke(p[i]) < 0 {
			return fmt.Errorf("%s: toque desconhecido %q na casa %d", Kit[k].ID, p[i], i+1)
		}
	}
	return nil
}

// StepTime is the length of a straight sixteenth note in seconds.
func (s *Settings) StepTime() float64 { return 60 / s.BPM / 4 }

// Event is one ala playing one stroke. At is in seconds from the start of the
// sixteen steps, and can be slightly negative.
type Event struct {
	At                       float64
	Step, Inst, Stroke, Take int
	Gain                     float64
}

// Cycle returns the events of the n-th group of sixteen steps.
func (s *Settings) Cycle(what Section, n int) []Event {
	var out []Event
	r := NewRNG(s.Seed, uint64(n), 901)
	for k := range Kit {
		pattern := breaks[what][Kit[k].ID]
		if what == Levada && k < Alas {
			pattern = s.Patterns[k]
		}
		if pattern == "" || (k < Alas && s.Muted[k]) || (k >= Alas && s.NoApito) {
			continue
		}
		for i := range Steps {
			if pattern[i] == '.' {
				continue
			}
			drift, touch := 0.0, 1.0
			if k < Alas {
				drift = 0.0015 * s.Balanco * r.Norm()
				touch += 0.05 * r.Bi()
			}
			at := (float64(i) + s.Balanco*Swing[i%4]) * s.StepTime()
			out = append(out, Event{At: at + drift, Step: i, Inst: k,
				Stroke: Kit[k].stroke(pattern[i]), Take: (n*5 + i) % Takes, Gain: touch})
		}
	}
	return out
}

// Player is one person: which ala, and where they stand in metres.
type Player struct {
	Inst int
	X, Y float64
}

// Headcount splits the players among the alas; everybody gets at least one.
func Headcount(players int) (n [Alas]int) {
	left := players
	for i := range n {
		n[i] = max(1, int(Kit[i].Share*float64(players)))
		left -= n[i]
	}
	n[3] += left // whoever is left over picks up a caixa
	if n[3] < 1 {
		n[3] = 1
	}
	return n
}

// Spacing between players, in metres.
const Spacing = 1.2

func grid(players int) (cols, rows int) {
	cols = int(math.Ceil(math.Sqrt(float64(players) * 3.2)))
	return cols, (players + cols - 1) / cols
}

// Front is the default listening point: centred, a few metres before row one.
func Front(players int) (x, y float64) {
	cols, _ := grid(players)
	return float64(cols-1) * Spacing / 2, -3.6
}

// Formation places everybody on the avenue. y = 0 is the front row. Light
// instruments go in front, the surdos hold the flanks and the back, and caixas
// and repiques fill the middle.
func Formation(players int) []Player {
	cols, _ := grid(players)
	out := make([]Player, players)
	for i := range out {
		row, col := i/cols, i%cols
		inRow := min(cols, players-row*cols)
		out[i] = Player{-1, (float64(col) + float64(cols-inRow)/2) * Spacing, float64(row) * Spacing}
	}
	n := Headcount(players)
	middle := float64(cols-1) * Spacing / 2
	take := func(inst, count int, score func(p Player) float64) {
		for ; count > 0; count-- {
			best, bestScore := -1, math.Inf(1)
			for i, p := range out {
				if p.Inst < 0 {
					if v := score(p); v < bestScore {
						best, bestScore = i, v
					}
				}
			}
			out[best].Inst = inst
		}
	}
	light := n[5] + n[6] + n[7] + n[8]
	inFront := func(p Player) float64 { // the front block is light only
		if int(p.Y/Spacing+.5)*cols+int(p.X/Spacing) < light {
			return 1000
		}
		return 0
	}
	take(0, n[0], func(p Player) float64 { return p.X + inFront(p) })
	take(1, n[1], func(p Player) float64 { return -p.X + inFront(p) })
	take(2, n[2], func(p Player) float64 { return math.Abs(p.X-middle) - 0.6*p.Y + inFront(p) })
	// The front block, cut into vertical bands from left to right.
	block := make([]int, 0, light)
	for i := range out {
		if out[i].Inst < 0 && len(block) < light {
			block = append(block, i)
		}
	}
	for i := 1; i < len(block); i++ { // insertion sort by x, stable by row
		for j := i; j > 0 && out[block[j]].X < out[block[j-1]].X; j-- {
			block[j], block[j-1] = block[j-1], block[j]
		}
	}
	at := 0
	for _, inst := range []int{6, 8, 5, 7} {
		for range n[inst] {
			out[block[at]].Inst = inst
			at++
		}
	}
	rest, every := 0, 0
	for i := range out {
		if out[i].Inst < 0 {
			rest++
		}
	}
	repiques := n[4]
	for i := range out {
		if out[i].Inst >= 0 {
			continue
		}
		if every*n[4]/rest < (every+1)*n[4]/rest && repiques > 0 {
			out[i].Inst = 4
			repiques--
		} else {
			out[i].Inst = 3
		}
		every++
	}
	return out
}

// Place is how loud and how far to one side an ala sounds to the listener.
type Place struct{ Gain, Pan float64 }

// Hear works out what reaches somebody standing at x, y. Sound pressure falls
// with distance, and powers add, so walking up to the cuícas brings out the
// cuícas. Gains are relative to the default listening point.
func Hear(players []Player, x, y float64) (out [Alas]Place) {
	fx, fy := Front(len(players))
	var power, side, base [Alas]float64
	for _, p := range players {
		const near = 1.7 // metres from drum to ear, even right beside it
		dx, dy := p.X-x, p.Y-y
		w := 1 / (dx*dx + dy*dy + near*near)
		power[p.Inst] += w
		side[p.Inst] += w * dx * math.Sqrt(w)
		dx, dy = p.X-fx, p.Y-fy
		base[p.Inst] += 1 / (dx*dx + dy*dy + near*near)
	}
	total := 0.0
	for i := range out {
		out[i] = Place{math.Min(2.6, math.Sqrt(power[i]/base[i])), 0.85 * side[i] / power[i]}
		total += out[i].Gain * out[i].Gain / Alas
	}
	// Ears adapt: most of the overall rise is taken back, the balance is not.
	for i := range out {
		out[i].Gain *= math.Pow(total, -0.35)
	}
	return out
}
