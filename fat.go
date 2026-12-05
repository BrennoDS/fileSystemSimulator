// Arquivo fat.go contém a implementação do mecanismo de alocação baseado em FAT (File Allocation Table).

package main

import "sort"

const (
	fatLivre = -2
	fatFim   = -1
)

type arqFAT struct {
	Inicio  int
	NBlocos int
	Tamanho int
}

// FAT: os ponteiros ficam numa tabela em memória (fora dos blocos simulados).
//
// Regras: o bloco tem B bytes úteis; um bloco por vez, sempre o livre de
// menor número; ler custa sempre 1 leitura (a tabela já está na memória).
type FAT struct {
	base
	tabela []int
	arqs   map[string]arqFAT
}

func NovaFAT(cfg Config) *FAT {
	tab := make([]int, cfg.Blocos)
	for i := range tab {
		tab[i] = fatLivre
	}
	return &FAT{
		base:   novaBase(cfg),
		tabela: tab,
		arqs:   map[string]arqFAT{},
	}
}

func (f *FAT) Nome() string { return "fat" }

func (f *FAT) Nomes() []string {
	nomes := make([]string, 0, len(f.arqs))
	for n := range f.arqs {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	return nomes
}

func (f *FAT) Tamanho(nome string) (int, bool) {
	a, ok := f.arqs[nome]
	return a.Tamanho, ok
}

func (f *FAT) Criar(nome string, tamanho int) ResCriar {
	if tamanho <= 0 {
		return ResCriar{Falha: TamanhoInvalido}
	}
	if _, existe := f.arqs[nome]; existe {
		return ResCriar{Falha: NomeExistente}
	}
	if f.diretorioCheio(len(f.arqs)) {
		f.cnt.FalhasDiretorio++
		return ResCriar{Falha: DiretorioCheio}
	}
	n := blocosPara(tamanho, f.cfg.TamBloco)
	if n > f.d.QtdLivres() {
		f.cnt.FalhasEspaco++
		return ResCriar{Falha: FaltaEspaco}
	}
	blocos := make([]int, 0, n)
	for i := 0; i < n; i++ {
		b := f.d.PrimeiroLivre()
		f.d.Ocupar(b, nome, false)
		blocos = append(blocos, b)
	}
	for i := 0; i < n-1; i++ {
		f.tabela[blocos[i]] = blocos[i+1]
	}
	f.tabela[blocos[n-1]] = fatFim

	f.arqs[nome] = arqFAT{Inicio: blocos[0], NBlocos: n, Tamanho: tamanho}
	return ResCriar{Blocos: blocos}
}

func (f *FAT) Remover(nome string) ([]int, bool) {
	a, ok := f.arqs[nome]
	if !ok {
		return nil, false
	}
	blocos := make([]int, 0, a.NBlocos)
	cur := a.Inicio
	for cur != fatFim && cur != fatLivre {
		prox := f.tabela[cur]
		f.tabela[cur] = fatLivre
		f.d.Liberar(cur)
		blocos = append(blocos, cur)
		cur = prox
	}
	delete(f.arqs, nome)
	return blocos, true
}

func (f *FAT) Ler(nome string, offset int) (int, int, bool) {
	a, ok := f.arqs[nome]
	if !ok || offset < 0 || offset >= a.Tamanho {
		return 0, 0, false
	}
	k := offset / f.cfg.TamBloco
	cur := a.Inicio
	for i := 0; i < k; i++ {
		cur = f.tabela[cur]
	}
	f.registrarLeitura(1)
	return cur, 1, true
}

func (f *FAT) FragInterna() (int, int) {
	total := 0
	for _, a := range f.arqs {
		total += a.NBlocos*f.cfg.TamBloco - a.Tamanho
	}
	return total, len(f.arqs)
}

func (f *FAT) EspacoDiscoLocalizacao() int { return 0 }

// MemoriaLocalizacao retorna o tamanho em bytes da tabela FAT inteira em memória.
func (f *FAT) MemoriaLocalizacao() int {
	return len(f.tabela) * f.cfg.TamPonteiro
}

func (f *FAT) Espalhamento() InfoEspalhamento {
	info := InfoEspalhamento{Arquivos: len(f.arqs)}
	for _, a := range f.arqs {
		blocos := make([]int, 0, a.NBlocos)
		for cur := a.Inicio; cur != fatFim && cur != fatLivre; cur = f.tabela[cur] {
			blocos = append(blocos, cur)
		}
		t := contarTrechos(blocos)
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
