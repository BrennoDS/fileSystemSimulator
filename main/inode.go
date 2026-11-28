package main

// Inode: D endereços diretos + 1 indireto simples + 1 indireto duplo.
//
// Regras (Seção 3, itens 5 e 7): um bloco indireto guarda B/p endereços; o
// indireto é alocado IMEDIATAMENTE ANTES do primeiro bloco de dados que
// precisa dele; no duplo, aloca-se o duplo, depois o simples, depois o dado.
// Ler custa 1, 2 ou 3 leituras (direto, indireto simples, indireto duplo).
// Os blocos indiretos aparecem em minúscula no mapa (Disco.Ocupar(i, nome, true)).
//
// TODO: ao criar, calcule PRIMEIRO quantos blocos no total (dados + indiretos)
// o arquivo exige; só então confira se cabe (criação atômica).
type Inode struct {
	base
}

func NovoInode(cfg Config) *Inode { return &Inode{base: novaBase(cfg)} }

func (n *Inode) Nome() string    { return "inode" }
func (n *Inode) Nomes() []string { return nil } // TODO

func (n *Inode) Criar(nome string, tamanho int) ResCriar {
	return ResCriar{Falha: NaoImplementado}
}

func (n *Inode) Remover(nome string) ([]int, bool) { return nil, false } // TODO

func (n *Inode) Ler(nome string, offset int) (int, int, bool) {
	return 0, 0, false
}
