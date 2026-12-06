// Arquivo disco.go contém a implementação da estrutura de dados que simula o disco do sistema de arquivos.
package main

import "strings"

// Bloco diz de quem é um bloco do disco (usado para desenhar o mapa).
type Bloco struct {
	Dono     string // "" = livre
	Indireto bool   // true = bloco indireto de i-node (aparece em minúscula)
}

// Disco simula a partição: blocos + mapa de bits de blocos livres.
type Disco struct {
	TamBloco int
	Blocos   []Bloco
	livre    []bool // mapa de bits: livre[i] == true => bloco i está livre
}

func NovoDisco(n, tamBloco int) *Disco {
	d := &Disco{TamBloco: tamBloco, Blocos: make([]Bloco, n), livre: make([]bool, n)}
	for i := range d.livre {
		d.livre[i] = true
	}
	return d
}

func (d *Disco) Ocupar(i int, dono string, indireto bool) {
	d.livre[i] = false
	d.Blocos[i] = Bloco{Dono: dono, Indireto: indireto}
}

func (d *Disco) Liberar(i int) {
	d.livre[i] = true
	d.Blocos[i] = Bloco{}
}

// PrimeiroLivre devolve o livre de menor número (regra 1 da Seção 3), ou -1.
func (d *Disco) PrimeiroLivre() int {
	for i, l := range d.livre {
		if l {
			return i
		}
	}
	return -1
}

func (d *Disco) QtdLivres() int {
	n := 0
	for _, l := range d.livre {
		if l {
			n++
		}
	}
	return n
}

// Buraco é um trecho livre contíguo.
type Buraco struct{ Inicio, Tam int }

// ListaBuracos devolve os buracos em ordem de endereço.
func (d *Disco) ListaBuracos() []Buraco {
	var bs []Buraco
	i := 0
	for i < len(d.livre) {
		if !d.livre[i] {
			i++
			continue
		}
		j := i
		for j < len(d.livre) && d.livre[j] {
			j++
		}
		bs = append(bs, Buraco{Inicio: i, Tam: j - i})
		i = j
	}
	return bs
}

// Buracos devolve quantos buracos existem e o tamanho do maior.
func (d *Disco) Buracos() (qtd, maior int) {
	for _, b := range d.ListaBuracos() {
		qtd++
		if b.Tam > maior {
			maior = b.Tam
		}
	}
	return
}

// Mapa desenha o disco em uma linha (formato da Seção 4).
func (d *Disco) Mapa() string {
	var sb strings.Builder
	sb.Grow(len(d.Blocos))
	for i, b := range d.Blocos {
		switch {
		case d.livre[i]:
			sb.WriteByte('.')
		case b.Dono == "":
			sb.WriteByte('?')
		case b.Indireto:
			sb.WriteString(strings.ToLower(letraDoDono(b.Dono)))
		default:
			sb.WriteString(strings.ToUpper(letraDoDono(b.Dono)))
		}
	}
	return sb.String()
}

// letraDoDono devolve a letra que representa o dono no mapa: a primeira letra do
// nome do arquivo (sem o caminho) ou '#' para um diretório (nome terminado em "/").
func letraDoDono(dono string) string {
	if strings.HasSuffix(dono, "/") {
		return "#"
	}
	if i := strings.LastIndex(dono, "/"); i >= 0 && i+1 < len(dono) {
		return dono[i+1 : i+2]
	}
	return dono[:1]
}
