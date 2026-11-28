# Simulador de disco (Trabalho 3 – Sistemas Operacionais)

## Como rodar
    go test ./...                      # roda o teste do caso da Seção 5 (contígua)
    go build -o simulador .
    ./simulador setup_exemplo.txt

## Onde está cada parte
| Arquivo        | O que tem                                              |
|----------------|--------------------------------------------------------|
| config.go      | leitura do setup (Seção 4)                             |
| disco.go       | blocos, mapa de bits, buracos, `Mapa()`                |
| mecanismo.go   | interface `Mecanismo`, falhas, contadores              |
| contigua.go    | contígua (first/best/worst); compactação é TODO        |
| encadeada.go   | TODO                                                   |
| fat.go         | TODO                                                   |
| inode.go       | TODO                                                   |
| gerador.go     | carga automática reproduzível por semente              |
| metricas.go    | `estat` (várias métricas ainda TODO)                   |

## Uso de IA
<!-- Obrigatório pelo enunciado: declarem aqui como a IA foi usada (e no último slide). -->
