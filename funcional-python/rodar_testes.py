import json
import subprocess
import sys
from pathlib import Path

PASTA = Path(__file__).resolve().parent
DADOS = PASTA / "dados"

CASOS = (
    ("caso1", "matriz.json", "historico.json"),
    ("caso2", "caso2_ciclo.json", "historico.json"),
    ("caso3", "matriz.json", "caso3_historico_vazio.json"),
    ("caso4", "matriz.json", "caso4_historico_completo.json"),
    ("caso5", "matriz.json", "caso5_teto_reduzido.json"),
)


def achar_gabarito():
    candidatos = (
        DADOS / "saidas_esperadas.json",
        PASTA / "saidas_esperadas.json",
        PASTA.parent / "saidas_esperadas.json",
    )
    existentes = tuple(filter(lambda caminho: caminho.is_file(), candidatos))
    return existentes[0] if existentes else None


def rodar_main(matriz, historico):
    return subprocess.run(
        [
            sys.executable,
            str(PASTA / "main.py"),
            str(DADOS / matriz),
            str(DADOS / "oferta.json"),
            str(DADOS / historico),
        ],
        capture_output=True,
        text=True,
        encoding="utf-8",
    )


def conferir(caso, esperado):
    nome, matriz, historico = caso
    processo = rodar_main(matriz, historico)
    if processo.returncode != 0:
        linhas = processo.stderr.strip().splitlines() or ["sem mensagem de erro"]
        print(nome, "ERRO:", linhas[-1])
        return False
    bateu = json.loads(processo.stdout) == esperado[nome]
    print(nome, "OK" if bateu else "DIVERGE")
    return bateu


def main():
    gabarito = achar_gabarito()
    if gabarito is None:
        print("Não achei o saidas_esperadas.json (procurei em dados/, ao lado deste arquivo e um nível acima).")
        sys.exit(2)
    with open(gabarito, encoding="utf-8") as arquivo:
        esperado = json.load(arquivo)

    resultados = tuple(map(lambda caso: conferir(caso, esperado), CASOS))
    acertos = sum(resultados)
    print(f"\n{acertos} de {len(CASOS)} casos batem com o gabarito.")
    sys.exit(0 if acertos == len(CASOS) else 1)


if __name__ == "__main__":
    main()