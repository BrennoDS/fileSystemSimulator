// Como o simulador_test.go, mas com foco na extensão de diretório (diretorio=raiz).
// Testa a reserva do bloco 0, o diretório cheio, a compactação, a métrica de espaço de localização e a leitura do setup.

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Extensão da equipe: diretorio=raiz reserva o bloco 0 para o diretório.

func dirCfg(blocos, tamBloco, tamEntrada int) Config {
	cfg := ConfigPadrao()
	cfg.Blocos, cfg.TamBloco, cfg.TamEntrada = blocos, tamBloco, tamEntrada
	cfg.Diretorio = "raiz"
	return cfg
}

func TestDiretorioRaizReservaBloco0(t *testing.T) {
	for _, metodo := range []string{"contigua", "encadeada", "fat", "inode"} {
		t.Run(metodo, func(t *testing.T) {
			m := novo(dirCfg(16, 512, 32), metodo)
			r := m.Criar("A", 1500)
			if r.Falha != SemFalha {
				t.Fatalf("criar A falhou: %v", r.Falha)
			}
			if !reflect.DeepEqual(r.Blocos, []int{1, 2, 3}) && metodo != "inode" {
				t.Errorf("blocos = %v, esperado [1 2 3]", r.Blocos)
			}
			if got := m.Disco().Mapa(); got[0] != '#' {
				t.Errorf("mapa = %q, o bloco 0 deveria ser '#'", got)
			}
			if metodo == "inode" {
				want := 2 * 4 * (m.Config().Diretos + 3) // i-node do arquivo A + i-node da raiz
				if got := m.MemoriaLocalizacao(); got != want {
					t.Errorf("MemoriaLocalizacao = %d, esperado %d (arquivo A + raiz)", got, want)
				}
			}
		})
	}
}

func TestDiretorioDesligadoNaoMudaNada(t *testing.T) {
	cfg := ConfigPadrao() // diretorio=nao
	m := NovaContigua(cfg)
	if r := m.Criar("A", 1500); !reflect.DeepEqual(r.Blocos, []int{0, 1, 2}) {
		t.Errorf("blocos = %v, esperado [0 1 2]", r.Blocos)
	}
}

func TestDiretorioCheio(t *testing.T) {
	// 512 / 256 = 2 entradas: o terceiro arquivo não cabe no diretório.
	for _, metodo := range []string{"contigua", "encadeada", "fat", "inode"} {
		t.Run(metodo, func(t *testing.T) {
			m := novo(dirCfg(64, 512, 256), metodo)
			m.Criar("A", 100)
			m.Criar("B", 100)
			livresAntes := m.Disco().QtdLivres()
			if r := m.Criar("C", 100); r.Falha != DiretorioCheio {
				t.Fatalf("C deveria falhar por diretório cheio, deu: %v", r.Falha)
			}
			if m.Disco().QtdLivres() != livresAntes {
				t.Error("a falha deve ser atômica: nenhum bloco pode ser alocado")
			}
			if m.Contadores().FalhasDiretorio != 1 {
				t.Errorf("FalhasDiretorio = %d, esperado 1", m.Contadores().FalhasDiretorio)
			}
			m.Remover("A")
			if r := m.Criar("C", 100); r.Falha != SemFalha {
				t.Errorf("depois de remover A, C deveria caber: %v", r.Falha)
			}
		})
	}
}

func TestDiretorioCompactacaoNaoMexeNoBloco0(t *testing.T) {
	cfg := dirCfg(6, 512, 32)
	cfg.Compactacao = true
	c := NovaContigua(cfg)
	for _, n := range []string{"A", "B", "C", "D", "E"} {
		c.Criar(n, 512) // um bloco cada: blocos 1 a 5
	}
	c.Remover("B")
	c.Remover("D")
	if r := c.Criar("F", 1024); r.Falha != SemFalha {
		t.Fatalf("F deveria caber após compactar: %v", r.Falha)
	}
	if got := c.Disco().Mapa(); got != "#ACEFF" {
		t.Errorf("mapa = %q, esperado #ACEFF", got)
	}
	if c.Contadores().BlocosMovidos != 2 {
		t.Errorf("BlocosMovidos = %d, esperado 2 (C e E)", c.Contadores().BlocosMovidos)
	}
}

func TestDiretorioContaComoEspacoDeLocalizacao(t *testing.T) {
	r := ColetarMetricas(NovaContigua(dirCfg(16, 512, 32)))
	if r.DiscoLocalizacao != 512 {
		t.Errorf("DiscoLocalizacao = %d, esperado 512 (o bloco do diretório)", r.DiscoLocalizacao)
	}
	if r := ColetarMetricas(NovaContigua(ConfigPadrao())); r.DiscoLocalizacao != 0 {
		t.Errorf("sem diretório, DiscoLocalizacao = %d, esperado 0", r.DiscoLocalizacao)
	}
}

func TestSetupDiretorio(t *testing.T) {
	escrever := func(conteudo string) string {
		p := filepath.Join(t.TempDir(), "setup.txt")
		if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cfg, _, err := LerSetup(escrever("blocos=16\r\ndiretorio = raiz\r\ntam_entrada=64\r\n"))
	if err != nil || cfg.Diretorio != "raiz" || cfg.TamEntrada != 64 {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	for _, ruim := range []string{
		"diretorio=pasta\n",
		"diretorio=raiz\ntam_entrada=0\n",
		"diretorio=raiz\ntam_entrada=9999\n",
		"diretorio=raiz\nblocos=1\n",
	} {
		if _, _, err := LerSetup(escrever(ruim)); err == nil {
			t.Errorf("deveria rejeitar %q", ruim)
		}
	}
}
