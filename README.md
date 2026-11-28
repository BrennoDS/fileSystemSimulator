# Simulador de disco (Trabalho 3 – Sistemas Operacionais)

Simulador de partição única comparando os quatro mecanismos de alocação de arquivos da Seção 4.3 de Tanenbaum & Bos (*Sistemas Operacionais Modernos*): **Contígua** (`first`/`best`/`worst` + compactação opcional), **Lista Encadeada**, **FAT** e **I-nodes** ($D$ diretos + indireto simples + indireto duplo).

## Como rodar

```bash
go test -v ./...                  # executa toda a suíte de testes (incluindo Seção 5)
go build -o simulador .           # compila o executável
./simulador setup_exemplo.txt     # executa um arquivo de setup no formato padrão
./simulador -csv setup.txt        # exporta as métricas em CSV (útil para experimentos/gráficos)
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
| `contigua_test.go` | Teste base da Seção 5 (contígua sem compactação)                          |
| `simulador_test.go`| Testes das 5 colunas da Seção 5, indireto duplo, métricas e setup         |

## Decisões de projeto adotadas

- **Blocos livres:** mapa de bits (`[]bool`), compartilhado pelos quatro mecanismos.
- **Arquivos de tamanho `<= 0`:** rejeitados como comando inválido, sem alterar o disco.
- **Limite do i-node:** arquivos que excedem $D + (B/p) + (B/p)^2$ blocos de dados falham atomicamente com motivo `LimiteInode`.
- **Leituras por acesso aleatório:** durante a carga automática, cada passo executa 1 leitura aleatória em um arquivo existente e offset sorteados de forma determinística a partir da `semente` (além de contabilizar comandos `ler` manuais).
- **Memória para localização:** FAT inteira (`blocos * tam_ponteiro`) e i-nodes de todos os arquivos existentes (`qtd_arquivos * 4 * (D + 3)` bytes).

## Uso de IA

Ferramentas de IA foram utilizadas como apoio na **pesquisa** de conceitos/trade-offs da especificação e na **codificação** e criação de testes do simulador. Todas as decisões de projeto e cada parte da implementação foram revisadas e compreendidas pela equipe.
