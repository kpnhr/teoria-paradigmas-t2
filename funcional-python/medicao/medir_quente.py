"""Mede as quatro perguntas repetidas dentro do mesmo processo Python."""

import sys
import time
from pathlib import Path

RAIZ = Path(__file__).resolve().parents[1]
if str(RAIZ) not in sys.path:
    sys.path.insert(0, str(RAIZ))

from dados import ler_historico_e_teto, ler_matriz, ler_oferta  # noqa: E402
from main import montar_saida  # noqa: E402
from estatisticas import resumir  # noqa: E402


def medir_quente(
    caminho_matriz: Path,
    caminho_oferta: Path,
    caminho_historico: Path,
    iteracoes: int = 1000,
    aquecimento: int = 100,
) -> dict:
    if iteracoes != 1000:
        raise ValueError(
            "Pelo enunciado, o regime quente deve totalizar 1.000 iterações."
        )
    if not 0 <= aquecimento < iteracoes - 1:
        raise ValueError("O aquecimento deve deixar pelo menos duas iterações medidas.")

    # A leitura dos arquivos fica fora do cronômetro: o regime quente repete
    # as quatro perguntas com os dados já carregados, dentro do mesmo processo.
    matriz = ler_matriz(str(caminho_matriz))
    oferta = ler_oferta(str(caminho_oferta))
    historico, teto = ler_historico_e_teto(str(caminho_historico))

    # Validação prévia para garantir que todas as quatro perguntas serão executadas.
    resultado_validacao = montar_saida(matriz, oferta, historico, teto)
    if resultado_validacao["ciclo"] is not None:
        raise ValueError("A matriz ampliada gerada contém um ciclo inesperado.")
    if len(resultado_validacao["liberadas"]) != len(oferta):
        raise ValueError("Nem todas as disciplinas da oferta foram liberadas.")

    amostras_ms = []
    for indice in range(iteracoes):
        inicio = time.perf_counter_ns()
        montar_saida(matriz, oferta, historico, teto)
        fim = time.perf_counter_ns()
        duracao_ms = (fim - inicio) / 1_000_000

        # As primeiras iterações são descartadas; as demais formam a amostra.
        if indice >= aquecimento:
            amostras_ms.append(duracao_ms)

    return {
        "regime": "quente_em_regime",
        "iteracoes_totais": iteracoes,
        "iteracoes_descartadas_aquecimento": aquecimento,
        "iteracoes_medidas": len(amostras_ms),
        "dados_carregados_antes_do_cronometro": True,
        "mesmo_processo": True,
        "amostras_ms": amostras_ms,
        "estatisticas": resumir(amostras_ms),
    }
