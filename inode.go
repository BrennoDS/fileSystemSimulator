// Arquivo inode.go contém a implementação do mecanismo de alocação baseado em i-nodes.

package main

import "sort"

type arqInode struct {
	Tamanho      int
	NBlocosDados int
	Diretos      []int   // até D blocos de dados
	IndSimples   int     // bloco indireto simples (-1 se não utilizado)
	DadosSimples []int   // até B/p blocos de dados apontados por IndSimples
	IndDuplo     int     // bloco indireto duplo (-1 se não utilizado)
	IndDuploSub  []int   // blocos indiretos simples apontados por IndDuplo
	DadosDuplo   [][]int // dados apontados por cada bloco em IndDuploSub
}

// Inode: D endereços diretos + 1 indireto simples + 1 indireto duplo.
//
// Regras (Seção 3, itens 5 e 7): um bloco indireto guarda B/p endereços; o
// indireto é alocado IMEDIATAMENTE ANTES do primeiro bloco de dados que
// precisa dele; no duplo, aloca-se o duplo, depois o simples, depois o dado.
// Ler custa 1, 2 ou 3 leituras (direto, indireto simples, indireto duplo).
// Os blocos indiretos aparecem em minúscula no mapa (Disco.Ocupar(i, nome, true)).
type Inode struct {
	base
	arqs map[string]arqInode
}

func NovoInode(cfg Config) *Inode {
	return &Inode{base: novaBase(cfg), arqs: map[string]arqInode{}}
}

func (n *Inode) Nome() string { return "inode" }

func (n *Inode) Nomes() []string {
	nomes := make([]string, 0, len(n.arqs))
	for nome := range n.arqs {
		nomes = append(nomes, nome)
	}
	sort.Strings(nomes)
	return nomes
}

func (n *Inode) Tamanho(nome string) (int, bool) {
	a, ok := n.arqs[nome]
	return a.Tamanho, ok
}

func (n *Inode) ptrPorBloco() int {
	return n.cfg.TamBloco / n.cfg.TamPonteiro
}

// maxBlocosDados calcula a capacidade máxima de blocos de dados de um i-node.
func (n *Inode) maxBlocosDados() int {
	p := n.ptrPorBloco()
	return n.cfg.Diretos + p + p*p
}

// contarIndiretos devolve quantos blocos indiretos são necessários para nDados blocos.
func contarIndiretos(nDados, diretos, ptrPorBloco int) int {
	if nDados <= diretos {
		return 0
	}
	resto := nDados - diretos
	indiretos := 1 // bloco indireto simples
	if resto > ptrPorBloco {
		restoDuplo := resto - ptrPorBloco
		indiretos++ // bloco indireto duplo
		indiretos += (restoDuplo + ptrPorBloco - 1) / ptrPorBloco
	}
	return indiretos
}

func (n *Inode) Criar(nome string, tamanho int) ResCriar {
	if tamanho <= 0 {
		return ResCriar{Falha: TamanhoInvalido}
	}
	if _, existe := n.arqs[nome]; existe {
		return ResCriar{Falha: NomeExistente}
	}
	if n.diretorioCheio(len(n.arqs)) {
		n.cnt.FalhasDiretorio++
		return ResCriar{Falha: DiretorioCheio}
	}

	nDados := blocosPara(tamanho, n.cfg.TamBloco)
	if nDados > n.maxBlocosDados() {
		n.cnt.FalhasLimiteInode++
		return ResCriar{Falha: LimiteInode}
	}

	p := n.ptrPorBloco()
	nInd := contarIndiretos(nDados, n.cfg.Diretos, p)
	totalNecessario := nDados + nInd
	if totalNecessario > n.d.QtdLivres() {
		n.cnt.FalhasEspaco++
		return ResCriar{Falha: FaltaEspaco}
	}

	arq := arqInode{
		Tamanho:      tamanho,
		NBlocosDados: nDados,
		IndSimples:   -1,
		IndDuplo:     -1,
	}
	alocados := make([]int, 0, totalNecessario)
	alocar := func(indireto bool) int {
		b := n.d.PrimeiroLivre()
		n.d.Ocupar(b, nome, indireto)
		alocados = append(alocados, b)
		return b
	}

	D := n.cfg.Diretos
	for k := 0; k < nDados; k++ {
		switch {
		case k < D:
			arq.Diretos = append(arq.Diretos, alocar(false))
		case k < D+p:
			if k == D {
				arq.IndSimples = alocar(true)
			}
			arq.DadosSimples = append(arq.DadosSimples, alocar(false))
		default:
			idxDuplo := k - D - p
			subIdx := idxDuplo / p
			posSub := idxDuplo % p
			if idxDuplo == 0 {
				arq.IndDuplo = alocar(true)
			}
			if posSub == 0 {
				arq.IndDuploSub = append(arq.IndDuploSub, alocar(true))
				arq.DadosDuplo = append(arq.DadosDuplo, nil)
			}
			arq.DadosDuplo[subIdx] = append(arq.DadosDuplo[subIdx], alocar(false))
		}
	}

	n.arqs[nome] = arq
	return ResCriar{Blocos: alocados}
}

func (n *Inode) Remover(nome string) ([]int, bool) {
	a, ok := n.arqs[nome]
	if !ok {
		return nil, false
	}
	var liberados []int
	liberar := func(b int) {
		n.d.Liberar(b)
		liberados = append(liberados, b)
	}

	for _, b := range a.Diretos {
		liberar(b)
	}
	if a.IndSimples != -1 {
		liberar(a.IndSimples)
		for _, b := range a.DadosSimples {
			liberar(b)
		}
	}
	if a.IndDuplo != -1 {
		liberar(a.IndDuplo)
		for i, sub := range a.IndDuploSub {
			liberar(sub)
			for _, b := range a.DadosDuplo[i] {
				liberar(b)
			}
		}
	}
	delete(n.arqs, nome)
	return liberados, true
}

func (n *Inode) Ler(nome string, offset int) (int, int, bool) {
	a, ok := n.arqs[nome]
	if !ok || offset < 0 || offset >= a.Tamanho {
		return 0, 0, false
	}
	k := offset / n.cfg.TamBloco
	D := n.cfg.Diretos
	p := n.ptrPorBloco()

	var bloco, leituras int
	switch {
	case k < D:
		bloco = a.Diretos[k]
		leituras = 1
	case k < D+p:
		bloco = a.DadosSimples[k-D]
		leituras = 2
	default:
		idxDuplo := k - D - p
		bloco = a.DadosDuplo[idxDuplo/p][idxDuplo%p]
		leituras = 3
	}
	n.registrarLeitura(leituras)
	return bloco, leituras, true
}

func (n *Inode) FragInterna() (int, int) {
	total := 0
	for _, a := range n.arqs {
		total += a.NBlocosDados*n.cfg.TamBloco - a.Tamanho
	}
	return total, len(n.arqs)
}

func (n *Inode) EspacoDiscoLocalizacao() int {
	blocosInd := 0
	for _, a := range n.arqs {
		if a.IndSimples != -1 {
			blocosInd++
		}
		if a.IndDuplo != -1 {
			blocosInd++
		}
		blocosInd += len(a.IndDuploSub)
	}
	return blocosInd * n.cfg.TamBloco
}

// MemoriaLocalizacao considera um i-node de 4*(D+3) bytes por arquivo e,
// quando há diretório em disco, também pelo diretório raiz.
func (n *Inode) MemoriaLocalizacao() int {
	qtd := len(n.arqs)
	if n.cfg.DiretorioEmDisco() {
		qtd++ // i-node do diretório raiz
	}
	return qtd * 4 * (n.cfg.Diretos + 3)
}

func (n *Inode) Espalhamento() InfoEspalhamento {
	info := InfoEspalhamento{Arquivos: len(n.arqs)}
	for _, a := range n.arqs {
		dados := make([]int, 0, a.NBlocosDados)
		dados = append(dados, a.Diretos...)
		dados = append(dados, a.DadosSimples...)
		for _, sub := range a.DadosDuplo {
			dados = append(dados, sub...)
		}
		t := contarTrechos(dados)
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
