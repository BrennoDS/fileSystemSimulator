// Arquivo contigua.go contém a implementação do mecanismo de alocação contígua.
package main

import "sort"

type arqContiguo struct {
	Inicio, NBlocos, Tamanho int
}

// Contigua: cada arquivo ocupa um trecho de blocos vizinhos.
type Contigua struct {
	base
	arqs map[string]arqContiguo
}

func NovaContigua(cfg Config) *Contigua {
	return &Contigua{base: novaBase(cfg), arqs: map[string]arqContiguo{}}
}

func (c *Contigua) Nome() string { return "contigua" }

func (c *Contigua) Nomes() []string {
	nomes := make([]string, 0, len(c.arqs))
	for n := range c.arqs {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	return nomes
}

func (c *Contigua) Tamanho(nome string) (int, bool) {
	a, ok := c.arqs[nome]
	return a.Tamanho, ok
}

// escolher aplica a política e devolve o início do buraco escolhido.
// Os buracos vêm em ordem de endereço; com "<" e ">" estritos, o empate
// fica com o buraco de menor endereço (regra 2 da Seção 3).
func escolher(buracos []Buraco, n int, politica string) (int, bool) {
	melhor := -1
	for i, b := range buracos {
		if b.Tam < n {
			continue
		}
		switch politica {
		case "first":
			return b.Inicio, true
		case "best":
			if melhor == -1 || b.Tam < buracos[melhor].Tam {
				melhor = i
			}
		case "worst":
			if melhor == -1 || b.Tam > buracos[melhor].Tam {
				melhor = i
			}
		}
	}
	if melhor == -1 {
		return 0, false
	}
	return buracos[melhor].Inicio, true
}

func (c *Contigua) Criar(nome string, tamanho int) ResCriar {
	if tamanho <= 0 {
		return ResCriar{Falha: TamanhoInvalido}
	}
	if _, existe := c.arqs[nome]; existe {
		return ResCriar{Falha: NomeExistente}
	}
	if c.diretorioCheio(len(c.arqs)) {
		c.cnt.FalhasDiretorio++
		return ResCriar{Falha: DiretorioCheio}
	}
	n := blocosPara(tamanho, c.cfg.TamBloco)
	ini, ok := escolher(c.d.ListaBuracos(), n, c.cfg.Politica)
	if !ok {
		if c.d.QtdLivres() < n {

			c.cnt.FalhasEspaco++

			return ResCriar{Falha: FaltaEspaco}
		}
		// Há blocos livres suficientes, mas não contíguos.
		if c.cfg.Compactacao {
			c.compactar()
			ini, ok = escolher(c.d.ListaBuracos(), n, c.cfg.Politica)
		}
		if !ok {
			c.cnt.FalhasFragmentacao++
			return ResCriar{Falha: FragmentacaoExterna}
		}
	}
	blocos := make([]int, 0, n)
	for i := ini; i < ini+n; i++ {
		c.d.Ocupar(i, nome, false)
		blocos = append(blocos, i)
	}
	c.arqs[nome] = arqContiguo{Inicio: ini, NBlocos: n, Tamanho: tamanho}
	return ResCriar{Blocos: blocos}
}

// compactar move os arquivos para o início do disco, sem buracos, mantendo a
// ordem. Cada arquivo que muda de lugar conta TODOS os seus blocos em
// c.cnt.BlocosMovidos.
func (c *Contigua) compactar() {
	type item struct {
		nome string
		arq  arqContiguo
	}
	itens := make([]item, 0, len(c.arqs))
	for nome, arq := range c.arqs {
		itens = append(itens, item{nome: nome, arq: arq})
	}
	sort.Slice(itens, func(i, j int) bool {
		return itens[i].arq.Inicio < itens[j].arq.Inicio
	})

	cursor := c.inicioDados()
	for _, it := range itens {
		if it.arq.Inicio != cursor {
			for i := it.arq.Inicio; i < it.arq.Inicio+it.arq.NBlocos; i++ {
				c.d.Liberar(i)
			}
			for i := cursor; i < cursor+it.arq.NBlocos; i++ {
				c.d.Ocupar(i, it.nome, false)
			}
			it.arq.Inicio = cursor
			c.arqs[it.nome] = it.arq
			c.cnt.BlocosMovidos += it.arq.NBlocos
		}
		cursor += it.arq.NBlocos
	}
}

func (c *Contigua) Remover(nome string) ([]int, bool) {
	a, ok := c.arqs[nome]
	if !ok {
		return nil, false
	}
	blocos := make([]int, 0, a.NBlocos)
	for i := a.Inicio; i < a.Inicio+a.NBlocos; i++ {
		c.d.Liberar(i)
		blocos = append(blocos, i)
	}
	delete(c.arqs, nome)
	return blocos, true
}

func (c *Contigua) Ler(nome string, offset int) (int, int, bool) {
	a, ok := c.arqs[nome]
	if !ok || offset < 0 || offset >= a.Tamanho {
		return 0, 0, false
	}
	bloco := a.Inicio + offset/c.cfg.TamBloco
	c.registrarLeitura(1)
	return bloco, 1, true
}

func (c *Contigua) FragInterna() (int, int) {
	total := 0
	for _, a := range c.arqs {
		total += a.NBlocos*c.cfg.TamBloco - a.Tamanho
	}
	return total, len(c.arqs)
}

func (c *Contigua) EspacoDiscoLocalizacao() int { return 0 }

func (c *Contigua) MemoriaLocalizacao() int { return 0 }

func (c *Contigua) Espalhamento() InfoEspalhamento {
	n := len(c.arqs)
	if n == 0 {
		return InfoEspalhamento{}
	}
	return InfoEspalhamento{
		Arquivos:     n,
		TotalTrechos: n,
		MaxTrechos:   1,
		Fragmentados: 0,
	}
}
