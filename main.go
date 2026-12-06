// Arquivo main.go contém a função principal do simulador de sistema de arquivos.
// Ele lê o arquivo de configuração, interpreta os comandos e executa as operações no mecanismo de armazenamento escolhido.
// O simulador suporta diferentes métodos de alocação (contígua, encadeada, FAT, inode) e pode gerar métricas em formato CSV para análise posterior.
// Os comandos criar, remover, ler, mapa, estat e mkdir são interpretados aqui; quem valida cada operação são os mecanismos,
// e o main imprime o resultado (ou o erro) e segue para o próximo comando.

package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	csvOut := flag.Bool("csv", false, "exporta métricas em formato CSV")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("uso: ./simulador [-csv] setup.txt")
		os.Exit(1)
	}
	cfg, comandos, err := LerSetup(flag.Arg(0))
	if err != nil {
		fmt.Println("erro:", err)
		os.Exit(1)
	}

	var carga []Passo
	if cfg.Arquivos > 0 {
		carga = GerarCarga(cfg)
	}

	if *csvOut {
		ImprimirCabecalhoCSV()
		for _, metodo := range metodos(cfg) {
			m := novo(cfg, metodo)
			if m == nil {
				fmt.Fprintln(os.Stderr, "erro: método desconhecido:", metodo)
				os.Exit(1)
			}
			if cfg.Arquivos > 0 {
				rodarCarga(carga, m)
			} else {
				for _, linha := range comandos {
					executar(m, linha, true)
				}
			}
			ImprimirLinhaCSV(m)
		}
		return
	}

	for _, metodo := range metodos(cfg) {
		m := novo(cfg, metodo)
		if m == nil {
			fmt.Println("erro: método desconhecido:", metodo)
			os.Exit(1)
		}
		fmt.Printf("=== %s ===\n", m.Nome())
		for _, linha := range comandos {
			executar(m, linha, false)
		}
		if cfg.Arquivos > 0 {
			// A carga automática começa sempre em um disco vazio.
			m = novo(cfg, metodo)
			fmt.Printf("--- carga automática (%s) ---\n", m.Nome())
			rodarCarga(carga, m)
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

// novo cria o mecanismo e, com diretorio=arvore, acrescenta os diretórios por cima.
func novo(cfg Config, metodo string) Mecanismo {
	m := novoMecanismo(cfg, metodo)
	if m == nil || cfg.Diretorio != "arvore" {
		return m
	}
	return NovaArvore(m)
}

func novoMecanismo(cfg Config, metodo string) Mecanismo {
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

func rodarCarga(passos []Passo, m Mecanismo) {
	for _, p := range passos {
		m.Criar(p.Nome, p.Tam)

		// 1 leitura aleatória por passo em um arquivo existente.
		nomes := m.Nomes()
		if len(nomes) > 0 {
			alvo := nomes[int(p.UArq*float64(len(nomes)))]
			if tam, ok := m.Tamanho(alvo); ok && tam > 0 {
				off := int(p.UOff * float64(tam))
				m.Ler(alvo, off)
			}
		}

		if p.Remove {
			nomes = m.Nomes()
			if len(nomes) > 0 {
				m.Remover(nomes[int(p.U*float64(len(nomes)))])
			}
		}
	}
}

// executar interpreta uma linha de comando do setup (Seção 2).
// Comando inválido: avisa e segue, sem alterar o disco.
func executar(m Mecanismo, linha string, silencioso bool) {
	campos := strings.Fields(linha)
	if len(campos) == 0 {
		return
	}
	switch campos[0] {
	case "linha":
		if len(campos) != 1 {
			if !silencioso {
				fmt.Println("erro: uso: linha")
			}
			return
		}
		if !silencioso {
			fmt.Println()
		}
	case "criar":
		if len(campos) != 3 {
			if !silencioso {
				fmt.Println("erro: uso: criar <nome> <tamanho>")
			}
			return
		}
		tam, err := strconv.Atoi(campos[2])
		if err != nil || tam <= 0 {
			if !silencioso {
				fmt.Println("erro: tamanho inválido:", campos[2])
			}
			return
		}
		r := m.Criar(campos[1], tam)
		if !silencioso {
			if r.Falha != SemFalha {
				fmt.Printf("criar %s: falhou (%s)\n", campos[1], r.Falha)
			} else {
				fmt.Printf("criar %s: blocos %v\n", campos[1], r.Blocos)
			}
		}
	case "mkdir":
		if len(campos) != 2 {
			if !silencioso {
				fmt.Println("erro: uso: mkdir <caminho>")
			}
			return
		}
		arv, ok := m.(*Arvore)
		if !ok {
			if !silencioso {
				fmt.Println("erro: mkdir exige diretorio=arvore no setup")
			}
			return
		}
		r := arv.Mkdir(campos[1])
		if !silencioso {
			if r.Falha != SemFalha {
				fmt.Printf("mkdir %s: falhou (%s)\n", campos[1], r.Falha)
			} else {
				fmt.Printf("mkdir %s: blocos %v\n", campos[1], r.Blocos)
			}
		}
	case "remover":
		if len(campos) != 2 {
			if !silencioso {
				fmt.Println("erro: uso: remover <nome>")
			}
			return
		}
		if blocos, ok := m.Remover(campos[1]); ok {
			if !silencioso {
				fmt.Printf("remover %s: liberou %v\n", campos[1], blocos)
			}
		} else if !silencioso {
			fmt.Printf("erro: arquivo %s não existe\n", campos[1])
		}
	case "ler":
		if len(campos) != 3 {
			if !silencioso {
				fmt.Println("erro: uso: ler <nome> <offset>")
			}
			return
		}
		off, err := strconv.Atoi(campos[2])
		if err != nil {
			if !silencioso {
				fmt.Println("erro: offset inválido:", campos[2])
			}
			return
		}
		if bloco, leituras, ok := m.Ler(campos[1], off); ok {
			if !silencioso {
				fmt.Printf("ler %s %d: bloco %d, %d leitura(s)\n", campos[1], off, bloco, leituras)
			}
		} else if !silencioso {
			fmt.Printf("erro: não foi possível ler %s no offset %d\n", campos[1], off)
		}
	case "mapa":
		if !silencioso {
			fmt.Println(m.Disco().Mapa())
		}
	case "estat":
		if !silencioso {
			ImprimirEstat(m)
		}
	default:
		if !silencioso {
			fmt.Println("erro: comando desconhecido:", campos[0])
		}
	}
}
