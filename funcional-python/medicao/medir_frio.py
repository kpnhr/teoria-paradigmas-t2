"""Mede a execução ponta a ponta, iniciando um processo novo a cada amostra."""

import subprocess
import sys
import time
from pathlib import Path

RAIZ = Path(__file__).resolve().parents[1]
MAIN_PY = RAIZ / "main.py"


def medir_frio(
    caminho_matriz: Path,
    caminho_oferta: Path,
    caminho_historico: Path,
    repeticoes: int = 20,
) -> dict:
    if repeticoes < 20:
        raise ValueError("O regime frio exige pelo menos 20 repetições.")

    comando = [
        sys.executable,
        str(MAIN_PY),
        str(caminho_matriz),
        str(caminho_oferta),
        str(caminho_historico),
    ]
    amostras_ms = []

    for numero in range(1, repeticoes + 1):
        inicio = time.perf_counter_ns()
        processo = subprocess.run(
            comando,
            cwd=RAIZ,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.PIPE,
            text=True,
            encoding="utf-8",
            timeout=120,
            check=False,
        )
        fim = time.perf_counter_ns()

        if processo.returncode != 0:
            detalhe = processo.stderr.strip() or "sem mensagem de erro"
            raise RuntimeError(
                f"A execução fria {numero} falhou (código {processo.returncode}): {detalhe}"
            )
        amostras_ms.append((fim - inicio) / 1_000_000)

    from estatisticas import resumir
    return {
        "regime": "frio_ponta_a_ponta",
        "repeticoes": repeticoes,
        "inclui_inicio_do_processo": True,
        "amostras_ms": amostras_ms,
        "estatisticas": resumir(amostras_ms),
    }
