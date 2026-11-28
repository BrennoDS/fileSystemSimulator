package main

// Falha explica por que uma criação não aconteceu.
type Falha int

const (
	SemFalha Falha = iota
	FaltaEspaco
	FragmentacaoExterna
	NomeExistente
	NaoImplementado
)

func (f Falha) String() string {
	switch f {
	case FaltaEspaco:
		return "falta de espaço"
	case FragmentacaoExterna:
		return "fragmentação externa"
	case NomeExistente:
		return "nome já existe"
	case NaoImplementado:
		return "mecanismo ainda não implementado"
	}
	return "ok"
}

type ResCriar struct {
	Blocos []int // blocos alocados (dados e indiretos, na ordem)
	Falha  Falha
}

// Contadores acumula o que não dá para calcular olhando só o disco.
type Contadores struct {
	FalhasEspaco       int
	FalhasFragmentacao int
	BlocosMovidos      int
	// TODO: o que mais vocês precisam contar?
}

// Mecanismo é o contrato que os quatro mecanismos cumprem.
type Mecanismo interface {
	Nome() string
	Criar(nome string, tamanho int) ResCriar
	Remover(nome string) (blocos []int, ok bool)
	// Ler devolve o bloco que contém o byte e quantas leituras de disco custou.
	Ler(nome string, offset int) (bloco, leituras int, ok bool)
	Nomes() []string // arquivos existentes (usado pela carga automática)
	Disco() *Disco
	Contadores() *Contadores
}

// base reúne o que os quatro mecanismos têm em comum.
// Cada mecanismo "embute" base e ganha Disco() e Contadores() de graça.
type base struct {
	cfg Config
	d   *Disco
	cnt Contadores
}

func novaBase(cfg Config) base {
	return base{cfg: cfg, d: NovoDisco(cfg.Blocos, cfg.TamBloco)}
}

func (b *base) Disco() *Disco           { return b.d }
func (b *base) Contadores() *Contadores { return &b.cnt }

// blocosPara: quantos blocos de dados um arquivo de 'tamanho' bytes precisa
// quando o bloco guarda 'util' bytes úteis.
// TODO: decidam o que fazer com arquivo de tamanho 0 (e anotem no projeto).
func blocosPara(tamanho, util int) int {
	return (tamanho + util - 1) / util
}
