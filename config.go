// Esse arquivo tem a função de criar configurações padrões para caso não venha no setup, ler o setup e validar a configuração lida.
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
	Diretorio    string // nao (padrão), raiz (bloco 0 = diretório plano) ou arvore (bloco 0 = raiz + mkdir)
	TamEntrada   int    // bytes de uma entrada (diretorio=raiz ou arvore)
}

// DiretorioEmDisco diz se o bloco 0 guarda o diretório raiz (diretorio=raiz ou arvore).
func (c Config) DiretorioEmDisco() bool {
	return c.Diretorio == "raiz" || c.Diretorio == "arvore"
}

// ConfigPadrao define valores razoáveis para chaves que não aparecerem no setup.
func ConfigPadrao() Config {
	return Config{
		Metodo: "todos", Blocos: 16, TamBloco: 512, TamPonteiro: 4,
		Politica: "first", Compactacao: false, Diretos: 12, Arquivos: 0,
		TamMin: 1024, TamMax: 131072, Distribuicao: "uniforme",
		ProbRemocao: 0.4, Semente: 42,
		Diretorio: "nao", TamEntrada: 32,
	}
}

// LerSetup lê o arquivo de setup: linhas chave=valor, depois (opcional) "---"
// e comandos. Devolve a configuração validada e a lista de comandos.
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
	if err := sc.Err(); err != nil {
		return cfg, nil, err
	}
	if err := validarConfig(cfg); err != nil {
		return cfg, nil, err
	}
	return cfg, comandos, nil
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
		switch valor {
		case "sim":
			cfg.Compactacao = true
		case "nao":
			cfg.Compactacao = false
		default:
			return fmt.Errorf("valor inválido para compactacao: %q (use sim ou nao)", valor)
		}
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
	case "diretorio":
		cfg.Diretorio = valor
	case "tam_entrada":
		cfg.TamEntrada, err = strconv.Atoi(valor)
	default:
		return fmt.Errorf("parâmetro desconhecido: %q", chave)
	}
	if err != nil {
		return fmt.Errorf("valor inválido para %s: %q", chave, valor)
	}
	return nil
}

func validarConfig(cfg Config) error {
	switch cfg.Metodo {
	case "contigua", "encadeada", "fat", "inode", "todos":
	default:
		return fmt.Errorf("metodo inválido: %q", cfg.Metodo)
	}
	if cfg.Blocos <= 0 {
		return fmt.Errorf("blocos deve ser positivo: %d", cfg.Blocos)
	}
	if cfg.TamBloco <= 0 {
		return fmt.Errorf("tam_bloco deve ser positivo: %d", cfg.TamBloco)
	}
	if cfg.TamPonteiro <= 0 {
		return fmt.Errorf("tam_ponteiro deve ser positivo: %d", cfg.TamPonteiro)
	}
	if cfg.TamBloco <= cfg.TamPonteiro {
		return fmt.Errorf("tam_bloco (%d) deve ser maior que tam_ponteiro (%d)", cfg.TamBloco, cfg.TamPonteiro)
	}
	switch cfg.Politica {
	case "first", "best", "worst":
	default:
		return fmt.Errorf("politica inválida: %q", cfg.Politica)
	}
	if cfg.Diretos < 0 {
		return fmt.Errorf("diretos não pode ser negativo: %d", cfg.Diretos)
	}
	if cfg.Arquivos < 0 {
		return fmt.Errorf("arquivos não pode ser negativo: %d", cfg.Arquivos)
	}
	if cfg.TamMin < 0 || cfg.TamMax < cfg.TamMin {
		return fmt.Errorf("faixa de tamanhos inválida: tam_min=%d, tam_max=%d", cfg.TamMin, cfg.TamMax)
	}
	if cfg.Arquivos > 0 && cfg.TamMin <= 0 {
		return fmt.Errorf("tam_min deve ser positivo na carga automática: %d", cfg.TamMin)
	}
	switch cfg.Distribuicao {
	case "uniforme", "pequenos":
	default:
		return fmt.Errorf("distribuicao inválida: %q", cfg.Distribuicao)
	}
	if cfg.ProbRemocao < 0 || cfg.ProbRemocao > 1 {
		return fmt.Errorf("prob_remocao deve estar entre 0 e 1: %v", cfg.ProbRemocao)
	}
	switch cfg.Diretorio {
	case "nao", "raiz", "arvore":
	default:
		return fmt.Errorf("diretorio inválido: %q (use nao, raiz ou arvore)", cfg.Diretorio)
	}
	if cfg.DiretorioEmDisco() {
		if cfg.Blocos < 2 {
			return fmt.Errorf("diretorio=raiz/arvore precisa de pelo menos 2 blocos: %d", cfg.Blocos)
		}
		if cfg.TamEntrada <= 0 || cfg.TamEntrada > cfg.TamBloco {
			return fmt.Errorf("tam_entrada deve estar entre 1 e tam_bloco (%d): %d", cfg.TamBloco, cfg.TamEntrada)
		}
	}
	return nil
}
