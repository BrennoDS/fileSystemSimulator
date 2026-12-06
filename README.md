# Simulador de disco (Trabalho 3 – Sistemas Operacionais)

Simulador de partição única comparando os quatro mecanismos de alocação de arquivos da Seção 4.3 de Tanenbaum & Bos (*Sistemas Operacionais Modernos*): **Contígua** (`first`/`best`/`worst` + compactação opcional), **Lista Encadeada**, **FAT** e **I-nodes** ($D$ diretos + indireto simples + indireto duplo).

## Como rodar

```bash
go test -v ./...                         # executa toda a suíte de testes (incluindo Seção 5)
go build -o simulador .                  # compila o executável
./simulador setup_exemplo_sem_dir.txt    # executa o setup sem diretórios
./simulador setup_exemplo_com_dir_raiz.txt # executa o setup com diretório raiz
./simulador setup_arvore.txt             # executa o setup com diretórios em árvore
./simulador -csv setup.txt               # exporta métricas em CSV (útil para experimentos/gráficos)
```

## Onde está cada parte

| Arquivo            | O que faz                                                                 |
|--------------------|---------------------------------------------------------------------------|
| `config.go`        | Leitura e validação do arquivo de setup (Seção 4, CRLF/LF)                |
| `disco.go`         | Simulação dos blocos, mapa de bits de blocos livres, buracos e `Mapa()`   |
| `mecanismo.go`     | Interface `Mecanismo`, falhas, contadores e utilitários comuns            |
| `contigua.go`      | Alocação contígua (`first`, `best`, `worst`) e compactação                |
| `encadeada.go`     | Lista encadeada com ponteiro dentro do bloco ($B - p$ bytes úteis)        |
| `fat.go`           | Tabela FAT mantida em memória ($B$ bytes úteis)                           |
| `inode.go`         | I-nodes com $D$ diretos, indireto simples e indireto duplo                |
| `gerador.go`       | Carga automática reproduzível por semente (com 1 leitura aleatória/passo) |
| `metricas.go`      | Coleta das 9 métricas obrigatórias (`estat`) e exportação `-csv`          |
| `main.go`          | CLI, execução de comandos manuais, carga automática e flag `-csv`         |
| `arvore.go`        | Extensão de diretórios em árvore (`mkdir`), por cima de qualquer mecanismo |
| `arvore_test.go`   | Testes de `mkdir`, caminhos, capacidade por diretório e métricas           |
| `diretorio_test.go` | Testes da extensão de diretório (bloco 0, diretório cheio, compactação)     |
| `contigua_test.go` | Teste base da Seção 5 (contígua sem compactação)                          |
| `simulador_test.go`| Testes das 5 colunas da Seção 5, indireto duplo, métricas e setup         |

## Decisões de projeto adotadas

- **Blocos livres:** mapa de bits (`[]bool`), compartilhado pelos quatro mecanismos.
- **Arquivos de tamanho `<= 0`:** rejeitados como comando inválido, sem alterar o disco.
- **Limite do i-node:** arquivos que excedem $D + (B/p) + (B/p)^2$ blocos de dados falham atomicamente com motivo `LimiteInode`.
- **Leituras por acesso aleatório:** durante a carga automática, cada passo executa 1 leitura aleatória em um arquivo existente e offset sorteados de forma determinística a partir da `semente` (além de contabilizar comandos `ler` manuais).
- **Extensão de diretório (opcional, `diretorio=raiz`):** o bloco 0 guarda o diretório e aparece como `#` no mapa. Cada entrada ocupa `tam_entrada` bytes (padrão 32), então cabem `tam_bloco / tam_entrada` arquivos; o seguinte falha atomicamente com motivo `DiretorioCheio`. O bloco do diretório conta como espaço em disco gasto para localizar arquivos, e a compactação da contígua não o move. Com `diretorio=nao` (padrão), os arquivos continuam começando no bloco 0.
- **Diretórios em árvore (opcional, `diretorio=arvore`):** além do bloco 0 como raiz, o comando `mkdir <caminho>` cria subdiretórios (o pai precisa existir; não há `rmdir`) e `criar`, `remover` e `ler` aceitam caminhos como `docs/img/foto`. Cada subdiretório é um arquivo de 1 bloco alocado pelo próprio mecanismo e aparece como `#` no mapa; cada diretório comporta `tam_bloco / tam_entrada` entradas. A raiz fica em memória (ler na raiz não custa leitura extra) e cada nível do caminho soma 1 leitura. Nas métricas, os diretórios saem da contagem de arquivos e da fragmentação interna, e entram em espaço em disco para localização; a memória dos i-nodes continua contando o i-node de cada diretório. A carga automática cria arquivos só na raiz.
- **Memória para localização:** FAT inteira (`blocos * tam_ponteiro`) e i-nodes de todos os arquivos/diretórios existentes (`4 * (D + 3)` bytes por i-node); com diretório em disco, a raiz também conta.

## Uso de IA

Ferramentas de IA foram utilizadas como apoio na **pesquisa** de conceitos/trade-offs da especificação e na **codificação** e criação de testes do simulador. Todas as decisões de projeto e cada parte da implementação foram revisadas e compreendidas pela equipe.
