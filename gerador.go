// Arquivo gerador.go contém a função GerarCarga, que cria uma sequência de passos para simular operações de criação, leitura e remoção de arquivos em um sistema de arquivos.

package main

import (
	"fmt"
	"math/rand"
)

// Passo é uma iteração da carga automática (criação + leitura aleatória + possível remoção).
//
// Ideia-chave: TODOS os sorteios de um passo (sempre 5 sorteios fixos) são feitos
// na hora de gerar a carga, sem olhar para o disco. Assim, a sequência é idêntica
// para os quatro mecanismos, mesmo que uma criação falhe em um e não em outro.
type Passo struct {
	Nome   string
	Tam    int
	UArq   float64 // escolhe qual arquivo existente ler
	UOff   float64 // escolhe o offset relativo [0,1) dentro do arquivo lido
	Remove bool    // remover um arquivo depois desta iteração?
	U      float64 // escolhe qual arquivo existente remover
}

func GerarCarga(cfg Config) []Passo {
	rng := rand.New(rand.NewSource(cfg.Semente))
	// Intervalo inclusivo [TamMin, TamMax].
	faixa := cfg.TamMax - cfg.TamMin + 1
	if faixa <= 0 {
		faixa = 1
	}
	passos := make([]Passo, 0, cfg.Arquivos)
	for i := 0; i < cfg.Arquivos; i++ {
		// Sempre 5 sorteios por passo, aconteça o que acontecer no disco.
		u := rng.Float64()
		uArq := rng.Float64()
		uOff := rng.Float64()
		remove := rng.Float64() < cfg.ProbRemocao
		uRem := rng.Float64()

		tam := cfg.TamMin + int(u*float64(faixa))
		if cfg.Distribuicao == "pequenos" {
			// u*u concentra os tamanhos perto de TamMin: muitos pequenos, poucos grandes.
			tam = cfg.TamMin + int(u*u*float64(faixa))
		}
		passos = append(passos, Passo{
			Nome:   fmt.Sprintf("arq%04d", i),
			Tam:    tam,
			UArq:   uArq,
			UOff:   uOff,
			Remove: remove,
			U:      uRem,
		})
	}
	return passos
}
