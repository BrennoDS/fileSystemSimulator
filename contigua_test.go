// Como o simulador_test.go, mas com foco em testar o método contíguo.
package main

import "testing"

// Caso da Seção 5, coluna "Contígua" (sem compactação).
func TestContiguaSecao5(t *testing.T) {
	cfg := ConfigPadrao()
	cfg.Blocos, cfg.TamBloco, cfg.Politica = 16, 512, "first"
	c := NovaContigua(cfg)

	c.Criar("A", 1500)
	c.Criar("B", 2048)
	c.Criar("C", 1000)
	c.Remover("B")
	if r := c.Criar("D", 3000); r.Falha != SemFalha {
		t.Fatalf("D deveria caber, falhou: %v", r.Falha)
	}
	if r := c.Criar("E", 2500); r.Falha != FragmentacaoExterna {
		t.Fatalf("E deveria falhar por fragmentação externa, deu: %v", r.Falha)
	}
	bloco, leituras, ok := c.Ler("D", 2600)
	if !ok || bloco != 14 || leituras != 1 {
		t.Fatalf("ler D 2600: bloco=%d leituras=%d ok=%v (esperado 14, 1)", bloco, leituras, ok)
	}
	if got := c.Disco().Mapa(); got != "AAA....CCDDDDDD." {
		t.Fatalf("mapa = %q", got)
	}
}
