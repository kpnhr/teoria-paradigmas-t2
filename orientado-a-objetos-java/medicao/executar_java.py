"""Mede a implementação orientada a objetos em Java, nos regimes frio e quente."""

import argparse
import json
import subprocess
import time
from datetime import datetime
from pathlib import Path

from estatisticas import resumir
from gerar_matriz import PASTA_DADOS, gerar_dados

PASTA_MEDICAO = Path(__file__).resolve().parent
PASTA_RESULTADOS = PASTA_MEDICAO / "resultados"
PASTA_JAVA = PASTA_MEDICAO.parent


def executar(comando: list[str]) -> str:
    processo = subprocess.run(
        comando, capture_output=True, text=True, encoding="utf-8",
        errors="replace", timeout=600, check=False,
    )
    if processo.returncode != 0:
        raise SystemExit(f"Falha em {comando[0]}:\n{processo.stderr.strip()}")
    return processo.stdout


def compilar(pasta_java: Path) -> Path:
    fontes = sorted(str(f) for f in (pasta_java / "src").rglob("*.java"))
    if not fontes:
        raise SystemExit(f"Nenhum código Java em {pasta_java / 'src'}. Use --java-dir.")
    saida = pasta_java / "out"
    executar(["javac", "--release", "17", "-encoding", "UTF-8", "-d", str(saida), *fontes])
    return saida


def medir_frio(base: list[str], arquivos: list[str], repeticoes: int) -> dict:
    comando = [*base, "rosetta.Main", *arquivos]
    amostras_ms = []
    for _ in range(repeticoes):
        inicio = time.perf_counter_ns()
        processo = subprocess.run(
            comando, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE,
            timeout=120, check=False,
        )
        fim = time.perf_counter_ns()
        if processo.returncode != 0:
            raise SystemExit(processo.stderr.decode(errors="replace"))
        amostras_ms.append((fim - inicio) / 1_000_000)
    return {
        "regime": "frio_ponta_a_ponta",
        "repeticoes": repeticoes,
        "inclui_inicio_do_processo": True,
        "amostras_ms": amostras_ms,
        "estatisticas": resumir(amostras_ms),
    }


def medir_quente(base: list[str], arquivos: list[str], iteracoes: int, aquecimento: int) -> dict:
    saida = executar([*base, "rosetta.MedicaoQuente", *arquivos, str(iteracoes)])
    todas = [float(linha) for linha in saida.split()]
    medidas = todas[aquecimento:]
    return {
        "regime": "quente_em_regime",
        "iteracoes_totais": len(todas),
        "iteracoes_descartadas_aquecimento": aquecimento,
        "iteracoes_medidas": len(medidas),
        "dados_carregados_antes_do_cronometro": True,
        "mesmo_processo": True,
        "amostras_aquecimento_ms": todas[:aquecimento],
        "amostras_ms": medidas,
        "estatisticas": resumir(medidas),
    }


def imprimir_resultado(titulo: str, resultado: dict) -> None:
    stats = resultado["estatisticas"]
    print(f"\n{titulo}")
    for rotulo, chave in (("Mediana", "mediana_ms"), ("Mínimo", "minimo_ms"),
                          ("Q1", "q1_ms"), ("Q3", "q3_ms"), ("IQR", "iqr_ms")):
        print(f"  {rotulo + ':':<9}{stats[chave]:.4f} ms")


def main() -> None:
    parser = argparse.ArgumentParser(description="Benchmark da implementação Java.")
    parser.add_argument("--disciplinas", type=int, default=200)
    parser.add_argument("--oferta", type=int, default=12)
    parser.add_argument("--repeticoes-frias", type=int, default=20)
    parser.add_argument("--aquecimento", type=int, default=100)
    parser.add_argument("--java-dir", type=Path, default=PASTA_JAVA)
    args = parser.parse_args()

    iteracoes = 1000
    if args.repeticoes_frias < 20:
        parser.error("--repeticoes-frias precisa ser pelo menos 20.")
    if not 0 <= args.aquecimento < iteracoes - 1:
        parser.error("--aquecimento deve ficar entre 0 e 998.")

    # O gerador é determinístico: mesmos parâmetros, mesmos dados da medição em Python.
    caminhos = gerar_dados(args.disciplinas, args.oferta, PASTA_DADOS)
    arquivos = [str(caminhos[n]) for n in ("matriz", "oferta", "historico")]
    # A compilação fica fora de qualquer cronômetro.
    base = ["java", "-cp", str(compilar(args.java_dir.resolve()))]

    resposta = json.loads(executar([*base, "rosetta.Main", *arquivos]))
    if resposta["ciclo"] is not None or len(resposta["liberadas"]) != args.oferta:
        raise SystemExit("Resposta inesperada para os dados ampliados.")

    print(f"Matriz: {args.disciplinas} disciplinas | Oferta: {args.oferta} disciplinas")
    frio = medir_frio(base, arquivos, args.repeticoes_frias)
    imprimir_resultado("Ponta a ponta (processo novo por repetição)", frio)
    quente = medir_quente(base, arquivos, iteracoes, args.aquecimento)
    imprimir_resultado(
        f"Em regime ({args.aquecimento} descartadas; {quente['iteracoes_medidas']} medidas)",
        quente,
    )

    PASTA_RESULTADOS.mkdir(parents=True, exist_ok=True)
    arquivo = PASTA_RESULTADOS / datetime.now().strftime("medicao_java_%Y%m%d_%H%M%S.json")
    documento = {
        "data_hora": datetime.now().astimezone().isoformat(timespec="seconds"),
        "implementacao": "Java orientada a objetos",
        "versao_java": subprocess.run(
            ["java", "-version"], capture_output=True, text=True, check=False
        ).stderr.strip(),
        "configuracao": {
            "disciplinas_na_matriz": args.disciplinas,
            "disciplinas_na_oferta": args.oferta,
            "repeticoes_frias": args.repeticoes_frias,
            "iteracoes_quentes": iteracoes,
            "iteracoes_descartadas": args.aquecimento,
        },
        "frio": frio,
        "quente": quente,
    }
    arquivo.write_text(json.dumps(documento, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"\nResultado bruto salvo em: {arquivo}")


if __name__ == "__main__":
    main()
