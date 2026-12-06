// Arquivo mecanismo.go contém a interface Mecanismo (o que todo mecanismo de alocação precisa oferecer),
// os tipos de falha de criação, os contadores e a base compartilhada (disco, configuração e diretório).
// As fórmulas das métricas ficam em metricas.go e em cada mecanismo.

package main

import "sort"

// Falha explica por que uma criação não aconteceu.
type Falha int

const (
	SemFalha Falha = iota
	FaltaEspaco
	FragmentacaoExterna
	NomeExistente
	TamanhoInvalido
	LimiteInode
	DiretorioCheio
	DiretorioInexistente
	CaminhoInvalido
)

func (f Falha) String() string {
	switch f {
	case FaltaEspaco:
		return "falta de espaço"
	case FragmentacaoExterna:
		return "fragmentação externa"
	case NomeExistente:
		return "nome já existe"
	case TamanhoInvalido:
		return "tamanho inválido"
	case LimiteInode:
		return "excede tamanho máximo do i-node"
	case DiretorioCheio:
		return "diretório cheio"
	case DiretorioInexistente:
		return "diretório pai não existe"
	case CaminhoInvalido:
		return "caminho inválido"
	}
	return "ok"
}

type ResCriar struct {
	Blocos []int // blocos alocados (dados e indiretos, na ordem)
	Falha  Falha
}

// Contadores acumula métricas históricas que não dá para deduzir olhando só o disco atual.
type Contadores struct {
	FalhasEspaco       int
	FalhasFragmentacao int
	FalhasLimiteInode  int
	FalhasDiretorio    int
	BlocosMovidos      int
	AcessosLeitura     int
	TotalLeiturasDisco int
}

// InfoEspalhamento resume em quantos trechos contíguos os arquivos existentes ficaram.
type InfoEspalhamento struct {
	Arquivos     int
	TotalTrechos int
	MaxTrechos   int
	Fragmentados int // arquivos com mais de 1 trecho contíguo
}

// Mecanismo é o contrato que os quatro mecanismos cumprem.
type Mecanismo interface {
	Nome() string
	Criar(nome string, tamanho int) ResCriar
	Remover(nome string) (blocos []int, ok bool)
	// Ler devolve o bloco que contém o byte e quantas leituras de disco custou.
	Ler(nome string, offset int) (bloco, leituras int, ok bool)
	Nomes() []string // arquivos existentes ordenados (usado pela carga automática)
	Tamanho(nome string) (int, bool)
	Disco() *Disco
	Contadores() *Contadores
	Config() Config

	// Métricas obrigatórias dependentes das estruturas internas do mecanismo.
	FragInterna() (totalBytes int, qtdArquivos int)
	EspacoDiscoLocalizacao() int // bytes em disco (ponteiros da encadeada ou blocos indiretos)
	MemoriaLocalizacao() int     // bytes em memória (FAT inteira ou 4*(D+3) por i-node)
	Espalhamento() InfoEspalhamento
}

// base reúne o que os quatro mecanismos têm em comum.
type base struct {
	cfg Config
	d   *Disco
	cnt Contadores
}

func novaBase(cfg Config) base {
	d := NovoDisco(cfg.Blocos, cfg.TamBloco)
	if cfg.DiretorioEmDisco() {
		// Extensão: o bloco 0 guarda o diretório (aparece como '#' no mapa).
		d.Ocupar(0, "#", false)
	}
	return base{cfg: cfg, d: d}
}

// inicioDados é o primeiro bloco que pode receber dados de arquivos.
func (b *base) inicioDados() int {
	if b.cfg.DiretorioEmDisco() {
		return 1
	}
	return 0
}

// capacidadeDiretorio é quantas entradas cabem no bloco do diretório.
func (b *base) capacidadeDiretorio() int {
	return b.cfg.TamBloco / b.cfg.TamEntrada
}

// diretorioCheio diz se não cabe mais uma entrada, dado quantos arquivos existem.
// Sem a extensão (diretorio=nao), nunca fica cheio.
func (b *base) diretorioCheio(qtdArquivos int) bool {
	return b.cfg.Diretorio == "raiz" && qtdArquivos >= b.capacidadeDiretorio()
}

func (b *base) Disco() *Disco           { return b.d }
func (b *base) Contadores() *Contadores { return &b.cnt }
func (b *base) Config() Config          { return b.cfg }

func (b *base) registrarLeitura(leituras int) {
	b.cnt.AcessosLeitura++
	b.cnt.TotalLeiturasDisco += leituras
}

// blocosPara: quantos blocos de dados um arquivo de 'tamanho' (> 0) bytes precisa
// quando o bloco guarda 'util' bytes úteis.
func blocosPara(tamanho, util int) int {
	return (tamanho + util - 1) / util
}

// contarTrechos conta em quantos trechos contíguos separados os blocos de um arquivo ficaram.
func contarTrechos(blocos []int) int {
	if len(blocos) == 0 {
		return 0
	}
	cp := make([]int, len(blocos))
	copy(cp, blocos)
	sort.Ints(cp)
	trechos := 1
	for i := 1; i < len(cp); i++ {
		if cp[i] != cp[i-1]+1 {
			trechos++
		}
	}
	return trechos
}
