package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("uso: ./simulador setup.txt")
		os.Exit(1)
	}
	cfg, comandos, err := LerSetup(os.Args[1])
	if err != nil {
		fmt.Println("erro:", err)
		os.Exit(1)
	}

	for _, metodo := range metodos(cfg) {
		m := novo(cfg, metodo)
		if m == nil {
			fmt.Println("erro: método desconhecido:", metodo)
			os.Exit(1)
		}
		fmt.Printf("=== %s ===\n", m.Nome())
		for _, linha := range comandos {
			executar(m, linha)
		}
		if cfg.Arquivos > 0 {
			// A carga automática começa sempre em um disco vazio.
			m = novo(cfg, metodo)
			fmt.Printf("--- carga automática (%s) ---\n", m.Nome())
			rodarCarga(cfg, m)
			ImprimirEstat(m)
		}
	}
}

func metodos(cfg Config) []string {
	if cfg.Metodo == "todos" {
		return []string{"contigua", "encadeada", "fat", "inode"}
	}
	return []string{cfg.Metodo}
}

func novo(cfg Config, metodo string) Mecanismo {
	switch metodo {
	case "contigua":
		return NovaContigua(cfg)
	case "encadeada":
		return NovaEncadeada(cfg)
	case "fat":
		return NovaFAT(cfg)
	case "inode":
		return NovoInode(cfg)
	}
	return nil
}

func rodarCarga(cfg Config, m Mecanismo) {
	for _, p := range GerarCarga(cfg) {
		m.Criar(p.Nome, p.Tam)
		if p.Remove {
			nomes := m.Nomes() // já ordenados
			if len(nomes) > 0 {
				sort.Strings(nomes)
				m.Remover(nomes[int(p.U*float64(len(nomes)))])
			}
		}
	}
}

// executar interpreta uma linha de comando do setup (Seção 2).
// Comando inválido: avisa e segue, sem alterar o disco.
func executar(m Mecanismo, linha string) {
	campos := strings.Fields(linha)
	if len(campos) == 0 {
		return
	}
	switch campos[0] {
	case "criar":
		if len(campos) != 3 {
			fmt.Println("erro: uso: criar <nome> <tamanho>")
			return
		}
		tam, err := strconv.Atoi(campos[2])
		if err != nil || tam < 0 {
			fmt.Println("erro: tamanho inválido:", campos[2])
			return
		}
		r := m.Criar(campos[1], tam)
		if r.Falha != SemFalha {
			fmt.Printf("criar %s: falhou (%s)\n", campos[1], r.Falha)
		} else {
			fmt.Printf("criar %s: blocos %v\n", campos[1], r.Blocos)
		}
	case "remover":
		if len(campos) != 2 {
			fmt.Println("erro: uso: remover <nome>")
			return
		}
		if blocos, ok := m.Remover(campos[1]); ok {
			fmt.Printf("remover %s: liberou %v\n", campos[1], blocos)
		} else {
			fmt.Printf("erro: arquivo %s não existe\n", campos[1])
		}
	case "ler":
		if len(campos) != 3 {
			fmt.Println("erro: uso: ler <nome> <offset>")
			return
		}
		off, err := strconv.Atoi(campos[2])
		if err != nil {
			fmt.Println("erro: offset inválido:", campos[2])
			return
		}
		if bloco, leituras, ok := m.Ler(campos[1], off); ok {
			fmt.Printf("ler %s %d: bloco %d, %d leitura(s)\n", campos[1], off, bloco, leituras)
		} else {
			fmt.Printf("erro: não foi possível ler %s no offset %d\n", campos[1], off)
		}
	case "mapa":
		fmt.Println(m.Disco().Mapa())
	case "estat":
		ImprimirEstat(m)
	default:
		fmt.Println("erro: comando desconhecido:", campos[0])
	}
}
