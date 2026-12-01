"""Gera os dados ampliados e executa as medições fria e quente."""

import argparse
import json
from datetime import datetime
from pathlib import Path

from gerar_matriz import PASTA_DADOS, gerar_dados
from medir_frio import medir_frio
from medir_quente import medir_quente

PASTA_MEDICAO = Path(__file__).resolve().parent
PASTA_RESULTADOS = PASTA_MEDICAO / "resultados"


def imprimir_resultado(titulo: str, resultado: dict) -> None:
    stats = resultado["estatisticas"]
    print(f"\n{titulo}")
    print(f"  Mediana: {stats['mediana_ms']:.4f} ms")
    print(f"  Mínimo:  {stats['minimo_ms']:.4f} ms")
    print(f"  Q1:      {stats['q1_ms']:.4f} ms")
    print(f"  Q3:      {stats['q3_ms']:.4f} ms")
    print(f"  IQR:     {stats['iqr_ms']:.4f} ms")


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Executa o benchmark da implementação funcional em Python."
    )
    parser.add_argument("--disciplinas", type=int, default=200)
    parser.add_argument("--oferta", type=int, default=12,
                        help="Quantidade ofertada; máximo 16 (padrão: 12).")
    parser.add_argument("--repeticoes-frias", type=int, default=20,
                        help="Mínimo exigido: 20.")
    parser.add_argument("--iteracoes-quentes", type=int, default=1000,
                        help="O enunciado exige 1.000 iterações.")
    parser.add_argument("--aquecimento", type=int, default=100,
                        help="Iterações iniciais descartadas (padrão: 100).")
    args = parser.parse_args()

    if args.repeticoes_frias < 20:
        parser.error("--repeticoes-frias precisa ser pelo menos 20.")
    if args.iteracoes_quentes != 1000:
        parser.error("--iteracoes-quentes deve ser exatamente 1000.")

    print("=== GERANDO MATRIZ AMPLIADA ===")
    caminhos = gerar_dados(args.disciplinas, args.oferta, PASTA_DADOS)
    print(f"Matriz: {args.disciplinas} disciplinas")
    print(f"Oferta: {args.oferta} disciplinas (limite do enunciado: 16)")

    print("\n=== MEDIÇÃO FRIA ===")
    frio = medir_frio(
        caminhos["matriz"], caminhos["oferta"], caminhos["historico"],
        repeticoes=args.repeticoes_frias,
    )
    imprimir_resultado("Ponta a ponta (processo novo por repetição)", frio)

    print("\n=== MEDIÇÃO QUENTE ===")
    quente = medir_quente(
        caminhos["matriz"], caminhos["oferta"], caminhos["historico"],
        iteracoes=args.iteracoes_quentes,
        aquecimento=args.aquecimento,
    )
    imprimir_resultado(
        f"Em regime ({args.aquecimento} descartadas; {quente['iteracoes_medidas']} medidas)",
        quente,
    )

    PASTA_RESULTADOS.mkdir(parents=True, exist_ok=True)
    nome = datetime.now().strftime("medicao_%Y%m%d_%H%M%S.json")
    arquivo_resultado = PASTA_RESULTADOS / nome
    documento = {
        "data_hora": datetime.now().astimezone().isoformat(timespec="seconds"),
        "implementacao": "Python funcional",
        "configuracao": {
            "disciplinas_na_matriz": args.disciplinas,
            "disciplinas_na_oferta": args.oferta,
            "repeticoes_frias": args.repeticoes_frias,
            "iteracoes_quentes": args.iteracoes_quentes,
            "iteracoes_descartadas": args.aquecimento,
        },
        "frio": frio,
        "quente": quente,
    }
    arquivo_resultado.write_text(
        json.dumps(documento, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    print(f"\nResultado bruto salvo em: {arquivo_resultado}")
    print("\nObservação: o benchmark Go será integrado quando a pasta/código Go for disponibilizado.")


if __name__ == "__main__":
    main()
