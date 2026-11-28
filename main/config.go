package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config guarda todos os parâmetros da Seção 4 do enunciado.
type Config struct {
	Metodo       string // contigua, encadeada, fat, inode ou todos
	Blocos       int
	TamBloco     int
	TamPonteiro  int
	Politica     string // first, best, worst
	Compactacao  bool
	Diretos      int
	Arquivos     int // 0 = sem carga automática
	TamMin       int
	TamMax       int
	Distribuicao string // uniforme ou pequenos
	ProbRemocao  float64
	Semente      int64
}

// ConfigPadrao define valores razoáveis para chaves que não aparecerem no setup.
func ConfigPadrao() Config {
	return Config{
		Metodo: "todos", Blocos: 16, TamBloco: 512, TamPonteiro: 4,
		Politica: "first", Compactacao: false, Diretos: 12, Arquivos: 0,
		TamMin: 1024, TamMax: 131072, Distribuicao: "uniforme",
		ProbRemocao: 0.4, Semente: 42,
	}
}

// LerSetup lê o arquivo de setup: linhas chave=valor, depois (opcional) "---"
// e comandos. Devolve a configuração e a lista de comandos.
func LerSetup(caminho string) (Config, []string, error) {
	cfg := ConfigPadrao()
	f, err := os.Open(caminho)
	if err != nil {
		return cfg, nil, err
	}
	defer f.Close()

	var comandos []string
	emComandos := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		// TrimSpace também remove o \r dos finais de linha do Windows.
		linha := strings.TrimSpace(sc.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		if linha == "---" {
			emComandos = true
			continue
		}
		if emComandos {
			comandos = append(comandos, linha)
			continue
		}
		chave, valor, ok := strings.Cut(linha, "=")
		if !ok {
			return cfg, nil, fmt.Errorf("linha inválida: %q", linha)
		}
		if err := aplicar(&cfg, strings.TrimSpace(chave), strings.TrimSpace(valor)); err != nil {
			return cfg, nil, err
		}
	}
	return cfg, comandos, sc.Err()
}

func aplicar(cfg *Config, chave, valor string) error {
	var err error
	switch chave {
	case "metodo":
		cfg.Metodo = valor
	case "blocos":
		cfg.Blocos, err = strconv.Atoi(valor)
	case "tam_bloco":
		cfg.TamBloco, err = strconv.Atoi(valor)
	case "tam_ponteiro":
		cfg.TamPonteiro, err = strconv.Atoi(valor)
	case "politica":
		cfg.Politica = valor
	case "compactacao":
		cfg.Compactacao = valor == "sim"
	case "diretos":
		cfg.Diretos, err = strconv.Atoi(valor)
	case "arquivos":
		cfg.Arquivos, err = strconv.Atoi(valor)
	case "tam_min":
		cfg.TamMin, err = strconv.Atoi(valor)
	case "tam_max":
		cfg.TamMax, err = strconv.Atoi(valor)
	case "distribuicao":
		cfg.Distribuicao = valor
	case "prob_remocao":
		cfg.ProbRemocao, err = strconv.ParseFloat(valor, 64)
	case "semente":
		cfg.Semente, err = strconv.ParseInt(valor, 10, 64)
	default:
		return fmt.Errorf("parâmetro desconhecido: %q", chave)
	}
	if err != nil {
		return fmt.Errorf("valor inválido para %s: %q", chave, valor)
	}
	return nil
}
