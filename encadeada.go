// Arquivo encadeada.go contém a implementação do mecanismo de alocação encadeada.
package main

import "sort"

type arqEncadeado struct {
	Blocos  []int
	Tamanho int
}

// Encadeada: cada bloco guarda o número do próximo dentro dele mesmo.
//
// Regras: cada bloco tem B - p bytes úteis; um bloco por vez, sempre o livre
// de menor número; ler o k-ésimo bloco (de 0) custa k + 1 leituras.
type Encadeada struct {
	base
	arqs map[string]arqEncadeado
}

func NovaEncadeada(cfg Config) *Encadeada {
	return &Encadeada{base: novaBase(cfg), arqs: map[string]arqEncadeado{}}
}

func (e *Encadeada) Nome() string { return "encadeada" }

func (e *Encadeada) Nomes() []string {
	nomes := make([]string, 0, len(e.arqs))
	for n := range e.arqs {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	return nomes
}

func (e *Encadeada) Tamanho(nome string) (int, bool) {
	a, ok := e.arqs[nome]
	return a.Tamanho, ok
}

func (e *Encadeada) util() int {
	return e.cfg.TamBloco - e.cfg.TamPonteiro
}

func (e *Encadeada) Criar(nome string, tamanho int) ResCriar {
	if tamanho <= 0 {
		return ResCriar{Falha: TamanhoInvalido}
	}
	if _, existe := e.arqs[nome]; existe {
		return ResCriar{Falha: NomeExistente}
	}
	if e.diretorioCheio(len(e.arqs)) {
		e.cnt.FalhasDiretorio++
		return ResCriar{Falha: DiretorioCheio}
	}
	n := blocosPara(tamanho, e.util())
	if n > e.d.QtdLivres() {
		e.cnt.FalhasEspaco++
		return ResCriar{Falha: FaltaEspaco}
	}
	blocos := make([]int, 0, n)
	for i := 0; i < n; i++ {
		b := e.d.PrimeiroLivre()
		e.d.Ocupar(b, nome, false)
		blocos = append(blocos, b)
	}
	e.arqs[nome] = arqEncadeado{Blocos: blocos, Tamanho: tamanho}
	out := make([]int, len(blocos))
	copy(out, blocos)
	return ResCriar{Blocos: out}
}

func (e *Encadeada) Remover(nome string) ([]int, bool) {
	a, ok := e.arqs[nome]
	if !ok {
		return nil, false
	}
	for _, b := range a.Blocos {
		e.d.Liberar(b)
	}
	delete(e.arqs, nome)
	return a.Blocos, true
}

func (e *Encadeada) Ler(nome string, offset int) (int, int, bool) {
	a, ok := e.arqs[nome]
	if !ok || offset < 0 || offset >= a.Tamanho {
		return 0, 0, false
	}
	k := offset / e.util()
	leituras := k + 1
	e.registrarLeitura(leituras)
	return a.Blocos[k], leituras, true
}

func (e *Encadeada) FragInterna() (int, int) {
	total := 0
	u := e.util()
	for _, a := range e.arqs {
		total += len(a.Blocos)*u - a.Tamanho
	}
	return total, len(e.arqs)
}

func (e *Encadeada) EspacoDiscoLocalizacao() int {
	total := 0
	for _, a := range e.arqs {
		total += len(a.Blocos) * e.cfg.TamPonteiro
	}
	return total
}

func (e *Encadeada) MemoriaLocalizacao() int { return 0 }

func (e *Encadeada) Espalhamento() InfoEspalhamento {
	info := InfoEspalhamento{Arquivos: len(e.arqs)}
	for _, a := range e.arqs {
		t := contarTrechos(a.Blocos)
		info.TotalTrechos += t
		if t > info.MaxTrechos {
			info.MaxTrechos = t
		}
		if t > 1 {
			info.Fragmentados++
		}
	}
	return info
}
