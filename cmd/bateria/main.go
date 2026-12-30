// Command bateria writes a samba percussion section to a WAV file.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/rodriguesz9/bateria-nota-dez/samba"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		if err != flag.ErrHelp {
			fmt.Fprintln(os.Stderr, "bateria:", err)
			os.Exit(1)
		}
	}
}

func run(args []string) error {
	s := samba.Default()
	f := flag.NewFlagSet("bateria", flag.ContinueOnError)
	out := f.String("o", "bateria.wav", "arquivo WAV de saída")
	f.Float64Var(&s.BPM, "bpm", s.BPM, "andamento, de 60 a 170")
	f.Float64Var(&s.Balanco, "balanco", s.Balanco, "suingue: 0 é reto, 1 é o normal, até 2")
	f.IntVar(&s.Players, "ritmistas", s.Players, "tamanho da bateria, de 9 a 300")
	f.Uint64Var(&s.Seed, "semente", s.Seed, "outra semente, outros ritmistas")
	cycles := f.Int("ciclos", 8, "ciclos de levada, de 1 a 64 (cada um tem 2 compassos)")
	only := f.String("so", "", "só estes instrumentos, separados por vírgula")
	loop := f.Bool("so-levada", false, "sem chamada, paradinha nem final")
	list := f.Bool("lista", false, "mostra instrumentos, toques e padrões")
	f.Func("padrao", "troca um padrão: tamborim=X.X.XX.X.X.XX.X. (pode repetir)", func(v string) error {
		id, p, _ := strings.Cut(v, "=")
		k, err := find(id)
		if err != nil {
			return err
		}
		s.Patterns[k] = p
		return samba.CheckPattern(k, p)
	})
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() > 0 {
		return fmt.Errorf("argumento sobrando: %q", f.Arg(0))
	}
	if *list {
		for _, in := range samba.Kit[:samba.Alas] {
			fmt.Printf("%-9s %s ", in.ID, in.Pattern)
			for _, st := range in.Strokes {
				fmt.Printf("  %c %s", st.Symbol, st.Name)
			}
			fmt.Println()
		}
		return nil
	}
	if *cycles < 1 || *cycles > 64 {
		return fmt.Errorf("ciclos fora de 1 a 64: %d", *cycles)
	}
	if err := s.Check(); err != nil {
		return err
	}
	s.X, s.Y = samba.Front(s.Players)
	if *only != "" {
		s.NoApito = true
		for i := range s.Muted {
			s.Muted[i] = true
		}
		for _, id := range strings.Split(*only, ",") {
			k, err := find(strings.TrimSpace(id))
			if err != nil {
				return err
			}
			s.Muted[k] = false
		}
	}
	song := samba.Song(*cycles)
	if *loop {
		song = make([]samba.Section, *cycles)
	}
	l, r := samba.Render(s, song, false)
	var b bytes.Buffer
	if err := samba.WAV(&b, l, r); err != nil {
		return err
	}
	if err := os.WriteFile(*out, b.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %.1f s, %d ritmistas, %g bpm\n", *out, float64(len(l))/samba.SampleRate, s.Players, s.BPM)
	return nil
}

func find(id string) (int, error) {
	var ids []string
	for i, in := range samba.Kit[:samba.Alas] {
		if in.ID == id {
			return i, nil
		}
		ids = append(ids, in.ID)
	}
	return 0, fmt.Errorf("instrumento desconhecido %q; existem: %s", id, strings.Join(ids, ", "))
}
