// Arquivo arvore_test.go contém testes da camada de diretórios em árvore (mkdir), que fica por cima de qualquer mecanismo de alocação.
package main

import (
	"reflect"
	"testing"
)

// Extensão da equipe: diretorio=arvore (mkdir, caminhos como docs/a.txt).

// arvCfg devolve uma configuração com diretório em árvore.
func arvCfg(blocos, tamEntrada int) Config {
	cfg := ConfigPadrao()
	cfg.Blocos, cfg.TamBloco, cfg.TamEntrada = blocos, 512, tamEntrada
	cfg.Diretorio = "arvore"
	return cfg
}

// mecanismos lista os quatro mecanismos testados (a função novo, que os cria, está no main.go).
var mecanismos = []string{"contigua", "encadeada", "fat", "inode"}

// TestArvoreMkdirEMapa testa mkdir, criação de arquivos e o mapa do disco.
func TestArvoreMkdirEMapa(t *testing.T) {
	for _, metodo := range mecanismos {
		t.Run(metodo, func(t *testing.T) {
			m := novo(arvCfg(16, 128), metodo).(*Arvore)
			if r := m.Mkdir("docs"); r.Falha != SemFalha || !reflect.DeepEqual(r.Blocos, []int{1}) {
				t.Fatalf("mkdir docs: %+v", r)
			}
			if r := m.Mkdir("docs/img"); r.Falha != SemFalha {
				t.Fatalf("mkdir docs/img: %v", r.Falha)
			}
			m.Criar("docs/a.txt", 600)
			m.Criar("leia.txt", 300)
			// '#' raiz, '#' docs, '#' img; a letra do arquivo vem do nome, não do caminho.
			if got := m.Disco().Mapa(); got[:6] != "###AAL" && metodo != "inode" {
				t.Errorf("mapa = %q", got)
			}
			if got := m.Nomes(); !reflect.DeepEqual(got, []string{"docs/a.txt", "leia.txt"}) {
				t.Errorf("Nomes = %v (diretórios não devem aparecer)", got)
			}
		})
	}
}

// TestArvoreErros testa erros de diretório e validação de caminhos.
func TestArvoreErros(t *testing.T) {
	m := novo(arvCfg(16, 128), "contigua").(*Arvore)
	m.Mkdir("docs")
	casos := []struct {
		nome string
		f    func() Falha
		quer Falha
	}{
		{"pai inexistente (mkdir)", func() Falha { return m.Mkdir("x/y").Falha }, DiretorioInexistente},
		{"pai inexistente (criar)", func() Falha { return m.Criar("x/y", 100).Falha }, DiretorioInexistente},
		{"nome já é diretório", func() Falha { return m.Criar("docs", 100).Falha }, NomeExistente},
		{"mkdir repetido", func() Falha { return m.Mkdir("docs").Falha }, NomeExistente},
		{"caminho com //", func() Falha { return m.Mkdir("a//b").Falha }, CaminhoInvalido},
		{"componente .", func() Falha { return m.Mkdir("./x").Falha }, CaminhoInvalido},
		{"componente ..", func() Falha { return m.Criar("../x", 100).Falha }, CaminhoInvalido},
		{"caminho terminado em /", func() Falha { return m.Criar("docs/", 100).Falha }, CaminhoInvalido},
	}
	for _, c := range casos {
		if got := c.f(); got != c.quer {
			t.Errorf("%s: falha = %v, esperado %v", c.nome, got, c.quer)
		}
	}
	if _, ok := m.Remover("docs/"); ok {
		t.Error("remover não deve apagar diretório")
	}
}

// TestArvoreCadaDiretorioTemSuaCapacidade testa que cada diretório tem sua própria capacidade de entradas.
func TestArvoreCadaDiretorioTemSuaCapacidade(t *testing.T) {
	// 512 / 256 = 2 entradas por diretório.
	m := novo(arvCfg(32, 256), "fat").(*Arvore)
	m.Mkdir("d1")      // raiz: 1 entrada
	m.Criar("f1", 100) // raiz: 2 entradas (cheia)
	if r := m.Criar("f2", 100); r.Falha != DiretorioCheio {
		t.Fatalf("raiz deveria estar cheia: %v", r.Falha)
	}
	if r := m.Criar("d1/x", 100); r.Falha != SemFalha {
		t.Fatalf("d1 tem espaço próprio: %v", r.Falha)
	}
	m.Remover("f1")
	if r := m.Criar("f2", 100); r.Falha != SemFalha {
		t.Errorf("depois de remover f1, f2 deveria caber: %v", r.Falha)
	}
	if m.Contadores().FalhasDiretorio != 1 {
		t.Errorf("FalhasDiretorio = %d, esperado 1", m.Contadores().FalhasDiretorio)
	}
}

// TestArvoreLerCustaUmaLeituraPorNivel testa que ler um arquivo custa uma leitura por nível de diretório.
func TestArvoreLerCustaUmaLeituraPorNivel(t *testing.T) {
	m := novo(arvCfg(32, 64), "contigua").(*Arvore)
	m.Mkdir("a")
	m.Mkdir("a/b")
	m.Criar("raiz.txt", 100)
	m.Criar("a/b/f", 100)
	if _, l, _ := m.Ler("raiz.txt", 0); l != 1 {
		t.Errorf("arquivo na raiz: %d leituras, esperado 1", l)
	}
	if _, l, _ := m.Ler("a/b/f", 0); l != 3 {
		t.Errorf("a/b/f: %d leituras, esperado 1 + 2 diretórios = 3", l)
	}
	c := m.Contadores()
	if c.AcessosLeitura != 2 || c.TotalLeiturasDisco != 4 {
		t.Errorf("contadores: %d acessos, %d leituras (esperado 2 e 4)", c.AcessosLeitura, c.TotalLeiturasDisco)
	}
}

// TestArvoreMetricasNaoContamDiretoriosComoArquivos testa que métricas de arquivos não contam diretórios.
func TestArvoreMetricasNaoContamDiretoriosComoArquivos(t *testing.T) {
	for _, metodo := range mecanismos {
		t.Run(metodo, func(t *testing.T) {
			m := novo(arvCfg(32, 64), metodo).(*Arvore)
			m.Mkdir("d")
			m.Criar("d/f", 100) // 1 arquivo + 1 diretório
			r := ColetarMetricas(m)
			if r.ArquivosExistentes != 1 {
				t.Errorf("ArquivosExistentes = %d, esperado 1", r.ArquivosExistentes)
			}
			if metodo == "inode" {
				want := 3 * 4 * (m.Config().Diretos + 3) // arquivo, subdiretório e raiz
				if r.MemoriaLocalizacao != want {
					t.Errorf("MemoriaLocalizacao = %d, esperado %d", r.MemoriaLocalizacao, want)
				}
			}
			util := 512
			if metodo == "encadeada" {
				util = 508
			}
			if want := util - 100; r.FragInternaTotal != want {
				t.Errorf("FragInternaTotal = %d, esperado %d (só o arquivo)", r.FragInternaTotal, want)
			}
			// raiz (512) + 1 subdiretório (512) + custo próprio do mecanismo.
			if r.DiscoLocalizacao < 1024 {
				t.Errorf("DiscoLocalizacao = %d, deveria incluir raiz e subdiretório", r.DiscoLocalizacao)
			}
		})
	}
}

// TestArvoreCompactacaoPreservaRaiz testa que a compactação não move o bloco da raiz.
func TestArvoreCompactacaoPreservaRaiz(t *testing.T) {
	cfg := arvCfg(8, 32)
	cfg.Compactacao = true
	m := novo(cfg, "contigua").(*Arvore)
	m.Mkdir("d")
	m.Criar("d/a", 512)
	m.Criar("d/b", 512)
	m.Criar("d/c", 512)
	m.Remover("d/a")
	if r := m.Criar("d/e", 1024); r.Falha != SemFalha && r.Falha != FragmentacaoExterna {
		t.Fatalf("falha inesperada: %v", r.Falha)
	}
	if got := m.Disco().Mapa(); got[0] != '#' {
		t.Errorf("mapa = %q: o bloco 0 deve continuar sendo a raiz", got)
	}
}

// TestMkdirSemArvoreNaoExiste testa que diretório=raiz não cria a camada de árvore.
func TestMkdirSemArvoreNaoExiste(t *testing.T) {
	m := novo(dirCfg(16, 512, 32), "contigua")
	if _, ok := m.(*Arvore); ok {
		t.Error("diretorio=raiz não deve criar a camada de árvore")
	}
}
