// Esse arquivo vem da lógica de GO de poder fazer testes unitários, e não é parte do código principal.
// Ele contém testes para validar o comportamento das diferentes
// implementações de sistemas de arquivos simulados (Contigua, Encadeada, FAT, Inode) e suas métricas.

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestSecao5TodosMecanismos valida todas as 5 colunas da tabela da Seção 5 do enunciado.
func TestSecao5TodosMecanismos(t *testing.T) {
	baseCfg := func() Config {
		cfg := ConfigPadrao()
		cfg.Blocos = 16
		cfg.TamBloco = 512
		cfg.TamPonteiro = 4
		cfg.Politica = "first"
		cfg.Compactacao = false
		cfg.Diretos = 4
		return cfg
	}
	// Contigua com compactação: A(1500: 3 bl), C(1000: 2 bl), D(3000: 6 bl), E(2500: 5 bl)
	t.Run("ContiguaComCompactacao", func(t *testing.T) {
		cfg := baseCfg()
		cfg.Compactacao = true
		c := NovaContigua(cfg)

		c.Criar("A", 1500)
		c.Criar("B", 2048)
		c.Criar("C", 1000)
		c.Remover("B")
		if r := c.Criar("D", 3000); r.Falha != SemFalha {
			t.Fatalf("D deveria caber, falhou: %v", r.Falha)
		}
		rE := c.Criar("E", 2500)
		if rE.Falha != SemFalha {
			t.Fatalf("E deveria caber após compactação, falhou: %v", rE.Falha)
		}
		if !reflect.DeepEqual(rE.Blocos, []int{11, 12, 13, 14, 15}) {
			t.Fatalf("blocos de E = %v, esperado [11 12 13 14 15]", rE.Blocos)
		}
		if got := c.Contadores().BlocosMovidos; got != 8 {
			t.Fatalf("blocos movidos = %d, esperado 8", got)
		}
		bloco, leituras, ok := c.Ler("D", 2600)
		if !ok || bloco != 10 || leituras != 1 {
			t.Fatalf("ler D 2600: bloco=%d leituras=%d ok=%v (esperado 10, 1)", bloco, leituras, ok)
		}
		if got := c.Disco().Mapa(); got != "AAACCDDDDDDEEEEE" {
			t.Fatalf("mapa = %q, esperado AAACCDDDDDDEEEEE", got)
		}
	})

	// Encadeada: A(1500: 3 bl), B(2048: 5 bl), C(1000: 2 bl), D(3000: 6 bl), E(2500: 5 bl)
	t.Run("Encadeada", func(t *testing.T) {
		e := NovaEncadeada(baseCfg())

		rA := e.Criar("A", 1500)
		rB := e.Criar("B", 2048)
		rC := e.Criar("C", 1000)
		if !reflect.DeepEqual(rA.Blocos, []int{0, 1, 2}) ||
			!reflect.DeepEqual(rB.Blocos, []int{3, 4, 5, 6, 7}) ||
			!reflect.DeepEqual(rC.Blocos, []int{8, 9}) {
			t.Fatalf("A=%v B=%v C=%v", rA.Blocos, rB.Blocos, rC.Blocos)
		}
		e.Remover("B")
		rD := e.Criar("D", 3000)
		if !reflect.DeepEqual(rD.Blocos, []int{3, 4, 5, 6, 7, 10}) {
			t.Fatalf("D = %v, esperado [3 4 5 6 7 10]", rD.Blocos)
		}
		rE := e.Criar("E", 2500)
		if !reflect.DeepEqual(rE.Blocos, []int{11, 12, 13, 14, 15}) {
			t.Fatalf("E = %v, esperado [11 12 13 14 15]", rE.Blocos)
		}
		bloco, leituras, ok := e.Ler("D", 2600)
		if !ok || bloco != 10 || leituras != 6 {
			t.Fatalf("ler D 2600: bloco=%d leituras=%d ok=%v (esperado 10, 6)", bloco, leituras, ok)
		}
		if got := e.Disco().Mapa(); got != "AAADDDDDCCDEEEEE" {
			t.Fatalf("mapa = %q, esperado AAADDDDDCCDEEEEE", got)
		}
	})

	// FAT: A(1500: 3 bl), B(2048: 4 bl), C(1000: 2 bl), D(3000: 6 bl), E(2500: 5 bl)
	t.Run("FAT", func(t *testing.T) {
		f := NovaFAT(baseCfg())

		rA := f.Criar("A", 1500)
		rB := f.Criar("B", 2048)
		rC := f.Criar("C", 1000)
		if !reflect.DeepEqual(rA.Blocos, []int{0, 1, 2}) ||
			!reflect.DeepEqual(rB.Blocos, []int{3, 4, 5, 6}) ||
			!reflect.DeepEqual(rC.Blocos, []int{7, 8}) {
			t.Fatalf("A=%v B=%v C=%v", rA.Blocos, rB.Blocos, rC.Blocos)
		}
		f.Remover("B")
		rD := f.Criar("D", 3000)
		if !reflect.DeepEqual(rD.Blocos, []int{3, 4, 5, 6, 9, 10}) {
			t.Fatalf("D = %v, esperado [3 4 5 6 9 10]", rD.Blocos)
		}
		rE := f.Criar("E", 2500)
		if !reflect.DeepEqual(rE.Blocos, []int{11, 12, 13, 14, 15}) {
			t.Fatalf("E = %v, esperado [11 12 13 14 15]", rE.Blocos)
		}
		bloco, leituras, ok := f.Ler("D", 2600)
		if !ok || bloco != 10 || leituras != 1 {
			t.Fatalf("ler D 2600: bloco=%d leituras=%d ok=%v (esperado 10, 1)", bloco, leituras, ok)
		}
		if got := f.Disco().Mapa(); got != "AAADDDDCCDDEEEEE" {
			t.Fatalf("mapa = %q, esperado AAADDDDCCDDEEEEE", got)
		}
	})

	// Inode (D = 4): A(1500: 3 bl), B(2048: 4 bl), C(1000: 2 bl), D(3000: 6 de dados + 1 indireto),
	// E(2500: precisa de 5 + 1 indireto, há 4 livres: falha por falta de espaço)
	t.Run("Inode", func(t *testing.T) {
		n := NovoInode(baseCfg())

		n.Criar("A", 1500)
		n.Criar("B", 2048)
		n.Criar("C", 1000)
		n.Remover("B")
		rD := n.Criar("D", 3000)
		if !reflect.DeepEqual(rD.Blocos, []int{3, 4, 5, 6, 9, 10, 11}) {
			t.Fatalf("D = %v, esperado [3 4 5 6 9 10 11]", rD.Blocos)
		}
		rE := n.Criar("E", 2500)
		if rE.Falha != FaltaEspaco {
			t.Fatalf("E deveria falhar por falta de espaço, deu: %v", rE.Falha)
		}
		bloco, leituras, ok := n.Ler("D", 2600)
		if !ok || bloco != 11 || leituras != 2 {
			t.Fatalf("ler D 2600: bloco=%d leituras=%d ok=%v (esperado 11, 2)", bloco, leituras, ok)
		}
		if got := n.Disco().Mapa(); got != "AAADDDDCCdDD...." {
			t.Fatalf("mapa = %q, esperado AAADDDDCCdDD....", got)
		}
	})
}

// TestContiguaBestWorstEmpate valida que, nas políticas best e worst, o empate entre buracos de mesmo tamanho é resolvido pelo menor endereço.
func TestContiguaBestWorstEmpate(t *testing.T) {
	preparar := func(politica string) *Contigua {
		cfg := ConfigPadrao()
		cfg.Blocos, cfg.TamBloco, cfg.Politica = 14, 100, politica
		c := NovaContigua(cfg)
		// Layout: [0..1]=A(2), [2..5]=B(4), [6]=C(1), [7..10]=D(4), [11]=E(1), [12..13]=F(2)
		c.Criar("A", 200)
		c.Criar("B", 400)
		c.Criar("C", 100)
		c.Criar("D", 400)
		c.Criar("E", 100)
		c.Criar("F", 200)
		// Libera B (buraco 2..5, tam 4) e D (buraco 7..10, tam 4) -> empate de 4 blocos!
		c.Remover("B")
		c.Remover("D")
		return c
	}

	// Best fit com empate entre dois buracos de 4 blocos (2..5 e 7..10): deve vencer 2..5
	cBest := preparar("best")
	r := cBest.Criar("X", 300) // precisa de 3 blocos
	if !reflect.DeepEqual(r.Blocos, []int{2, 3, 4}) {
		t.Fatalf("best fit empate: X = %v, esperado [2 3 4]", r.Blocos)
	}

	// Worst fit com empate entre dois buracos de 4 blocos (2..5 e 7..10): deve vencer 2..5
	cWorst := preparar("worst")
	r = cWorst.Criar("X", 200) // precisa de 2 blocos
	if !reflect.DeepEqual(r.Blocos, []int{2, 3}) {
		t.Fatalf("worst fit empate: X = %v, esperado [2 3]", r.Blocos)
	}
	// Próximo arquivo de 2 blocos no worst fit deve ir para 7..10 (tam 4 > tam 2 em 4..5)
	r2 := cWorst.Criar("Y", 200)
	if !reflect.DeepEqual(r2.Blocos, []int{7, 8}) {
		t.Fatalf("worst fit segundo: Y = %v, esperado [7 8]", r2.Blocos)
	}
}

// TestContiguaFirstBestWorstDiferenca valida que as políticas first, best e worst produzem resultados diferentes quando há buracos de tamanhos distintos.
func TestContiguaFirstBestWorstDiferenca(t *testing.T) {
	// Buracos distintos: [0..4] (tam 5), [6..8] (tam 3), [10..15] (tam 6)
	preparar := func(politica string) *Contigua {
		cfg := ConfigPadrao()
		cfg.Blocos, cfg.TamBloco, cfg.Politica = 16, 100, politica
		c := NovaContigua(cfg)
		c.Criar("H1", 500) // 0..4
		c.Criar("S1", 100) // 5
		c.Criar("H2", 300) // 6..8
		c.Criar("S2", 100) // 9
		c.Criar("H3", 600) // 10..15
		c.Remover("H1")
		c.Remover("H2")
		c.Remover("H3")
		return c
	}

	// Para um arquivo de 3 blocos:
	// first -> [0..2] (primeiro que cabe, tam 5)
	// best  -> [6..8] (menor que cabe, tam 3)
	// worst -> [10..12] (maior que cabe, tam 6)
	if r := preparar("first").Criar("X", 300); !reflect.DeepEqual(r.Blocos, []int{0, 1, 2}) {
		t.Fatalf("first fit: X = %v, esperado [0 1 2]", r.Blocos)
	}
	if r := preparar("best").Criar("X", 300); !reflect.DeepEqual(r.Blocos, []int{6, 7, 8}) {
		t.Fatalf("best fit: X = %v, esperado [6 7 8]", r.Blocos)
	}
	if r := preparar("worst").Criar("X", 300); !reflect.DeepEqual(r.Blocos, []int{10, 11, 12}) {
		t.Fatalf("worst fit: X = %v, esperado [10 11 12]", r.Blocos)
	}
}

// TestInodeIndiretoDuploELimite valida a criação de arquivos com indireto duplo e o limite do i-node.
func TestInodeIndiretoDuploELimite(t *testing.T) {
	cfg := ConfigPadrao()
	cfg.Blocos = 16
	cfg.TamBloco = 8
	cfg.TamPonteiro = 4 // B/p = 2 ponteiros por bloco indireto
	cfg.Diretos = 2     // máx blocos de dados = 2 + 2 + 4 = 8
	n := NovoInode(cfg)

	// 7 blocos de dados (56 bytes):
	// k=0,1 diretos -> 0, 1
	// k=2,3 indireto simples -> 2(ind), 3, 4
	// k=4,5 indireto duplo folha 0 -> 5(duplo), 6(sub0), 7, 8
	// k=6 indireto duplo folha 1 -> 9(sub1), 10
	r := n.Criar("A", 56)
	if r.Falha != SemFalha {
		t.Fatalf("A deveria caber, falhou: %v", r.Falha)
	}
	esperado := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if !reflect.DeepEqual(r.Blocos, esperado) {
		t.Fatalf("blocos A = %v, esperado %v", r.Blocos, esperado)
	}
	if got := n.Disco().Mapa(); got != "AAaAAaaAAaA....." {
		t.Fatalf("mapa = %q, esperado AAaAAaaAAaA.....", got)
	}

	// Conferir leituras: direto (1), simples (2), duplo folha 0 (3), duplo folha 1 (3)
	casos := []struct {
		off, bloco, leituras int
	}{
		{0, 0, 1},
		{15, 1, 1},
		{16, 3, 2},
		{24, 4, 2},
		{32, 7, 3},
		{40, 8, 3},
		{48, 10, 3},
	}
	for _, tc := range casos {
		b, l, ok := n.Ler("A", tc.off)
		if !ok || b != tc.bloco || l != tc.leituras {
			t.Fatalf("ler A %d: bloco=%d leituras=%d ok=%v (esperado %d, %d)",
				tc.off, b, l, ok, tc.bloco, tc.leituras)
		}
	}

	// Espaço em disco de localização: 4 blocos indiretos * 8 bytes = 32 bytes
	if got := n.EspacoDiscoLocalizacao(); got != 32 {
		t.Fatalf("disco localização = %d, esperado 32", got)
	}
	// Memória: 1 arquivo * 4 * (2 + 3) = 20 bytes
	if got := n.MemoriaLocalizacao(); got != 20 {
		t.Fatalf("memória localização = %d, esperado 20", got)
	}

	// Arquivo excedendo limite do i-node (9 blocos = 72 bytes > máx 8)
	rLim := n.Criar("B", 72)
	if rLim.Falha != LimiteInode {
		t.Fatalf("B deveria falhar por LimiteInode, deu: %v", rLim.Falha)
	}
	if n.Contadores().FalhasLimiteInode != 1 {
		t.Fatalf("FalhasLimiteInode = %d, esperado 1", n.Contadores().FalhasLimiteInode)
	}
	// Criação atômica: disco inalterado
	if n.Disco().QtdLivres() != 5 {
		t.Fatalf("livres = %d, esperado 5", n.Disco().QtdLivres())
	}

	// Remover libera todos os 11 blocos (dados + indiretos)
	lib, ok := n.Remover("A")
	if !ok || len(lib) != 11 || n.Disco().QtdLivres() != 16 {
		t.Fatalf("remover A: ok=%v len=%d livres=%d", ok, len(lib), n.Disco().QtdLivres())
	}
}

// TestCriacaoAtomicaEComandosInvalidos valida que a criação de arquivos é atômica e que comandos inválidos não alteram o estado do sistema.
func TestCriacaoAtomicaEComandosInvalidos(t *testing.T) {
	cfg := ConfigPadrao()
	cfg.Blocos, cfg.TamBloco, cfg.TamPonteiro, cfg.Diretos = 4, 100, 4, 2

	for _, metodo := range []string{"contigua", "encadeada", "fat", "inode"} {
		m := novo(cfg, metodo)

		// Tamanho <= 0 rejeitado sem alterar disco
		if r := m.Criar("Z", 0); r.Falha != TamanhoInvalido {
			t.Errorf("%s: criar tam 0 deveria dar TamanhoInvalido, deu %v", metodo, r.Falha)
		}
		if r := m.Criar("Z", -10); r.Falha != TamanhoInvalido {
			t.Errorf("%s: criar tam -10 deveria dar TamanhoInvalido, deu %v", metodo, r.Falha)
		}

		// Criação normal + nome duplicado
		if r := m.Criar("A", 150); r.Falha != SemFalha {
			t.Fatalf("%s: criar A falhou: %v", metodo, r.Falha)
		}
		if r := m.Criar("A", 50); r.Falha != NomeExistente {
			t.Errorf("%s: criar A duplicado deu %v", metodo, r.Falha)
		}

		// Criação atômica: não cabe, disco permanece com os mesmos livres
		livresAntes := m.Disco().QtdLivres()
		if r := m.Criar("BIG", 500); r.Falha == SemFalha {
			t.Errorf("%s: BIG não deveria caber", metodo)
		}
		if m.Disco().QtdLivres() != livresAntes {
			t.Errorf("%s: criação atômica violada (livres antes=%d, depois=%d)",
				metodo, livresAntes, m.Disco().QtdLivres())
		}

		// Ler inválido não conta leitura
		if _, _, ok := m.Ler("INEXISTENTE", 0); ok {
			t.Errorf("%s: ler inexistente deveria falhar", metodo)
		}
		if _, _, ok := m.Ler("A", -1); ok {
			t.Errorf("%s: ler offset negativo deveria falhar", metodo)
		}
		if _, _, ok := m.Ler("A", 150); ok {
			t.Errorf("%s: ler offset == tamanho deveria falhar", metodo)
		}
		if m.Contadores().AcessosLeitura != 0 {
			t.Errorf("%s: leituras inválidas contaram %d acessos", metodo, m.Contadores().AcessosLeitura)
		}

		// Remover inexistente
		if _, ok := m.Remover("INEXISTENTE"); ok {
			t.Errorf("%s: remover inexistente deveria falhar", metodo)
		}
	}
}

// TestMetricasExatas valida que as métricas coletadas correspondem exatamente aos cálculos esperados para os casos de teste.
func TestMetricasExatas(t *testing.T) {
	cfg := ConfigPadrao()
	cfg.Blocos, cfg.TamBloco, cfg.TamPonteiro, cfg.Diretos = 16, 512, 4, 4

	// Caso Seção 5 na Encadeada: A(1500: 3 bl), C(1000: 2 bl), D(3000: 6 bl), E(2500: 5 bl)
	e := NovaEncadeada(cfg)
	e.Criar("A", 1500)
	e.Criar("B", 2048)
	e.Criar("C", 1000)
	e.Remover("B")
	e.Criar("D", 3000)
	e.Criar("E", 2500)
	e.Ler("D", 2600) // 6 leituras

	r := ColetarMetricas(e)
	// Fragmentação interna encadeada (util=508):
	// A: 3*508-1500 = 24; C: 2*508-1000 = 16; D: 6*508-3000 = 48; E: 5*508-2500 = 40 -> total 128
	if r.FragInternaTotal != 128 {
		t.Errorf("Encadeada FragInternaTotal = %d, esperado 128", r.FragInternaTotal)
	}
	// Espaço disco localização: 16 blocos * 4 bytes = 64 bytes
	if r.DiscoLocalizacao != 64 {
		t.Errorf("Encadeada DiscoLocalizacao = %d, esperado 64", r.DiscoLocalizacao)
	}
	if r.MemoriaLocalizacao != 0 {
		t.Errorf("Encadeada MemoriaLocalizacao = %d, esperado 0", r.MemoriaLocalizacao)
	}
	// Espalhamento: A(1), C(1), D(2: 3..7 e 10), E(1) -> média 5/4 = 1.25, máx 2, frag 1/4
	if r.EspalhamentoMax != 2 || r.ArquivosFragment != 1 || r.EspalhamentoMedia != 1.25 {
		t.Errorf("Encadeada espalhamento = media:%.2f max:%d frag:%d", r.EspalhamentoMedia, r.EspalhamentoMax, r.ArquivosFragment)
	}
	if r.LeiturasMedia != 6.0 {
		t.Errorf("Encadeada LeiturasMedia = %.2f, esperado 6.00", r.LeiturasMedia)
	}

	// FAT: memória = 16 * 4 = 64 bytes, disco localização = 0
	f := NovaFAT(cfg)
	f.Criar("A", 1500)
	rf := ColetarMetricas(f)
	if rf.MemoriaLocalizacao != 64 || rf.DiscoLocalizacao != 0 || rf.FragInternaTotal != 3*512-1500 {
		t.Errorf("FAT métricas inesperadas: %+v", rf)
	}
}

// TestLerSetupEValidacoes valida a leitura de arquivos de configuração e comandos, espaços, comentários e linhas vazias.
func TestLerSetupEValidacoes(t *testing.T) {
	dir := t.TempDir()
	// Arquivo com CRLF, espaços em torno de '=', comentários e linhas vazias
	conteudo := "# comentário\r\n\r\nmetodo = todos \r\nblocos = 32\r\ntam_bloco = 256\r\ntam_ponteiro = 4\r\n" +
		"politica = best\r\ncompactacao = sim\r\ndiretos = 8\r\narquivos = 10\r\n" +
		"tam_min = 100\r\ntam_max = 500\r\ndistribuicao = pequenos\r\nprob_remocao = 0.5\r\nsemente = 7\r\n" +
		"---\r\n# comando comentado\r\ncriar A 100\r\nmapa\r\n"
	caminho := filepath.Join(dir, "setup_crlf.txt")
	if err := os.WriteFile(caminho, []byte(conteudo), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, cmds, err := LerSetup(caminho)
	if err != nil {
		t.Fatalf("LerSetup falhou: %v", err)
	}
	if cfg.Blocos != 32 || cfg.Politica != "best" || !cfg.Compactacao || cfg.Distribuicao != "pequenos" {
		t.Fatalf("config inesperada: %+v", cfg)
	}
	if !reflect.DeepEqual(cmds, []string{"criar A 100", "mapa"}) {
		t.Fatalf("comandos = %v", cmds)
	}

	// Setup inválido (compactacao=talvez)
	inv := filepath.Join(dir, "inv.txt")
	_ = os.WriteFile(inv, []byte("compactacao=talvez\n"), 0644)
	if _, _, err := LerSetup(inv); err == nil {
		t.Fatal("esperava erro para compactacao=talvez")
	}

	// Setup inválido (tam_bloco <= tam_ponteiro)
	inv2 := filepath.Join(dir, "inv2.txt")
	_ = os.WriteFile(inv2, []byte("tam_bloco=4\ntam_ponteiro=4\n"), 0644)
	if _, _, err := LerSetup(inv2); err == nil {
		t.Fatal("esperava erro para tam_bloco <= tam_ponteiro")
	}
}

// TestCargaAutomaticaReprodutibilidade valida que a carga automática é determinística para a mesma semente e que os resultados das métricas são consistentes entre execuções.
func TestCargaAutomaticaReprodutibilidade(t *testing.T) {
	cfg := ConfigPadrao()
	cfg.Blocos = 256
	cfg.TamBloco = 512
	cfg.TamPonteiro = 4
	cfg.Diretos = 4
	cfg.Arquivos = 200
	cfg.TamMin = 512
	cfg.TamMax = 8192
	cfg.Distribuicao = "pequenos"
	cfg.ProbRemocao = 0.4
	cfg.Semente = 42

	passos1 := GerarCarga(cfg)
	passos2 := GerarCarga(cfg)
	if !reflect.DeepEqual(passos1, passos2) {
		t.Fatal("GerarCarga não é determinístico para a mesma semente")
	}
	for _, p := range passos1 {
		if p.Tam < cfg.TamMin || p.Tam > cfg.TamMax {
			t.Fatalf("tamanho fora da faixa: %d", p.Tam)
		}
	}

	for _, metodo := range []string{"contigua", "encadeada", "fat", "inode"} {
		m1 := novo(cfg, metodo)
		m2 := novo(cfg, metodo)
		rodarCarga(passos1, m1)
		rodarCarga(passos2, m2)

		r1 := ColetarMetricas(m1)
		r2 := ColetarMetricas(m2)
		if r1 != r2 {
			t.Fatalf("%s: execuções com mesma semente divergiram: %+v vs %+v", metodo, r1, r2)
		}
		if r1.AcessosLeitura == 0 {
			t.Errorf("%s: esperava leituras aleatórias durante a carga", metodo)
		}
		if (metodo == "contigua" || metodo == "fat") && r1.LeiturasMedia != 1.0 {
			t.Errorf("%s: leituras médias = %.2f, esperado 1.00", metodo, r1.LeiturasMedia)
		}
		if (metodo == "encadeada" || metodo == "inode") && r1.LeiturasMedia < 1.0 {
			t.Errorf("%s: leituras médias inválidas: %.2f", metodo, r1.LeiturasMedia)
		}
	}
}
