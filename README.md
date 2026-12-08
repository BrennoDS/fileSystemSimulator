# Simulador de disco (Trabalho 3 – Sistemas Operacionais)

Simulador de partição única desenvolvido em Go para comparar os quatro mecanismos de alocação de arquivos da Seção 4.3 de Tanenbaum & Bos (*Sistemas Operacionais Modernos*): **Contígua** (`first`/`best`/`worst`, com compactação opcional), **Lista Encadeada**, **FAT** e **I-nodes** ($D$ diretos + indireto simples + indireto duplo).

O projeto permite executar operações manuais, gerar cargas de trabalho reproduzíveis, coletar métricas em CSV e realizar experimentos automatizados com gráficos comparativos. O disco é simulado em memória: não há armazenamento persistente nem medição de latência de dispositivos reais.

## 1. Pré-requisitos

- Go 1.21 ou superior (conforme `go.mod`).
- Python 3, com Pandas e Matplotlib, apenas para experimentação e geração de gráficos.
- Terminal aberto na raiz do projeto, onde está o `go.mod`.

### Windows (PowerShell)

Verifique as instalações e instale as dependências Python:

```powershell
go version
python --version
python -m pip install pandas matplotlib
```

### Linux (Ubuntu, Debian, Linux Mint e derivados)

Caso ainda não tenha Go e Python instalados, utilize o gerenciador de pacotes da distribuição:

```bash
sudo apt update
sudo apt install golang-go python3 python3-pip python3-venv
```

Em outras distribuições, instale os pacotes equivalentes pelo gerenciador local. Verifique as versões:

```bash
go version
python3 --version
```

O projeto exige Go 1.21 ou superior. Se o pacote da distribuição fornecer uma versão inferior, instale uma versão compatível seguindo as instruções oficiais em <https://go.dev/doc/install>.

Na raiz do projeto, crie um ambiente virtual para instalar as dependências Python sem interferir nos pacotes do sistema:

```bash
python3 -m venv .venv
source .venv/bin/activate
python3 -m pip install pandas matplotlib
```

O ambiente virtual evita erros como `externally-managed-environment` ao instalar pacotes no Linux. Sempre que abrir um novo terminal para executar os scripts Python, reative-o com `source .venv/bin/activate`. O simulador Go não precisa desse ambiente para funcionar.

No macOS, após instalar Go e Python 3, utilize os mesmos comandos de criação e ativação do ambiente virtual (sem os comandos `apt`).

## 2. Como rodar o simulador

### Windows (PowerShell)

```powershell
# Executar a suíte de testes automatizados
go test -v ./...

# Compilar o simulador
go build -o simulador.exe .

# Executar exemplos com diretórios
.\simulador.exe setup_exemplo_com_dir_raiz.txt
.\simulador.exe setup_diretorio.txt
.\simulador.exe setup_arvore.txt

# Executar um setup personalizado (deve existir na pasta)
.\simulador.exe setup.txt
```

Também é possível executar sem compilar previamente:

```powershell
go run . setup.txt
```

### Linux / macOS

Abra um terminal na pasta do projeto (`cd /caminho/do/projeto`, substituindo pelo caminho real). Execute:

```bash
# Executar a suíte de testes automatizados
go test -v ./...

# Compilar o simulador
go build -o simulador .

# Executar exemplos com diretórios
./simulador setup_exemplo_com_dir_raiz.txt
./simulador setup_diretorio.txt
./simulador setup_arvore.txt

# Executar um setup personalizado (deve existir na pasta)
./simulador setup.txt
```

Também é possível executar sem compilar previamente:

```bash
go run . setup.txt
```

Se o arquivo executável já existir, mas o terminal retornar `Permission denied`, confira as permissões e, se necessário, execute `chmod +x simulador`. No Linux, utilize o binário `simulador` compilado localmente, não o `simulador.exe` do Windows.

Não é necessário recompilar o programa ao modificar apenas um arquivo de setup. Se o professor fornecer um setup surpresa, execute o mesmo comando substituindo `setup.txt` pelo nome ou caminho do arquivo recebido.

## 3. Arquivo de setup

O setup é um arquivo de texto com parâmetros no formato `chave=valor`. Os comandos manuais, quando presentes, ficam após o separador `---`. Comentários iniciados por `#` e linhas em branco são ignorados.

### Exemplo sem diretórios

Salve o conteúdo abaixo como `setup.txt` (ou `setup_exemplo_sem_dir.txt`):

```ini
metodo=todos
blocos=64
tam_bloco=512
tam_ponteiro=4
politica=first
compactacao=nao
diretos=4
arquivos=100
tam_min=512
tam_max=4096
distribuicao=pequenos
prob_remocao=0.4
semente=42
diretorio=nao
tam_entrada=32
---
criar A 1500
criar B 3000
criar C 2048
criar D 2500
remover B
remover D
criar E 4096
criar F 1800
ler E 0
ler E 3500
ler F 1200
mapa
estat
```

| Parâmetro | Descrição |
|---|---|
| `metodo` | `contigua`, `encadeada`, `fat`, `inode` ou `todos` |
| `blocos` | Quantidade total de blocos do disco |
| `tam_bloco` | Tamanho do bloco em bytes |
| `tam_ponteiro` | Tamanho do ponteiro em bytes |
| `politica` | `first`, `best` ou `worst` (contígua) |
| `compactacao` | `sim` ou `nao` (contígua) |
| `diretos` | Quantidade de endereços diretos do i-node |
| `arquivos` | Número de passos da carga automática; `0` desabilita a carga |
| `tam_min`, `tam_max` | Intervalo inclusivo de tamanhos dos arquivos em bytes |
| `distribuicao` | `uniforme` ou `pequenos` |
| `prob_remocao` | Probabilidade de remoção por passo, entre 0 e 1 |
| `semente` | Semente do gerador pseudoaleatório |
| `diretorio` | `nao`, `raiz` ou `arvore` |
| `tam_entrada` | Tamanho de uma entrada de diretório em bytes (padrão: 32) |

Comandos disponíveis:

| Comando | Operação |
|---|---|
| `criar A 1500` | Cria o arquivo A com 1500 bytes |
| `remover A` | Remove o arquivo A e libera seus blocos |
| `ler A 500` | Localiza o bloco correspondente ao offset de 500 bytes |
| `mkdir docs` | Cria um subdiretório (modo `arvore`) |
| `mapa` | Exibe a ocupação do disco |
| `estat` | Exibe as métricas do estado atual |
| `linha` | Imprime uma linha em branco |

Com `metodo=todos`, cada mecanismo utiliza um disco independente. Se `arquivos>0`, após os comandos manuais inicia-se uma carga automática em um novo disco, sem reaproveitar o estado dos comandos manuais.

## 4. Exportar CSV e gerar gráficos de um setup

O modo `-csv` exporta uma linha de métricas por mecanismo executado, além do cabeçalho. Quando existe carga automática, o CSV representa apenas o resultado final dessa carga; quando `arquivos=0`, representa o estado final após os comandos manuais.

### Windows (PowerShell)

```powershell
cmd /c ".\simulador.exe -csv setup.txt > resultado.csv"
python graficos.py resultado.csv -o figuras
```

O redirecionamento pelo `cmd /c` evita problemas de codificação do CSV em versões antigas do PowerShell.

### Linux / macOS

```bash
# Ativar o ambiente Python criado na seção 1
source .venv/bin/activate

./simulador -csv setup.txt > resultado.csv
python3 graficos.py resultado.csv -o figuras
```

O `graficos.py` também aceita vários CSVs, filtros e um parâmetro para o eixo X:

```bash
python3 graficos.py resultado1.csv resultado2.csv --x prob_remocao --filtro tam_bloco=512 -o figuras_remocao
```

No Windows, substitua `python3` por `python`. Nesse exemplo, os arquivos CSV devem existir e conter valores distintos de `prob_remocao`. O script gera gráficos de barras e, quando o parâmetro informado em `--x` varia, gráficos de linha. Utilize filtros para não misturar configurações distintas nas médias das barras.

## 5. Experimentação automática do relatório final

O script `experimentar_fs.py` automatiza a geração dos setups, a execução do simulador, a coleta de métricas, o cálculo de médias e desvios padrão e a geração dos gráficos. Ele não modifica os arquivos Go e não depende de executar `graficos.py` separadamente.

### Executar a bateria completa

**Windows (PowerShell):**

```powershell
go build -o simulador.exe .
python -m pip install pandas matplotlib
python experimentar_fs.py
```

**Linux / macOS:**

Execute na raiz do projeto, após criar o ambiente virtual da seção 1:

```bash
# Ativar o ambiente Python
source .venv/bin/activate

# Compilar o simulador para o sistema atual
go build -o simulador .

# Executar todos os experimentos e gerar os gráficos
python3 experimentar_fs.py
```

Não é necessário executar os setups manualmente nem chamar `graficos.py` depois. Para conferir os resultados no Linux:

```bash
ls resultados_fs
ls resultados_fs/figuras
```

Para abrir a pasta de gráficos no gerenciador de arquivos de uma sessão gráfica Linux:

```bash
xdg-open resultados_fs/figuras
```

Para compactar os resultados para envio, utilize (requer o utilitário `zip`):

```bash
zip -r resultados_fs.zip resultados_fs/
```

O script utiliza, por padrão, `simulador.exe` no Windows e `simulador` nos demais sistemas. O executável precisa estar compilado antes da execução.

Para escolher outro caminho para o binário ou outra pasta de saída:

```powershell
python experimentar_fs.py --exe .\simulador.exe --saida resultados_fs_2
```

```bash
python3 experimentar_fs.py --exe ./simulador --saida resultados_fs_2
```

**Importante:** a pasta de saída deve estar vazia ou não existir. Para repetir os experimentos preservando os dados anteriores, utilize `--saida` com outro nome.

### Configurações experimentais

Cada configuração automática utiliza cinco sementes (42, 43, 44, 45 e 46). São 110 execuções automáticas distintas do binário (reaproveitando setups idênticos entre grupos) e cinco testes manuais determinísticos.

| Grupo | Configurações e finalidade |
|---|---|
| Comparação geral | Quatro mecanismos; 64 blocos de 512 B, ponteiros de 4 B, 100 passos, distribuição `pequenos`, remoção de 40%, First Fit sem compactação e $D=4$ |
| Políticas | Contígua: First, Best e Worst Fit, remoções de 0%, 40% e 70%, sem compactação |
| Compactação | Três políticas, com e sem compactação, remoção de 40% |
| Evolução | First Fit sem compactação, remoção de 40%, prefixos de 25, 50, 75 e 100 passos |
| Tamanho dos blocos | 256, 512 e 1024 B; capacidade fixa de 128 KiB, 20 criações e nenhuma remoção |
| Memória | 64 blocos/10 arquivos, 256 blocos/10 arquivos e 64 blocos/40 arquivos; arquivos de 128 a 256 B, sem remoções |
| Testes manuais | Fragmentação com/sem compactação, indireto duplo e limite do i-node, diretório raiz e diretórios em árvore |

Os gráficos de evolução são obtidos por execuções independentes de prefixos da mesma carga, sem modificar o simulador. A bateria atual não realiza uma variação automática isolada de $D$; o teste manual de indireção utiliza $D=2$.

### Resultados gerados

```text
resultados_fs/
├── setups/                    # setups automáticos utilizados
├── csv_individuais/           # saídas originais de cada execução
├── manuais/                   # setups e saídas dos testes manuais
├── figuras/                   # 27 gráficos PNG
├── comparacao.csv
├── politicas.csv
├── compactacao.csv
├── evolucao.csv
├── blocos.csv
├── memoria.csv
├── *_resumo.csv               # média, desvio padrão e contagem por configuração
├── comparacao_politicas.csv
├── quadro_comparativo.csv
├── manifesto.csv              # relação entre grupos, setups e parâmetros
└── LEIA_RESULTADOS.txt
```

O quadro comparativo indica os melhores resultados médios quando existe um critério objetivo; não representa um teste de significância estatística. As barras de erro dos gráficos representam o desvio padrão amostral das sementes.

Para reproduzir uma execução específica, consulte o `manifesto.csv` e execute o setup correspondente. Exemplo:

```powershell
.\simulador.exe .\resultados_fs\setups\exp_001_comparacao_s42.txt
```

```bash
./simulador resultados_fs/setups/exp_001_comparacao_s42.txt
```

### Execução rápida no Linux

Com Go 1.21+ e Python 3 instalados, execute na raiz do projeto:

```bash
python3 -m venv .venv
source .venv/bin/activate
python3 -m pip install pandas matplotlib
go test -v ./...
go build -o simulador .
./simulador setup_exemplo_com_dir_raiz.txt
python3 experimentar_fs.py
```

O exemplo com diretório raiz já está incluído no projeto; para um teste sem diretórios, salve o exemplo da seção 3 como `setup.txt` e execute `./simulador setup.txt`. A última linha gera os setups, os CSVs e os gráficos da bateria experimental.

## 6. Onde está cada parte

| Arquivo | O que faz |
|---|---|
| `config.go` | Leitura e validação do setup (Seção 4, CRLF/LF) |
| `disco.go` | Simulação dos blocos, mapa de blocos livres, buracos e `Mapa()` |
| `mecanismo.go` | Interface `Mecanismo`, falhas, contadores e utilitários comuns |
| `contigua.go` | Alocação contígua (`first`, `best`, `worst`) e compactação |
| `encadeada.go` | Lista encadeada com ponteiro no bloco simulado ($B-p$ bytes úteis) |
| `fat.go` | Tabela FAT mantida em memória ($B$ bytes úteis) |
| `inode.go` | I-nodes com $D$ diretos, indireto simples e indireto duplo |
| `gerador.go` | Carga automática reproduzível por semente |
| `metricas.go` | Coleta das nove métricas obrigatórias (`estat`) e exportação `-csv` |
| `main.go` | CLI, execução dos comandos, carga automática e flag `-csv` |
| `arvore.go` | Extensão de diretórios em árvore sobre qualquer mecanismo |
| `arvore_test.go` | Testes de `mkdir`, caminhos, capacidade por diretório e métricas |
| `diretorio_test.go` | Testes de diretório raiz, capacidade e compactação |
| `contigua_test.go` | Teste base da Seção 5 (contígua sem compactação) |
| `simulador_test.go` | Testes das cinco colunas da Seção 5, indireto duplo, métricas e setup |
| `graficos.py` | Geração de gráficos a partir de CSVs exportados pelo simulador |
| `experimentar_fs.py` | Automação da bateria experimental, estatísticas, quadros e gráficos |

## 7. Decisões de projeto adotadas

- **Blocos livres:** mapa lógico de bits (`[]bool`), com a mesma representação nos quatro mecanismos, cada um mantendo seu próprio disco.
- **Arquivos de tamanho `<= 0`:** rejeitados sem alterar o disco.
- **Limite do i-node:** com $R=\lfloor B/p\rfloor$, arquivos que excedem $D+R+R^2$ blocos de dados falham atomicamente com motivo `LimiteInode`.
- **Carga automática:** cada passo tenta criar um arquivo, realiza uma leitura aleatória se houver arquivo existente e pode remover um arquivo. Os cinco sorteios de cada passo são gerados antecipadamente com a semente. Os nomes são ordenados para assegurar a reprodutibilidade. Falhas diferentes podem resultar em conjuntos de arquivos e alvos efetivos diferentes entre mecanismos.
- **Diretório raiz (`diretorio=raiz`):** o bloco 0 representa o diretório e aparece como `#`. Cada entrada ocupa `tam_entrada` bytes, então cabem `tam_bloco / tam_entrada` entradas; a próxima criação falha com `DiretorioCheio` se não houver vaga. O bloco conta como localização em disco e não é movido pela compactação. Com `diretorio=nao` (padrão), não há essa reserva.
- **Diretórios em árvore (`diretorio=arvore`):** `mkdir <caminho>` cria subdiretórios cujo pai deve existir (não há `rmdir`). `criar`, `remover` e `ler` aceitam caminhos como `docs/img/foto`. Cada subdiretório é representado por um arquivo especial que necessita de um bloco de dados, alocado pelo próprio mecanismo, e pode exigir indireção conforme a configuração do i-node. Cada diretório comporta `tam_bloco / tam_entrada` entradas. A raiz é considerada disponível em memória, e cada nível adicional do caminho soma uma leitura. Diretórios não entram na contagem de arquivos comuns nem em sua fragmentação interna; seu custo entra na localização em disco. A memória dos i-nodes inclui os i-nodes dos diretórios. A carga automática cria arquivos na raiz.
- **Memória para localização:** a FAT contabiliza `blocos * tam_ponteiro`; os i-nodes contabilizam `4 * (D + 3)` bytes por arquivo/diretório existente, incluindo a raiz quando habilitada. São custos teóricos do modelo, não o consumo real de RAM do programa. Não há distinção entre arquivos abertos e fechados.
- **Ponteiros e blocos indiretos:** os endereços são representados por estruturas Go em memória; o simulador desconta o espaço dos ponteiros da encadeada e reserva blocos para os indiretos do i-node. As leituras também são contabilizadas conforme o modelo de cada mecanismo.

## 8. Uso de IA

Ferramentas de IA foram utilizadas como apoio na pesquisa de conceitos e trade-offs da especificação, na codificação, na criação de testes, no planejamento e automatização dos experimentos, na análise dos resultados e na elaboração do relatório. Todas as decisões de projeto e cada parte da implementação foram revisadas e compreendidas pela equipe.
