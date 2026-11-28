package main

// FAT: os ponteiros ficam numa tabela em memória (fora dos blocos simulados).
//
// Regras: o bloco tem B bytes úteis; um bloco por vez, sempre o livre de
// menor número; ler custa sempre 1 leitura (a tabela já está na memória).
//
// TODO: tabela []int com "próximo bloco" (-1 = fim; -2 = livre, por exemplo)
// e, por arquivo, o primeiro bloco e o tamanho. Memória da FAT = entradas * p.
type FAT struct {
	base
}

func NovaFAT(cfg Config) *FAT { return &FAT{base: novaBase(cfg)} }

func (f *FAT) Nome() string    { return "fat" }
func (f *FAT) Nomes() []string { return nil } // TODO

func (f *FAT) Criar(nome string, tamanho int) ResCriar {
	// TODO: igual à encadeada, mas com B bytes úteis por bloco.
	return ResCriar{Falha: NaoImplementado}
}

func (f *FAT) Remover(nome string) ([]int, bool) { return nil, false } // TODO

func (f *FAT) Ler(nome string, offset int) (int, int, bool) {
	// TODO: percorra a tabela na memória até o k-ésimo bloco; custo = 1.
	return 0, 0, false
}
