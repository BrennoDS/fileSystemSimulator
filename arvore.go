// Arquivo arvore.go contém a camada de diretórios em árvore (mkdir), que acrescenta diretórios por cima de qualquer mecanismo de alocação.

package main

import "strings"

// Arvore acrescenta diretórios em árvore (comando mkdir) por cima de qualquer
// mecanismo de alocação. Decisões de projeto:
//
//   - A raiz é o bloco 0 (reservado em novaBase) e fica em memória: ler um arquivo
//     da raiz não custa leitura extra de diretório.
//   - Cada subdiretório é um "arquivo especial" de 1 bloco, alocado pelo próprio
//     mecanismo (nome terminado em "/"), e aparece como '#' no mapa.
//   - Cada diretório comporta TamBloco / TamEntrada entradas (arquivos e
//     subdiretórios); passou disso, a criação falha com DiretorioCheio.
//   - Ler um caminho com k diretórios custa k leituras extras de bloco de diretório.
type Arvore struct {
	inner    Mecanismo
	dirs     map[string]bool // subdiretórios existentes (caminho sem "/" final)
	entradas map[string]int  // entradas de cada diretório; a raiz é ""
}

// NovaArvore cria a camada de diretórios em árvore por cima de um mecanismo de alocação (inner),
// que continua sendo o responsável por alocar os blocos.
func NovaArvore(inner Mecanismo) *Arvore {
	return &Arvore{inner: inner, dirs: map[string]bool{}, entradas: map[string]int{"": 0}}
}

// paiDe devolve o diretório que contém o caminho ("" = raiz) e se o caminho é válido.
func paiDe(caminho string) (string, bool) {
	if caminho == "" || strings.HasPrefix(caminho, "/") || strings.HasSuffix(caminho, "/") || strings.Contains(caminho, "//") {
		return "", false
	}
	for _, parte := range strings.Split(caminho, "/") {
		if parte == "." || parte == ".." {
			return "", false
		}
	}
	i := strings.LastIndex(caminho, "/")
	if i < 0 {
		return "", true
	}
	return caminho[:i], true
}

func (a *Arvore) capacidade() int {
	cfg := a.inner.Config()
	return cfg.TamBloco / cfg.TamEntrada
}

func (a *Arvore) existeNome(caminho string) bool {
	if a.dirs[caminho] {
		return true
	}
	_, ok := a.inner.Tamanho(caminho)
	return ok
}

// validarEntrada confere caminho, nome repetido, diretório pai e espaço no pai.
// Só altera o contador de falhas quando a falha é de diretório cheio.
func (a *Arvore) validarEntrada(caminho string) (string, Falha) {
	pai, ok := paiDe(caminho)
	if !ok {
		return "", CaminhoInvalido
	}
	if a.existeNome(caminho) {
		return pai, NomeExistente
	}
	if pai != "" && !a.dirs[pai] {
		return pai, DiretorioInexistente
	}
	if a.entradas[pai] >= a.capacidade() {
		a.inner.Contadores().FalhasDiretorio++
		return pai, DiretorioCheio
	}
	return pai, SemFalha
}

func (a *Arvore) Nome() string { return a.inner.Nome() }

func (a *Arvore) Mkdir(caminho string) ResCriar {
	pai, f := a.validarEntrada(caminho)
	if f != SemFalha {
		return ResCriar{Falha: f}
	}
	r := a.inner.Criar(caminho+"/", 1) // 1 byte: ocupa exatamente 1 bloco
	if r.Falha == SemFalha {
		a.dirs[caminho] = true
		a.entradas[caminho] = 0
		a.entradas[pai]++
	}
	return r
}

func (a *Arvore) Criar(nome string, tamanho int) ResCriar {
	if tamanho <= 0 {
		return ResCriar{Falha: TamanhoInvalido}
	}
	pai, f := a.validarEntrada(nome)
	if f != SemFalha {
		return ResCriar{Falha: f}
	}
	r := a.inner.Criar(nome, tamanho)
	if r.Falha == SemFalha {
		a.entradas[pai]++
	}
	return r
}

func (a *Arvore) Remover(nome string) ([]int, bool) {
	if strings.HasSuffix(nome, "/") {
		return nil, false
	}
	blocos, ok := a.inner.Remover(nome)
	if ok {
		pai, _ := paiDe(nome)
		a.entradas[pai]--
	}
	return blocos, ok
}

func (a *Arvore) Ler(nome string, offset int) (int, int, bool) {
	if strings.HasSuffix(nome, "/") {
		return 0, 0, false
	}
	bloco, leituras, ok := a.inner.Ler(nome, offset)
	if !ok {
		return 0, 0, false
	}
	extra := strings.Count(nome, "/") // um bloco de diretório por nível do caminho
	a.inner.Contadores().TotalLeiturasDisco += extra
	return bloco, leituras + extra, true
}

// Nomes devolve só os arquivos (os diretórios têm nome terminado em "/").
func (a *Arvore) Nomes() []string {
	var nomes []string
	for _, n := range a.inner.Nomes() {
		if !strings.HasSuffix(n, "/") {
			nomes = append(nomes, n)
		}
	}
	return nomes
}

func (a *Arvore) Tamanho(nome string) (int, bool) {
	if strings.HasSuffix(nome, "/") {
		return 0, false
	}
	return a.inner.Tamanho(nome)
}

func (a *Arvore) Disco() *Disco           { return a.inner.Disco() }
func (a *Arvore) Contadores() *Contadores { return a.inner.Contadores() }
func (a *Arvore) Config() Config          { return a.inner.Config() }

// Métricas: os diretórios são arquivos de 1 bloco dentro do mecanismo; aqui eles
// saem das contas de arquivos e passam a contar como espaço de localização.

func (a *Arvore) utilBloco() int {
	cfg := a.inner.Config()
	if a.inner.Nome() == "encadeada" {
		return cfg.TamBloco - cfg.TamPonteiro
	}
	return cfg.TamBloco
}

func (a *Arvore) FragInterna() (int, int) {
	total, qtd := a.inner.FragInterna()
	nd := len(a.dirs)
	return total - nd*(a.utilBloco()-1), qtd - nd
}

func (a *Arvore) EspacoDiscoLocalizacao() int {
	cfg := a.inner.Config()
	nd := len(a.dirs)
	extra := nd * cfg.TamBloco
	if a.inner.Nome() == "encadeada" {
		extra -= nd * cfg.TamPonteiro // o ponteiro do bloco já está na conta da encadeada
	}
	return a.inner.EspacoDiscoLocalizacao() + extra
}

// MemoriaLocalizacao delega ao mecanismo, que contabiliza seus metadados.
func (a *Arvore) MemoriaLocalizacao() int { return a.inner.MemoriaLocalizacao() }

func (a *Arvore) Espalhamento() InfoEspalhamento {
	e := a.inner.Espalhamento()
	nd := len(a.dirs)
	e.Arquivos -= nd
	e.TotalTrechos -= nd
	if e.Arquivos <= 0 {
		return InfoEspalhamento{}
	}
	return e
}
