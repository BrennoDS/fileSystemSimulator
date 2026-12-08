#!/usr/bin/env python3
"""Experimentos do simulador de sistemas de arquivos, sem modificar o projeto.

Uso: python experimentar_fs.py [--exe simulador.exe] [--saida resultados_fs]
Dependencias: python -m pip install pandas matplotlib
O executavel deve ter sido compilado previamente. Cada configuracao automatica
usa as sementes 42, 43, 44, 45 e 46. Os testes manuais sao deterministicos.
"""
import argparse
import csv
import io
import math
import os
import subprocess
from pathlib import Path

SEMENTES = (42, 43, 44, 45, 46)
METODOS = ('contigua', 'encadeada', 'fat', 'inode')
POLITICAS = ('first', 'best', 'worst')
REMOCOES = (0.0, 0.4, 0.7)
BASE = dict(metodo='todos', blocos=64, tam_bloco=512, tam_ponteiro=4,
            politica='first', compactacao='nao', diretos=4, arquivos=100,
            tam_min=512, tam_max=4096, distribuicao='pequenos',
            prob_remocao=0.4, semente=42, diretorio='nao', tam_entrada=32)
METRICAS = {
    'blocos_ocupados': 'Blocos ocupados',
    'ocupacao_pct': 'Ocupação (%)',
    'falhas_total': 'Falhas de criação (total)',
    'falhas_espaco': 'Falhas por falta de espaço',
    'falhas_fragmentacao': 'Falhas por fragmentação externa',
    'falhas_limite_inode': 'Falhas por limite do i-node',
    'falhas_diretorio': 'Falhas por diretório cheio',
    'buracos_qtd': 'Quantidade de buracos',
    'buraco_maior': 'Maior buraco (blocos)',
    'frag_externa_pct': 'Espaço livre fora do maior buraco (%)',
    'frag_interna_bytes': 'Fragmentação interna total (bytes)',
    'frag_interna_media': 'Fragmentação interna (bytes/arquivo)',
    'disco_localizacao_bytes': 'Localização no disco (bytes)',
    'memoria_localizacao_bytes': 'Localização na memória (bytes)',
    'arquivos_existentes': 'Arquivos existentes',
    'espalhamento_media': 'Espalhamento (trechos/arquivo)',
    'espalhamento_max': 'Máximo de trechos por arquivo',
    'arquivos_fragmentados': 'Arquivos espalhados (quantidade)',
    'arquivos_fragmentados_pct': 'Arquivos espalhados (%)',
    'acessos_leitura': 'Acessos de leitura',
    'total_leituras_disco': 'Total de leituras de disco',
    'leituras_media': 'Leituras de disco por acesso',
    'blocos_movidos': 'Blocos movidos pela compactação',
    'dados_uteis_bytes': 'Dados de arquivos restantes (bytes)',
    'blocos_indiretos': 'Blocos indiretos do i-node',
}
DERIVADAS = {'falhas_total', 'frag_externa_pct', 'dados_uteis_bytes', 'blocos_indiretos'}
NOMES = {'contigua': 'Contígua', 'encadeada': 'Encadeada', 'fat': 'FAT', 'inode': 'I-node',
         'first': 'First Fit', 'best': 'Best Fit', 'worst': 'Worst Fit',
         'nao': 'Sem compactação', 'sim': 'Com compactação'}


def config(**kwargs):
    return {**BASE, **kwargs}


def plano():
    """Retorna grupos e configuracoes; execucoes identicas sao reutilizadas."""
    yield 'comparacao', config()
    for p in POLITICAS:
        for r in REMOCOES:
            yield 'politicas', config(metodo='contigua', politica=p, prob_remocao=r)
        yield 'compactacao', config(metodo='contigua', politica=p)
        yield 'compactacao', config(metodo='contigua', politica=p, compactacao='sim')
    # Prefixos da mesma carga: a semente e todos os outros parametros nao mudam.
    for passos in (25, 50, 75, 100):
        yield 'evolucao', config(metodo='contigua', arquivos=passos)
    # Capacidade constante de 128 KiB; sem remocoes e sem pressao de espaco.
    for b in (256, 512, 1024):
        yield 'blocos', config(blocos=131072 // b, tam_bloco=b, arquivos=20,
                               prob_remocao=0.0)
    for blocos, arquivos in ((64, 10), (256, 10), (64, 40)):
        yield 'memoria', config(blocos=blocos, arquivos=arquivos, tam_min=128,
                                tam_max=256, distribuicao='uniforme', prob_remocao=0.0)


def escrever_setup(path, cfg, comandos=()):
    texto = '\n'.join(f'{k}={v}' for k, v in cfg.items()) + '\n'
    if comandos:
        texto += '---\n' + '\n'.join(comandos) + '\n'
    path.write_text(texto, encoding='utf-8')


def executar(exe, setup, csv_mode=True):
    args = [str(exe)] + (['-csv'] if csv_mode else []) + [str(setup)]
    proc = subprocess.run(args, capture_output=True, encoding='utf-8', errors='replace', timeout=120)
    if proc.returncode:
        raise RuntimeError(f'Erro em {setup.name}:\n{proc.stdout}\n{proc.stderr}')
    return proc.stdout


def conferir_csv(texto, cfg):
    leitor = csv.DictReader(io.StringIO(texto))
    linhas = list(leitor)
    campos = set(BASE) | (set(METRICAS) - DERIVADAS)
    if not leitor.fieldnames or not campos.issubset(leitor.fieldnames):
        raise RuntimeError('CSV incompatível com o simulador: ' + texto[:400])
    esperados = set(METODOS if cfg['metodo'] == 'todos' else (cfg['metodo'],))
    if len(linhas) != len(esperados) or {l['metodo'] for l in linhas} != esperados:
        raise RuntimeError('Quantidade ou mecanismos inesperados na saída CSV.')
    for linha in linhas:
        if None in linha or None in linha.values():
            raise RuntimeError('Linha CSV incompleta.')
        for chave, valor in cfg.items():
            if chave == 'metodo':
                continue
            atual = linha[chave]
            ok = (math.isclose(float(atual), float(valor), abs_tol=1e-8)
                  if isinstance(valor, (int, float)) else atual == valor)
            if not ok:
                raise RuntimeError(f'Configuração divergente: {chave}={atual}, esperado {valor}')
    return linhas


def manuais(exe, out):
    pasta = out / 'manuais'
    pasta.mkdir()
    cmds = ['criar A 2000', 'criar B 2000', 'criar C 2000', 'criar D 2000',
            'mapa', 'estat', 'remover B', 'mapa', 'estat', 'remover D', 'mapa',
            'estat', 'criar E 3000', 'mapa', 'estat']
    casos = [(f'fragmentacao_{comp}', config(metodo='contigua', blocos=16, arquivos=0,
              compactacao=comp), cmds) for comp in ('nao', 'sim')]
    casos.append(('inode_indireto_duplo', config(metodo='inode', blocos=40, tam_bloco=16,
                  diretos=2, arquivos=0), ['criar A 112', 'mapa', 'ler A 0', 'ler A 32',
                  'ler A 96', 'criar B 353', 'estat', 'remover A', 'mapa', 'estat']))
    casos.append(('diretorio_raiz', config(blocos=16, arquivos=0, diretorio='raiz', tam_entrada=128),
                  ['criar A 100', 'criar B 100', 'criar C 100', 'criar D 100',
                   'criar E 100', 'mapa', 'estat', 'remover B', 'criar E 100', 'estat']))
    casos.append(('diretorio_arvore', config(blocos=16, arquivos=0, diretorio='arvore', tam_entrada=128),
                  ['mkdir docs', 'mkdir docs/img', 'criar docs/img/foto 512', 'criar A 100',
                   'ler docs/img/foto 0', 'ler A 0', 'mapa', 'estat']))
    for nome, cfg, comandos in casos:
        path = pasta / (nome + '.txt')
        escrever_setup(path, cfg, comandos)
        (pasta / (nome + '_resultado.txt')).write_text(executar(exe, path, False), encoding='utf-8')
        print('Manual:', nome, flush=True)


def analisar(df, pd):
    for k in set(METRICAS) - DERIVADAS:
        df[k] = pd.to_numeric(df[k], errors='raise')
    df['falhas_total'] = df[['falhas_espaco', 'falhas_fragmentacao',
                             'falhas_limite_inode', 'falhas_diretorio']].sum(axis=1)
    livres = df['blocos'] - df['blocos_ocupados']
    # Indefinida quando nao ha espaco livre; nao confundir disco cheio com disco sem fragmentacao.
    df['frag_externa_pct'] = 100 * (livres - df['buraco_maior']) / livres.where(livres > 0)
    # Válido nos grupos automáticos: diretorio=nao, sem custo de diretorios.
    df['dados_uteis_bytes'] = (df['blocos_ocupados'] * df['tam_bloco']
                              - df['disco_localizacao_bytes'] - df['frag_interna_bytes'])
    df['blocos_indiretos'] = (df['disco_localizacao_bytes'] / df['tam_bloco']).where(df['metodo'] == 'inode')
    return df


def resumo(df, grupo):
    chaves = list(BASE.keys())
    chaves.remove('semente')
    g = df.groupby(chaves, sort=False, dropna=False)
    if not (g['semente'].nunique() == len(SEMENTES)).all() or not (g.size() == len(SEMENTES)).all():
        raise RuntimeError(f'{grupo}: esperadas exatamente cinco sementes distintas por configuração.')
    # Cada métrica tem seu próprio n válido, inclusive quando a fragmentação externa é indefinida.
    r = g[list(METRICAS)].agg(['mean', 'std', 'count'])
    r.columns = [f'{m}_{s}' for m, s in r.columns]
    return r.reset_index()


def graficos(dfs, pasta, plt):
    pasta.mkdir()

    def salvar(fig, nome):
        fig.tight_layout()
        fig.savefig(pasta / (nome + '.png'), dpi=220, bbox_inches='tight')
        plt.close(fig)

    def linha(df, x, serie, metrica, nome, xlabel):
        fig, ax = plt.subplots(figsize=(7.2, 4.1))
        for rotulo, sub in df.groupby(serie, sort=False):
            g = sub.groupby(x)[metrica].agg(['mean', 'std']).sort_index().dropna(subset=['mean'])
            if not g.empty:
                ax.errorbar(g.index, g['mean'], yerr=g['std'].fillna(0), marker='o', capsize=3,
                            label=NOMES.get(rotulo, str(rotulo)))
        ax.set_xlabel(xlabel)
        ax.set_ylabel(METRICAS[metrica])
        ax.grid(axis='y', alpha=.25)
        if ax.has_data():
            ax.legend(fontsize=9)
        salvar(fig, nome)

    def barras(df, metricas, nome, ylabel=None, eixo='metodo', legenda=None):
        rotulos = list(dict.fromkeys(df[eixo]))
        fig, ax = plt.subplots(figsize=(7.2, 4.1))
        w = .76 / len(metricas)
        for i, m in enumerate(metricas):
            g = df.groupby(eixo)[m].agg(['mean', 'std']).reindex(rotulos)
            pos = [j + (i - (len(metricas)-1)/2)*w for j in range(len(rotulos))]
            ax.bar(pos, g['mean'], w, yerr=g['std'].fillna(0), capsize=3,
                   label=legenda[i] if legenda else METRICAS[m])
        ax.set_xticks(range(len(rotulos)))
        ax.set_xticklabels([NOMES.get(r, r) for r in rotulos], rotation=15 if eixo != 'metodo' else 0)
        ax.set_ylabel(ylabel or METRICAS[metricas[0]])
        ax.grid(axis='y', alpha=.25)
        if len(metricas) > 1:
            ax.legend(fontsize=8)
        salvar(fig, nome)

    d = dfs['comparacao']
    barras(d, ['falhas_espaco', 'falhas_fragmentacao', 'falhas_limite_inode', 'falhas_diretorio'],
           '01_falhas', 'Falhas de criação', legenda=['Espaço', 'Fragmentação externa', 'Limite i-node', 'Diretório'])
    barras(d, ['leituras_media'], '02_leituras')
    barras(d, ['disco_localizacao_bytes', 'memoria_localizacao_bytes'], '03_localizacao', 'Bytes',
           legenda=['Disco', 'Memória'])
    barras(d, ['espalhamento_media'], '04_espalhamento')
    barras(d, ['ocupacao_pct'], '05_ocupacao')
    barras(d, ['frag_interna_media'], '06_fragmentacao_interna')
    barras(d, ['buracos_qtd', 'buraco_maior'], '07_buracos', 'Contagem / blocos',
           legenda=['Quantidade de buracos', 'Maior buraco (blocos)'])
    barras(d, ['dados_uteis_bytes'], '08_dados_uteis')
    barras(d, ['arquivos_fragmentados_pct'], '09_arquivos_espalhados')
    for i, m in enumerate(('falhas_fragmentacao', 'falhas_total', 'frag_externa_pct', 'buraco_maior', 'buracos_qtd'), 10):
        linha(dfs['politicas'], 'prob_remocao', 'politica', m, f'{i}_{m}_vs_remocao', 'Probabilidade de remoção')
    for i, m in enumerate(('falhas_fragmentacao', 'falhas_total', 'blocos_movidos'), 15):
        # Eixo por variante, sem misturar políticas ou estados de compactação.
        c = dfs['compactacao'].copy()
        c['variante'] = c['politica'] + '\n' + c['compactacao'].map({'nao':'sem comp.', 'sim':'com comp.'})
        barras(c, [m], f'{i}_compactacao_{m}', eixo='variante')
    for i, m in enumerate(('falhas_fragmentacao', 'frag_externa_pct', 'buracos_qtd'), 18):
        linha(dfs['evolucao'], 'arquivos', 'politica', m, f'{i}_evolucao_{m}', 'Passos da carga (prefixos)')
    for i, m in enumerate(('frag_interna_media', 'disco_localizacao_bytes', 'memoria_localizacao_bytes',
                            'leituras_media', 'blocos_indiretos'), 21):
        d = dfs['blocos']
        if m == 'blocos_indiretos':
            d = d[d['metodo'] == 'inode']
        linha(d, 'tam_bloco', 'metodo', m, f'{i}_{m}_vs_bloco', 'Tamanho do bloco (bytes)')
    d = dfs['memoria']
    d = d[d['metodo'].isin(['fat', 'inode'])]
    linha(d[d['arquivos'] == 10], 'blocos', 'metodo', 'memoria_localizacao_bytes',
          '26_memoria_vs_disco', 'Quantidade de blocos (10 arquivos)')
    linha(d[d['blocos'] == 64], 'arquivos', 'metodo', 'memoria_localizacao_bytes',
          '27_memoria_vs_arquivos', 'Quantidade de arquivos (64 blocos)')


def quadro(df, pd):
    # Não atribuir vencedor a métricas sem direção universal de qualidade.
    menor = {'falhas_total','falhas_espaco','falhas_fragmentacao','falhas_limite_inode',
             'falhas_diretorio','frag_interna_media','frag_interna_bytes',
             'disco_localizacao_bytes','memoria_localizacao_bytes','espalhamento_media',
             'espalhamento_max','arquivos_fragmentados','arquivos_fragmentados_pct',
             'leituras_media','blocos_movidos','frag_externa_pct'}
    maior = {'arquivos_existentes','dados_uteis_bytes'}
    linhas = []
    for m, desc in METRICAS.items():
        if m == 'blocos_indiretos':
            continue
        g = df.groupby('metodo')[m].agg(['mean','std','count'])
        linha = {'metrica': m, 'descricao': desc}
        for metodo in METODOS:
            linha[metodo+'_media'] = g.loc[metodo,'mean']
            linha[metodo+'_dp'] = g.loc[metodo,'std']
            linha[metodo+'_n'] = g.loc[metodo,'count']
        valores = g['mean'].dropna()
        if (m in menor or m in maior) and len(valores) == len(METODOS):
            alvo = valores.min() if m in menor else valores.max()
            linha['melhor_media'] = ' / '.join(NOMES[k] for k, v in valores.items() if math.isclose(v, alvo, abs_tol=1e-9))
        else:
            linha['melhor_media'] = 'Depende do contexto / não comparável'
        linhas.append(linha)
    return pd.DataFrame(linhas)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--exe', default='simulador.exe' if os.name == 'nt' else 'simulador')
    ap.add_argument('--saida', default='resultados_fs')
    args = ap.parse_args()
    exe = Path(args.exe).resolve()
    out = Path(args.saida).resolve()
    if not exe.is_file():
        ap.error(f'Executável não encontrado: {exe}. Compile o projeto primeiro.')
    if out.exists() and (not out.is_dir() or any(out.iterdir())):
        ap.error('A pasta de saída precisa estar vazia. Use --saida para outra pasta.')
    try:
        import pandas as pd
        import matplotlib
        matplotlib.use('Agg')
        import matplotlib.pyplot as plt
    except ImportError as e:
        ap.error(f'{e}. Instale com: python -m pip install pandas matplotlib')
    out.mkdir(parents=True, exist_ok=True)
    setups = out / 'setups'
    setups.mkdir()
    logs = out / 'csv_individuais'
    logs.mkdir()
    grupos = {}
    cache = {}
    manifesto = []
    for grupo, cfg0 in plano():
        for seed in SEMENTES:
            cfg = {**cfg0, 'semente': seed}
            chave = tuple(cfg.items())
            if chave not in cache:
                nome = f'exp_{len(cache)+1:03d}_{grupo}_s{seed}'
                path = setups / (nome + '.txt')
                escrever_setup(path, cfg)
                texto = executar(exe, path)
                (logs / (nome + '.csv')).write_text(texto, encoding='utf-8')
                cache[chave] = (nome, conferir_csv(texto, cfg))
                print('Automático:', nome, flush=True)
            nome, linhas = cache[chave]
            grupos.setdefault(grupo, []).extend(linhas)
            manifesto.append({'grupo': grupo, 'setup': nome+'.txt', **cfg})
    pd.DataFrame(manifesto).to_csv(out / 'manifesto.csv', index=False)
    dfs = {}
    for grupo, linhas in grupos.items():
        # Preserva os dados do CSV original e acrescenta métricas derivadas identificadas.
        df = pd.DataFrame(linhas)
        for chave, valor in BASE.items():
            if isinstance(valor, (int, float)):
                df[chave] = pd.to_numeric(df[chave], errors='raise')
        df = analisar(df, pd)
        dfs[grupo] = df
        df.to_csv(out / (grupo + '.csv'), index=False)
        resumo(df, grupo).to_csv(out / (grupo + '_resumo.csv'), index=False, float_format='%.6f')
    quadro(dfs['comparacao'], pd).to_csv(out / 'quadro_comparativo.csv', index=False, float_format='%.6f')
    # Classificação por probabilidade: prioriza falhas externas e usa falhas totais como desempate.
    pol = dfs['politicas'].groupby(['prob_remocao', 'politica'], as_index=False)[
        ['falhas_fragmentacao', 'falhas_total', 'falhas_espaco', 'buraco_maior', 'frag_externa_pct']].mean()
    pol.sort_values(['prob_remocao', 'falhas_fragmentacao', 'falhas_total']).to_csv(
        out / 'comparacao_politicas.csv', index=False, float_format='%.6f')
    manuais(exe, out)
    graficos(dfs, out / 'figuras', plt)
    (out / 'LEIA_RESULTADOS.txt').write_text(NOTAS, encoding='utf-8')
    print(f'Concluído: {len(cache)} execuções automáticas distintas + 5 manuais.\nResultados: {out}')


NOTAS = '''INTERPRETAÇÃO PARA O RELATÓRIO
As médias e desvios padrão amostrais são calculados entre cinco sementes (42–46)
para cada configuração; as barras de erro mostram DP, não intervalo de confiança.
Comparação: cenário principal com 64 blocos de 512 B, First Fit sem compactação.
Políticas: 3 políticas x 3 probabilidades (0, 0.4, 0.7), sem compactação.
Compactação: 3 políticas, com/sem compactação, probabilidade 0.4.
Evolução: First Fit, probabilidade 0.4, prefixos de 25/50/75/100 passos da mesma carga.
Blocos: 256/512/1024 B, capacidade fixa de 128 KiB, 20 criações, sem remoções.
Memória: 64/256 blocos com 10 arquivos e 64 blocos com 10/40 arquivos, sem remoções.
Os experimentos manuais não usam aleatoriedade; servem para ilustrar funcionamento.
As execuções idênticas são reaproveitadas entre grupos, não duplicadas dentro de um grupo.
A métrica derivada frag_externa_pct = 100*(livres-maior_buraco)/livres;
quando o disco está cheio fica indefinida e é omitida da média (veja coluna count).
A métrica dados_uteis_bytes desconta localização no disco e fragmentação interna da ocupação.
blocos_indiretos só se aplica ao i-node e divide custo de localização pelo tamanho do bloco.
O quadro usa médias, não testes de significância. Empates numéricos são indicados.
Menor custo ou falhas é preferível isoladamente; não implica melhor mecanismo global.
Ocupação e buracos dependem de quanto dado foi efetivamente armazenado; não têm
vencedor universal. Fragmentação interna total também depende do conjunto de arquivos.
A FAT tem memória N*p; i-nodes têm memória Q*4*(D+3) no código atual. Q conta
arquivos existentes (não abertos). Para 1 TiB e 1 KiB, com p=4, a FAT usa 4 GiB;
com D=4, os i-nodes usam 28*Q bytes. Para TB/KB decimais, FAT = 4 GB.
O simulador não mede tempo de busca, latência de HDD/SSD nem persistência.
Use os trechos medidos como evidência de espalhamento, não como tempo real de I/O.
As diferenças de carga efetiva (arquivos existentes, leituras e remoções selecionadas)
entre mecanismos podem explicar divergências de previsões apesar dos mesmos sorteios.
'''

if __name__ == '__main__':
    main()
