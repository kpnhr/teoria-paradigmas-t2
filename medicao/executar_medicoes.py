#!/usr/bin/env python3
"""Mede as três implementações com o mesmo procedimento, nos dois regimes do enunciado (seção 7).

Frio:   tempo do processo inteiro (inclui a inicialização), N processos novos.
Quente: cada implementação executa, em um único processo, as quatro perguntas T2_BENCH vezes
        (com o aquecimento descartado por ela mesma) e devolve o tempo de cada execução.

Uso (na raiz, depois de `make build`):  python3 medicao/executar_medicoes.py
As amostras brutas vão para medicao/resultados/. Meça tudo na mesma máquina.
"""

import argparse
import json
import platform
import subprocess
import sys
import time
from datetime import datetime
from pathlib import Path

PASTA_MEDICAO = Path(__file__).resolve().parent
sys.path.insert(0, str(PASTA_MEDICAO))
sys.path.insert(0, str(PASTA_MEDICAO.parent))

from estatisticas import resumir  # noqa: E402
from gerar_matriz import PASTA_DADOS, gerar_dados  # noqa: E402
from implementacoes import IMPLEMENTACOES  # noqa: E402

PASTA_RESULTADOS = PASTA_MEDICAO / "resultados"
PERGUNTAS = ("ciclo", "liberadas", "bloqueadas", "grades_maximas")
CHAVES_BENCH = {"run_count"} | {f"media_{p}" for p in PERGUNTAS} | {f"runs_{p}" for p in PERGUNTAS}


def versao(comando: list) -> str:
    try:
        saida = subprocess.run(comando, capture_output=True, text=True, timeout=20, check=False)
        return (saida.stdout + saida.stderr).strip().splitlines()[0]
    except (OSError, subprocess.SubprocessError, IndexError):
        return "indisponível"


def conferir_equivalencia(implementacoes, arquivos) -> None:
    """As três precisam dar a mesma resposta nos dados ampliados; senão a comparação de tempo não vale."""
    respostas = {}
    for impl in implementacoes:
        processo = impl.executar(*arquivos)
        if processo.returncode != 0:
            raise SystemExit(f"{impl.rotulo} falhou nos dados ampliados:\n{processo.stderr.strip()}")
        respostas[impl.nome] = json.loads(processo.stdout)
    primeiro, *resto = respostas.items()
    for nome, resposta in resto:
        if resposta != primeiro[1]:
            raise SystemExit(f"{nome} e {primeiro[0]} divergem nos dados ampliados.")
    if primeiro[1]["ciclo"] is not None:
        raise SystemExit("A matriz ampliada tem ciclo; não é um cenário de medição válido.")


def medir_frio(impl, arquivos, repeticoes: int) -> dict:
    amostras_ms = []
    for numero in range(1, repeticoes + 1):
        inicio = time.perf_counter_ns()
        processo = impl.executar(*arquivos, timeout=300)
        fim = time.perf_counter_ns()
        if processo.returncode != 0:
            raise SystemExit(f"{impl.rotulo}: execução fria {numero} falhou:\n{processo.stderr.strip()}")
        amostras_ms.append((fim - inicio) / 1e6)
    return {"repeticoes": repeticoes, "amostras_ms": amostras_ms, "estatisticas": resumir(amostras_ms)}


def medir_quente(impl, arquivos, iteracoes: int) -> dict:
    processo = impl.executar(*arquivos, env_extra={"T2_BENCH": str(iteracoes)})
    if processo.returncode != 0:
        raise SystemExit(f"{impl.rotulo}: medição quente falhou:\n{processo.stderr.strip()}")
    bruto = json.loads(processo.stdout)
    if set(bruto) != CHAVES_BENCH or bruto["run_count"] != iteracoes:
        raise SystemExit(f"{impl.rotulo}: saída do T2_BENCH fora do formato combinado.")
    por_pergunta = {}
    for pergunta in PERGUNTAS:
        amostras_ms = [segundos * 1000 for segundos in bruto[f"runs_{pergunta}"]]
        if len(amostras_ms) != iteracoes:
            raise SystemExit(f"{impl.rotulo}: runs_{pergunta} tem {len(amostras_ms)} amostras, esperado {iteracoes}.")
        por_pergunta[pergunta] = {"amostras_ms": amostras_ms, "estatisticas": resumir(amostras_ms)}
    return {"iteracoes": iteracoes, "perguntas": por_pergunta}


def linha(rotulo: str, estatisticas: dict) -> str:
    return (f"  {rotulo:<26}{estatisticas['mediana_ms']:>11.4f}{estatisticas['minimo_ms']:>11.4f}"
            f"{estatisticas['q1_ms']:>11.4f}{estatisticas['q3_ms']:>11.4f}{estatisticas['iqr_ms']:>11.4f}")


CABECALHO = f"  {'':<26}{'mediana':>11}{'mínimo':>11}{'Q1':>11}{'Q3':>11}{'IQR':>11}   (ms)"


def main() -> None:
    parser = argparse.ArgumentParser(description="Medição comparativa das três implementações.")
    parser.add_argument("--disciplinas", type=int, default=200)
    parser.add_argument("--oferta", type=int, default=12, help="máximo 16 (o enunciado); padrão 12")
    parser.add_argument("--repeticoes-frias", type=int, default=20, help="mínimo 20")
    parser.add_argument("--iteracoes-quentes", type=int, default=1000)
    parser.add_argument("--impl", action="append", choices=[i.nome for i in IMPLEMENTACOES],
                        help="medir só esta implementação (pode repetir); padrão: todas")
    args = parser.parse_args()
    if args.repeticoes_frias < 20:
        parser.error("--repeticoes-frias precisa ser pelo menos 20 (seção 7).")
    if args.iteracoes_quentes < 200:
        parser.error("--iteracoes-quentes muito baixo: o aquecimento de 100 execuções é descartado.")

    escolhidas = [i for i in IMPLEMENTACOES if not args.impl or i.nome in args.impl]
    faltando = [m for m in (i.ausente() for i in escolhidas) if m]
    if faltando:
        raise SystemExit("\n".join(faltando))

    caminhos = gerar_dados(args.disciplinas, args.oferta, PASTA_DADOS)
    arquivos = (caminhos["matriz"], caminhos["oferta"], caminhos["historico"])
    print(f"Dados: matriz com {args.disciplinas} disciplinas, oferta com {args.oferta}.")
    if len(escolhidas) > 1:
        conferir_equivalencia(escolhidas, arquivos)
        print("As implementações dão a mesma resposta nesses dados.")

    resultados = {}
    for impl in escolhidas:
        print(f"\n=== {impl.rotulo} ===")
        frio = medir_frio(impl, arquivos, args.repeticoes_frias)
        print(f"Frio (processo inteiro, {args.repeticoes_frias} execuções)")
        print(CABECALHO)
        print(linha("ponta a ponta", frio["estatisticas"]))
        quente = medir_quente(impl, arquivos, args.iteracoes_quentes)
        print(f"Quente (T2_BENCH={args.iteracoes_quentes}, no mesmo processo)")
        print(CABECALHO)
        for pergunta, dados in quente["perguntas"].items():
            print(linha(pergunta, dados["estatisticas"]))
        resultados[impl.nome] = {"rotulo": impl.rotulo, "frio": frio, "quente": quente}

    PASTA_RESULTADOS.mkdir(parents=True, exist_ok=True)
    arquivo = PASTA_RESULTADOS / datetime.now().strftime("medicao_%Y%m%d_%H%M%S.json")
    documento = {
        "data_hora": datetime.now().astimezone().isoformat(timespec="seconds"),
        "maquina": {"sistema": platform.platform(), "processador": platform.processor(),
                    "python": platform.python_version(), "java": versao(["java", "-version"]),
                    "go": versao(["go", "version"])},
        "configuracao": {"disciplinas_na_matriz": args.disciplinas, "disciplinas_na_oferta": args.oferta,
                         "repeticoes_frias": args.repeticoes_frias, "iteracoes_quentes": args.iteracoes_quentes},
        "implementacoes": resultados,
    }
    arquivo.write_text(json.dumps(documento, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"\nAmostras brutas salvas em {arquivo}")


if __name__ == "__main__":
    main()
