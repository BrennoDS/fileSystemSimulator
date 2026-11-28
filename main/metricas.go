package main

import "fmt"

// ImprimirEstat mostra as métricas. Hoje só tem as que dependem do disco e
// dos contadores; as demais obrigatórias estão listadas como TODO.
func ImprimirEstat(m Mecanismo) {
	d := m.Disco()
	c := m.Contadores()
	total := len(d.Blocos)
	livres := d.QtdLivres()
	qtd, maior := d.Buracos()

	fmt.Printf("ocupação: %d/%d blocos (%.1f%%)\n", total-livres, total, 100*float64(total-livres)/float64(total))
	fmt.Printf("falhas de criação: %d por falta de espaço, %d por fragmentação externa\n", c.FalhasEspaco, c.FalhasFragmentacao)
	fmt.Printf("buracos: %d (maior: %d blocos)\n", qtd, maior)
	fmt.Printf("blocos movidos pela compactação: %d\n", c.BlocosMovidos)
	// TODO: fragmentação interna
	// TODO: espaço em disco gasto para localizar blocos (ponteiros / indiretos)
	// TODO: memória gasta (FAT inteira ou 4*(D+3) bytes por i-node)
	// TODO: espalhamento (trechos separados por arquivo)
	// TODO: leituras por acesso aleatório
}
