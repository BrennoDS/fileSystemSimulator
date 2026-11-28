package main

import (
	"fmt"
	"math/rand"
)

// Passo é uma tentativa de criação da carga automática.
//
// Ideia-chave: TODOS os sorteios de um passo são feitos na hora de gerar a
// carga, sem olhar para o disco. Assim, a sequência é idêntica para os quatro
// mecanismos, mesmo que uma criação falhe em um e não em outro. A escolha do
// arquivo a remover usa U (um número em [0,1)) aplicado à lista ORDENADA de
// arquivos que existem naquele mecanismo.
type Passo struct {
	Nome   string
	Tam    int
	Remove bool    // remover um arquivo depois desta criação?
	U      float64 // qual arquivo remover
}

func GerarCarga(cfg Config) []Passo {
	rng := rand.New(rand.NewSource(cfg.Semente))
	faixa := cfg.TamMax - cfg.TamMin
	if faixa < 0 {
		faixa = 0
	}
	passos := make([]Passo, 0, cfg.Arquivos)
	for i := 0; i < cfg.Arquivos; i++ {
		u := rng.Float64() // sempre 4 sorteios por passo, aconteça o que acontecer
		tam := cfg.TamMin + int(u*float64(faixa))
		if cfg.Distribuicao == "pequenos" {
			// u*u concentra os valores perto de TamMin: muitos pequenos, poucos grandes.
			// TODO: vocês podem trocar por outra distribuição e justificar nos slides.
			tam = cfg.TamMin + int(u*u*float64(faixa))
		}
		passos = append(passos, Passo{
			Nome:   fmt.Sprintf("arq%04d", i),
			Tam:    tam,
			Remove: rng.Float64() < cfg.ProbRemocao,
			U:      rng.Float64(),
		})
	}
	return passos
}
