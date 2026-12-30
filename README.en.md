# Bateria nota dez

[Leia em português](README.md)

A Brazilian samba school drum section with up to 300 players, made of maths. No sound was recorded: every surdo, caixa, tamborim and cuíca is computed in Go, and the same engine plays in the browser and writes files from the terminal. ("Nota dez", a perfect ten, is what every bateria wants from the carnival judges.)

**[Play it now](https://rodriguesz9.github.io/bateria-nota-dez/)**

![The band seen from above, with the controls and the arrangement](assets/capa.png)

## What you can do

- **Walk through the band.** Drag the ear: next to the cuícas, you hear the cuícas.
- **Call a paradinha.** Everything stops, the tamborims answer, and the repique calls the band back.
- **Change the swing**, from machine-straight to very loose.
- **Write the arrangement**, nine instruments by sixteen steps. The link keeps the arrangement, the muted instruments, the tempo, the swing and the number of players, but not the ear's position or the colours.
- **Download the audio** as WAV.

## In the terminal

You need Go 1.24 or newer. There are no dependencies.

```sh
go run ./cmd/bateria -o samba.wav
go run ./cmd/bateria -ritmistas 40 -bpm 120 -balanco 0.5     # players, tempo, swing
go run ./cmd/bateria -o surdos.wav -so primeira,segunda,terceira
go run ./cmd/bateria -padrao tamborim=X.X.XX.X.X.XX.X.
go run ./cmd/bateria -lista
```

## Where the sound comes from

**Skin.** A drum does not vibrate like a string. The modes of a circular membrane follow the zeros of Bessel functions (1, 1.593, 2.136, 2.295…), and the note drops just after the stroke as the skin relaxes. Surdo, caixa, repique and tamborim start there.

**Metal, jingles and friction.** The agogô adds partials that are not exact multiples. The chocalho is noise that swells before it lands. The cuíca is not struck at all: the engine imitates a cloth that sticks and slips on a rod.

**People.** Forty snares do not sound like one loud snare. Each player has their own strength, place and delay, a few milliseconds either way, and plays one of up to seven differently tuned drums per instrument. That difference is what a crowd sounds like.

**Swing.** Studies of recorded samba report that the third and fourth sixteenths of each beat arrive early. The engine follows that shape. The exact amounts (9% and 15% of a sixteenth) are this project's choice, not a measurement.

**Place.** Each instrument gets quieter with the distance between the listener and every one of its players.

## What it is not

The arrangement is simplified so that it is clear and editable. Every samba school has its own beat, and none of them is copied here.

## Code

| Folder | Contents |
| --- | --- |
| `samba/` | the engine: synthesis, arrangement, formation, mixing |
| `cmd/bateria/` | the terminal command |
| `cmd/wasm/` | the bridge to the browser |
| `docs/` | the page, no framework |

```sh
go test ./...
./scripts/build.sh                      # rebuilds docs/bateria.wasm
python3 -m http.server -d docs 8000     # serves the page at localhost:8000
```

The tests measure real audio: the pitch of each surdo, the instant a sound starts, the interval between the agogô bells, and whether the mix distorts.

## References

- L. Naveda, F. Gouyon, C. Guedes, M. Leman. *Microtiming Patterns and Interactions with Musical Properties in Samba Music*. Journal of New Music Research 40(3), 2011. [doi:10.1080/09298215.2011.603833](https://doi.org/10.1080/09298215.2011.603833)
- [Surdo](https://en.wikipedia.org/wiki/Surdo) on Wikipedia, for the role of each surdo.

## Licence

MIT. The Sansita typeface, by Omnibus-Type, is under the [SIL Open Font License](docs/sansita-OFL.txt).
