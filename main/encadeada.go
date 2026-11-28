package main

// Encadeada: cada bloco guarda o número do próximo dentro dele mesmo.
//
// Regras: cada bloco tem B - p bytes úteis; um bloco por vez, sempre o livre
// de menor número; ler o k-ésimo bloco (de 0) custa k + 1 leituras.
//
// TODO: guardar por arquivo a lista de blocos na ordem (o "próximo" de cada
// bloco é o seguinte da lista) e o tamanho em bytes.
type Encadeada struct {
	base
}

func NovaEncadeada(cfg Config) *Encadeada { return &Encadeada{base: novaBase(cfg)} }

func (e *Encadeada) Nome() string    { return "encadeada" }
func (e *Encadeada) Nomes() []string { return nil } // TODO

func (e *Encadeada) Criar(nome string, tamanho int) ResCriar {
	// TODO: util := B - p; n := blocosPara(tamanho, util); se n > livres,
	// falha SEM alocar nada (criação atômica); senão pegue n vezes o
	// PrimeiroLivre().
	return ResCriar{Falha: NaoImplementado}
}

func (e *Encadeada) Remover(nome string) ([]int, bool) { return nil, false } // TODO

func (e *Encadeada) Ler(nome string, offset int) (int, int, bool) {
	// TODO: k := offset / (B - p); bloco = lista[k]; leituras = k + 1.
	return 0, 0, false
}
