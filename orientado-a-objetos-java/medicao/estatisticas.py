"""Estatísticas exigidas para os tempos de execução."""

import statistics


def resumir(amostras_ms: list[float]) -> dict:
    if not amostras_ms:
        raise ValueError("Não há amostras para calcular as estatísticas.")
    if len(amostras_ms) < 2:
        raise ValueError("São necessárias pelo menos duas amostras para calcular o IQR.")

    ordenadas = sorted(amostras_ms)
    q1, _, q3 = statistics.quantiles(ordenadas, n=4, method="inclusive")
    return {
        "mediana_ms": statistics.median(ordenadas),
        "minimo_ms": min(ordenadas),
        "q1_ms": q1,
        "q3_ms": q3,
        "iqr_ms": q3 - q1,
    }
