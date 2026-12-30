# Bateria nota dez

[Read in English](README.en.md)

Uma bateria de escola de samba com até 300 ritmistas, feita de conta matemática. Nenhum som foi gravado: cada surdo, caixa, tamborim e cuíca é calculado em Go, e o mesmo motor toca no navegador e grava arquivos no terminal.

**[Tocar agora](https://rodriguesz9.github.io/bateria-nota-dez/)**

![Bateria vista de cima, com os controles e o arranjo](assets/capa.png)

## O que dá para fazer

- **Andar pela bateria.** Arraste o ouvido: perto das cuícas, você ouve as cuícas.
- **Pedir a paradinha.** Tudo para, o tamborim responde e o repique chama de volta.
- **Mudar o balanço.** Do zero, reto como uma máquina, até bem solto.
- **Montar o arranjo.** São nove instrumentos e dezesseis casas. O link guarda o arranjo, os instrumentos silenciados, o andamento, o balanço e o número de ritmistas; o lugar do ouvido e as cores ficam de fora.
- **Baixar o áudio** em WAV.

## No terminal

Precisa de Go 1.24 ou mais novo. Não há dependências.

```sh
go run ./cmd/bateria -o samba.wav
go run ./cmd/bateria -ritmistas 40 -bpm 120 -balanco 0.5
go run ./cmd/bateria -o surdos.wav -so primeira,segunda,terceira
go run ./cmd/bateria -padrao tamborim=X.X.XX.X.X.XX.X.
go run ./cmd/bateria -lista
```

## Como o som nasce

**Pele.** Um tambor não vibra como uma corda. As frequências de uma membrana circular seguem os zeros das funções de Bessel (1, 1,593, 2,136, 2,295…), e a nota cai logo depois da pancada, quando a pele relaxa. Surdo, caixa, repique e tamborim partem daí.

**Metal, platinela e atrito.** O agogô soma parciais que não são múltiplos exatos. O chocalho é ruído que cresce antes de bater. A cuíca não é batida: o motor imita o pano que gruda e solta na haste.

**Gente.** Quarenta caixas não soam como uma caixa mais alta. Cada ritmista tem força, lugar e atraso próprios, alguns milésimos de segundo para cada lado, e toca um de até sete tambores com afinações diferentes por instrumento. É essa diferença que faz o som de multidão.

**Balanço.** Estudos sobre gravações de samba apontam que a terceira e a quarta semicolcheias de cada tempo chegam adiantadas. O motor segue essa forma. Os valores exatos (9% e 15% de uma semicolcheia) são escolha deste projeto, não medição.

**Lugar.** O volume de cada instrumento cai com a distância entre o ouvinte e cada ritmista.

## O que não é

O arranjo é uma versão simplificada, feita para ser clara e editável. Cada escola tem a sua batida, e nenhuma está copiada aqui.

## Código

| Pasta | O que tem |
| --- | --- |
| `samba/` | o motor: síntese, arranjo, formação, mixagem |
| `cmd/bateria/` | o comando de terminal |
| `cmd/wasm/` | a ponte para o navegador |
| `docs/` | a página, sem framework |

```sh
go test ./...
./scripts/build.sh                      # refaz docs/bateria.wasm
python3 -m http.server -d docs 8000     # abre a página em localhost:8000
```

Os testes medem o áudio de verdade: a nota de cada surdo, o instante em que o som começa, o intervalo do agogô e se a mixagem distorce.

## Referências

- L. Naveda, F. Gouyon, C. Guedes, M. Leman. *Microtiming Patterns and Interactions with Musical Properties in Samba Music*. Journal of New Music Research 40(3), 2011. [doi:10.1080/09298215.2011.603833](https://doi.org/10.1080/09298215.2011.603833)
- [Surdo](https://en.wikipedia.org/wiki/Surdo), na Wikipédia em inglês, para o papel de cada surdo.

## Licença

MIT. A fonte Sansita, da Omnibus-Type, usa a [SIL Open Font License](docs/sansita-OFL.txt).
