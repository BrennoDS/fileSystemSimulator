// Este arquivo tem função de pegar todas as métricas pedidas no documento que são necessárias para o relatório final. 
// Ele coleta as métricas de um mecanismo e imprime no formato desejado, seja em texto ou CSV.

package main

import "fmt"

// ResumoMetricas reúne todas as 9 métricas mínimas obrigatórias (Seção 2).
type ResumoMetricas struct {
	BlocosOcupados      int
	BlocosTotal         int
	OcupacaoPct         float64
	FalhasEspaco        int
	FalhasFragmentacao  int
	FalhasLimiteInode   int
	FalhasDiretorio     int
	BuracosQtd          int
	BuracoMaior         int
	FragInternaTotal    int
	FragInternaMedia    float64
	DiscoLocalizacao    int
	MemoriaLocalizacao  int
	ArquivosExistentes  int
	EspalhamentoMedia   float64
	EspalhamentoMax     int
	ArquivosFragment    int
	ArquivosFragmentPct float64
	AcessosLeitura      int
	TotalLeiturasDisco  int
	LeiturasMedia       float64
	BlocosMovidos       int
}

// bytesDiretorio: com diretorio=raiz, o bloco 0 inteiro conta como espaço em disco
// gasto para localizar os arquivos.
func bytesDiretorio(cfg Config) int {
	if cfg.DiretorioEmDisco() {
		return cfg.TamBloco
	}
	return 0
}

func ColetarMetricas(m Mecanismo) ResumoMetricas {
	d := m.Disco()
	c := m.Contadores()
	total := len(d.Blocos)
	livres := d.QtdLivres()
	ocupados := total - livres
	ocupPct := 0.0
	if total > 0 {
		ocupPct = 100 * float64(ocupados) / float64(total)
	}
	qtdBuracos, maiorBuraco := d.Buracos()
	fragTotal, qtdArqs := m.FragInterna()
	fragMedia := 0.0
	if qtdArqs > 0 {
		fragMedia = float64(fragTotal) / float64(qtdArqs)
	}
	esp := m.Espalhamento()
	espMedia := 0.0
	fragArqPct := 0.0
	if esp.Arquivos > 0 {
		espMedia = float64(esp.TotalTrechos) / float64(esp.Arquivos)
		fragArqPct = 100 * float64(esp.Fragmentados) / float64(esp.Arquivos)
	}
	leiturasMedia := 0.0
	if c.AcessosLeitura > 0 {
		leiturasMedia = float64(c.TotalLeiturasDisco) / float64(c.AcessosLeitura)
	}

	return ResumoMetricas{
		BlocosOcupados:      ocupados,
		BlocosTotal:         total,
		OcupacaoPct:         ocupPct,
		FalhasEspaco:        c.FalhasEspaco,
		FalhasFragmentacao:  c.FalhasFragmentacao,
		FalhasLimiteInode:   c.FalhasLimiteInode,
		FalhasDiretorio:     c.FalhasDiretorio,
		BuracosQtd:          qtdBuracos,
		BuracoMaior:         maiorBuraco,
		FragInternaTotal:    fragTotal,
		FragInternaMedia:    fragMedia,
		DiscoLocalizacao:    m.EspacoDiscoLocalizacao() + bytesDiretorio(m.Config()),
		MemoriaLocalizacao:  m.MemoriaLocalizacao(),
		ArquivosExistentes:  esp.Arquivos,
		EspalhamentoMedia:   espMedia,
		EspalhamentoMax:     esp.MaxTrechos,
		ArquivosFragment:    esp.Fragmentados,
		ArquivosFragmentPct: fragArqPct,
		AcessosLeitura:      c.AcessosLeitura,
		TotalLeiturasDisco:  c.TotalLeiturasDisco,
		LeiturasMedia:       leiturasMedia,
		BlocosMovidos:       c.BlocosMovidos,
	}
}

// ImprimirEstat mostra todas as 9 métricas mínimas obrigatórias.
func ImprimirEstat(m Mecanismo) {
	r := ColetarMetricas(m)

	fmt.Printf("ocupação: %d/%d blocos (%.1f%%)\n", r.BlocosOcupados, r.BlocosTotal, r.OcupacaoPct)
	if r.FalhasLimiteInode > 0 {
		fmt.Printf("falhas de criação: %d por falta de espaço, %d por fragmentação externa, %d por limite do i-node\n",
			r.FalhasEspaco, r.FalhasFragmentacao, r.FalhasLimiteInode)
	} else {
		fmt.Printf("falhas de criação: %d por falta de espaço, %d por fragmentação externa\n",
			r.FalhasEspaco, r.FalhasFragmentacao)
	}
	if r.FalhasDiretorio > 0 {
		fmt.Printf("falhas de criação por diretório cheio: %d\n", r.FalhasDiretorio)
	}
	fmt.Printf("buracos: %d (maior: %d blocos)\n", r.BuracosQtd, r.BuracoMaior)
	fmt.Printf("fragmentação interna: %d bytes (média: %.1f bytes/arquivo)\n", r.FragInternaTotal, r.FragInternaMedia)
	fmt.Printf("espaço em disco para localização: %d bytes\n", r.DiscoLocalizacao)
	fmt.Printf("memória para localização: %d bytes\n", r.MemoriaLocalizacao)
	fmt.Printf("espalhamento: média %.2f trechos/arquivo (máx: %d, fragmentados: %d/%d = %.1f%%)\n",
		r.EspalhamentoMedia, r.EspalhamentoMax, r.ArquivosFragment, r.ArquivosExistentes, r.ArquivosFragmentPct)
	fmt.Printf("leituras por acesso aleatório: média %.2f leituras/acesso (%d leituras em %d acessos)\n",
		r.LeiturasMedia, r.TotalLeiturasDisco, r.AcessosLeitura)
	fmt.Printf("blocos movidos pela compactação: %d\n", r.BlocosMovidos)
}

func ImprimirCabecalhoCSV() {
	fmt.Println("metodo,blocos,tam_bloco,tam_ponteiro,politica,compactacao,diretos,arquivos,tam_min,tam_max,distribuicao,prob_remocao,semente," +
		"blocos_ocupados,ocupacao_pct,falhas_espaco,falhas_fragmentacao,falhas_limite_inode," +
		"buracos_qtd,buraco_maior,frag_interna_bytes,frag_interna_media," +
		"disco_localizacao_bytes,memoria_localizacao_bytes," +
		"arquivos_existentes,espalhamento_media,espalhamento_max,arquivos_fragmentados,arquivos_fragmentados_pct," +
		"acessos_leitura,total_leituras_disco,leituras_media,blocos_movidos," +
		"diretorio,tam_entrada,falhas_diretorio")
}

func ImprimirLinhaCSV(m Mecanismo) {
	cfg := m.Config()
	r := ColetarMetricas(m)
	comp := "nao"
	if cfg.Compactacao {
		comp = "sim"
	}
	fmt.Printf("%s,%d,%d,%d,%s,%s,%d,%d,%d,%d,%s,%.4f,%d,"+
		"%d,%.4f,%d,%d,%d,"+
		"%d,%d,%d,%.4f,"+
		"%d,%d,"+
		"%d,%.4f,%d,%d,%.4f,"+
		"%d,%d,%.4f,%d,"+
		"%s,%d,%d\n",
		m.Nome(), cfg.Blocos, cfg.TamBloco, cfg.TamPonteiro, cfg.Politica, comp, cfg.Diretos,
		cfg.Arquivos, cfg.TamMin, cfg.TamMax, cfg.Distribuicao, cfg.ProbRemocao, cfg.Semente,
		r.BlocosOcupados, r.OcupacaoPct, r.FalhasEspaco, r.FalhasFragmentacao, r.FalhasLimiteInode,
		r.BuracosQtd, r.BuracoMaior, r.FragInternaTotal, r.FragInternaMedia,
		r.DiscoLocalizacao, r.MemoriaLocalizacao,
		r.ArquivosExistentes, r.EspalhamentoMedia, r.EspalhamentoMax, r.ArquivosFragment, r.ArquivosFragmentPct,
		r.AcessosLeitura, r.TotalLeiturasDisco, r.LeiturasMedia, r.BlocosMovidos,
		cfg.Diretorio, cfg.TamEntrada, r.FalhasDiretorio)
}
