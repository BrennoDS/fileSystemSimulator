#!/usr/bin/env python3
"""Lê a saída CSV do simulador e gera os gráficos do relatório.

Como usar
---------
1. Gere o CSV (um ou vários, um por semente/configuração):
       ./simulador -csv setup1.txt  > saida.csv
       ./simulador -csv setup2.txt >> saida.csv      # pode juntar vários
2. Rode:
       python graficos.py saida.csv                      # barras por mecanismo
       python graficos.py saida.csv --x prob_remocao     # linhas variando um parâmetro
       python graficos.py saida.csv --filtro tam_bloco=512 -o figuras

Dependências:  pip install pandas matplotlib
"""
import argparse
import io
import sys
from pathlib import Path

import matplotlib

matplotlib.use("Agg")  # salva em arquivo, sem abrir janela
import matplotlib.pyplot as plt
import pandas as pd

# (nome do arquivo, título, eixo y, [(coluna do CSV, legenda), ...])
GRAFICOS = [
    ("ocupacao", "Ocupação final do disco", "% dos blocos",
     [("ocupacao_pct", "ocupação")]),
    ("falhas", "Falhas de criação por tipo", "nº de falhas",
     [("falhas_espaco", "falta de espaço"),
      ("falhas_fragmentacao", "fragmentação externa"),
      ("falhas_limite_inode", "limite do i-node"),
      ("falhas_diretorio", "diretório cheio")]),
    ("buracos", "Buracos livres", "blocos / quantidade",
     [("buracos_qtd", "nº de buracos"), ("buraco_maior", "maior buraco (blocos)")]),
    ("frag_interna", "Fragmentação interna", "bytes por arquivo (média)",
     [("frag_interna_media", "fragmentação interna")]),
    ("localizacao", "Custo para localizar os blocos", "bytes",
     [("disco_localizacao_bytes", "em disco"),
      ("memoria_localizacao_bytes", "em memória")]),
    ("espalhamento", "Espalhamento dos arquivos", "trechos por arquivo (média)",
     [("espalhamento_media", "espalhamento")]),
    ("leituras", "Leituras por acesso aleatório", "leituras de disco (média)",
     [("leituras_media", "leituras")]),
    ("blocos_movidos", "Blocos movidos pela compactação", "blocos",
     [("blocos_movidos", "blocos movidos")]),
]


# --------------------------------------------------------------------------
# Leitura
# --------------------------------------------------------------------------
def ler_csv(caminhos):
    """Junta vários CSVs. Cada execução do simulador imprime o cabeçalho de
    novo, então ignoramos cabeçalhos repetidos e linhas em branco."""
    cabecalho, linhas = None, []
    for caminho in caminhos:
        with open(caminho, encoding="utf-8") as f:
            for linha in f:
                linha = linha.strip()
                if not linha:
                    continue
                if linha.startswith("metodo,"):
                    cabecalho = cabecalho or linha
                    continue
                linhas.append(linha)
    if cabecalho is None or not linhas:
        sys.exit("erro: nenhuma linha de dados encontrada")
    return pd.read_csv(io.StringIO("\n".join([cabecalho] + linhas)))


def adicionar_rotulo(df):
    """A contígua tem 6 variantes (3 políticas x compactação); as outras, 1."""
    def rotulo(linha):
        if linha["metodo"] == "contigua":
            comp = "comp." if linha["compactacao"] == "sim" else "sem comp."
            return f"contígua {linha['politica']} ({comp})"
        return linha["metodo"]

    df["rotulo"] = df.apply(rotulo, axis=1)
    return df


def aplicar_filtros(df, filtros):
    for filtro in filtros or []:
        coluna, _, valor = filtro.partition("=")
        if coluna not in df.columns:
            sys.exit(f"erro: coluna desconhecida no filtro: {coluna}")
        df = df[df[coluna].astype(str) == valor]
    if df.empty:
        sys.exit("erro: os filtros removeram todas as linhas")
    return df


# --------------------------------------------------------------------------
# Gráficos
# --------------------------------------------------------------------------
def barras(df, nome, titulo, ylabel, colunas, pasta):
    """Barras agrupadas por mecanismo; altura = média das sementes, barra de
    erro = desvio padrão (0 se só houver uma execução)."""
    rotulos = list(dict.fromkeys(df["rotulo"]))  # mantém a ordem de aparição
    n = len(colunas)
    largura = 0.8 / n
    fig, ax = plt.subplots(figsize=(10, 5))
    for i, (coluna, legenda) in enumerate(colunas):
        g = df.groupby("rotulo", sort=False)[coluna].agg(["mean", "std"]).fillna(0)
        pos = [x + i * largura for x in range(len(rotulos))]
        ax.bar(pos, [g.loc[r, "mean"] for r in rotulos], largura,
               yerr=[g.loc[r, "std"] for r in rotulos], capsize=3, label=legenda)
    ax.set_xticks([x + largura * (n - 1) / 2 for x in range(len(rotulos))])
    ax.set_xticklabels(rotulos, rotation=20, ha="right")
    ax.set_title(titulo)
    ax.set_ylabel(ylabel)
    if n > 1:
        ax.legend()
    ax.grid(axis="y", alpha=0.3)
    fig.tight_layout()
    fig.savefig(pasta / f"{nome}.png", dpi=150)
    plt.close(fig)


def linhas(df, x, nome, titulo, ylabel, coluna, pasta):
    """Uma linha por mecanismo, variando o parâmetro x (ex.: prob_remocao)."""
    fig, ax = plt.subplots(figsize=(8, 5))
    for rotulo, sub in df.groupby("rotulo", sort=False):
        g = sub.groupby(x)[coluna].agg(["mean", "std"]).fillna(0).sort_index()
        ax.errorbar(g.index, g["mean"], yerr=g["std"], marker="o", capsize=3, label=rotulo)
    ax.set_title(f"{titulo} × {x}")
    ax.set_xlabel(x)
    ax.set_ylabel(ylabel)
    ax.legend(fontsize=8)
    ax.grid(alpha=0.3)
    fig.tight_layout()
    fig.savefig(pasta / f"{nome}_vs_{x}.png", dpi=150)
    plt.close(fig)


def resumo_no_terminal(df):
    colunas = [c for _, _, _, cols in GRAFICOS for c, _ in cols]
    tabela = df.groupby("rotulo", sort=False)[colunas].mean().round(2)
    print("\nMédias por mecanismo (todas as linhas do CSV):\n")
    print(tabela.T.to_string())


# --------------------------------------------------------------------------
def main():
    ap = argparse.ArgumentParser(description="Gráficos a partir do CSV do simulador")
    ap.add_argument("csv", nargs="+", help="um ou mais arquivos CSV")
    ap.add_argument("-o", "--saida", default="figuras", help="pasta de saída (padrão: figuras)")
    ap.add_argument("--x", help="parâmetro a variar nas linhas (ex.: prob_remocao, tam_bloco)")
    ap.add_argument("--filtro", action="append", metavar="COL=VALOR",
                    help="mantém só as linhas com COL=VALOR (pode repetir)")
    args = ap.parse_args()

    df = adicionar_rotulo(ler_csv(args.csv))
    df = aplicar_filtros(df, args.filtro)
    pasta = Path(args.saida)
    pasta.mkdir(parents=True, exist_ok=True)

    # Avisa se as barras estiverem misturando configurações diferentes.
    for col in ["blocos", "tam_bloco", "prob_remocao", "distribuicao", "arquivos"]:
        if df[col].nunique() > 1 and col != args.x:
            print(f"aviso: '{col}' varia no CSV; as barras fazem média entre os valores. "
                  f"Use --filtro {col}=<valor> para separar.")

    for nome, titulo, ylabel, colunas in GRAFICOS:
        if nome == "blocos_movidos" and df["blocos_movidos"].sum() == 0:
            continue  # só a contígua com compactação ligada move blocos
        barras(df, nome, titulo, ylabel, colunas, pasta)

    if args.x:
        if args.x not in df.columns or df[args.x].nunique() < 2:
            print(f"aviso: '{args.x}' não varia no CSV; gráficos de linha ignorados.")
        else:
            for nome, titulo, ylabel, colunas in GRAFICOS:
                for coluna, legenda in colunas:
                    linhas(df, args.x, f"{nome}_{coluna}", f"{titulo} ({legenda})", ylabel, coluna, pasta)

    resumo_no_terminal(df)
    print(f"\nFiguras salvas em: {pasta.resolve()}")

    # TODO (de vocês):
    #  - gráficos "ao longo da carga" (ocupação/buracos/falhas por passo): o simulador
    #    só imprime o estado final; seria preciso um modo que emita uma linha a cada N passos.
    #  - padronizar cores por mecanismo entre os gráficos.
    #  - exportar uma tabela (quadro comparativo final) em CSV ou LaTeX para o relatório.


if __name__ == "__main__":
    main()
